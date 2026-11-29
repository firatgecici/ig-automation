package automation

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/firatgecici/ig-automation/internal/db/gen"
	"github.com/firatgecici/ig-automation/internal/igclient"
	"github.com/firatgecici/ig-automation/internal/repo"
)

// dmWindow is Meta's private-reply eligibility window: a DM can only be sent
// in reply to a comment within this long of its creation.
const dmWindow = 7 * 24 * time.Hour

// Engine orchestrates the pipeline for an incoming comment: claim (idempotency),
// match against configured automations, post a public reply, and send a DM.
type Engine struct {
	store *repo.Store
	ig    *igclient.Client
	log   *slog.Logger
}

func NewEngine(store *repo.Store, ig *igclient.Client, log *slog.Logger) *Engine {
	return &Engine{store: store, ig: ig, log: log}
}

// HandleComment is the entrypoint called by the webhook layer for each comment
// change event. It is idempotent: re-processing the same ig_comment_id is a no-op.
func (e *Engine) HandleComment(ctx context.Context, c CommentEvent) error {
	account, err := e.store.GetIGAccountByIGUserID(ctx, c.RecipientIGUserID)
	if err != nil {
		return err
	}

	comment, err := e.store.ClaimComment(ctx, gen.ClaimCommentParams{
		IgCommentID:       c.IGCommentID,
		MediaID:           c.MediaID,
		CommenterIgUserID: c.CommenterIGUserID,
		CommenterUsername: sql.NullString{String: c.CommenterUsername, Valid: c.CommenterUsername != ""},
		CommentText:       c.Text,
		CommentCreatedAt:  sql.NullTime{Time: c.CreatedAt, Valid: !c.CreatedAt.IsZero()},
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			e.log.Info("duplicate webhook delivery, skipping", "ig_comment_id", c.IGCommentID)
			return nil
		}
		return err
	}
	e.log.Info("comment claimed", "comment_id", comment.ID, "ig_comment_id", c.IGCommentID, "media_id", c.MediaID)

	if c.CommenterIGUserID == account.IgUserID {
		e.recordSkip(ctx, comment.ID, gen.ReplyStatusSkippedOwnComment)
		return nil
	}

	automations, err := e.store.FindMatchingAutomations(ctx, gen.FindMatchingAutomationsParams{
		IgAccountID: account.ID,
		MediaID:     c.MediaID,
	})
	if err != nil {
		return err
	}

	matched := matchAutomation(automations, c.Text)
	if matched == nil {
		e.recordSkip(ctx, comment.ID, gen.ReplyStatusSkippedNoMatch)
		return nil
	}

	if err := e.store.SetMatchedAutomation(ctx, gen.SetMatchedAutomationParams{
		ID:                  comment.ID,
		MatchedAutomationID: sql.NullInt64{Int64: matched.ID, Valid: true},
	}); err != nil {
		return err
	}

	e.sendPublicReply(ctx, comment, *matched)
	e.sendDM(ctx, comment, c.CreatedAt, *matched)

	return nil
}

// recordSkip writes a terminal skip outcome directly to both channels — no
// external call was attempted, so there's nothing to "claim" first.
func (e *Engine) recordSkip(ctx context.Context, commentID int64, status gen.ReplyStatus) {
	for _, ch := range [...]gen.ReplyChannel{gen.ReplyChannelPublicReply, gen.ReplyChannelDm} {
		if _, err := e.store.RecordReplyOutcomeDirect(ctx, gen.RecordReplyOutcomeDirectParams{
			CommentID: commentID,
			Channel:   ch,
			Status:    status,
		}); err != nil {
			e.log.Error("record skip outcome failed", "comment_id", commentID, "channel", ch, "error", err)
		}
	}
}

func (e *Engine) sendPublicReply(ctx context.Context, comment gen.Comment, matched gen.Automation) {
	if !e.claimAttempt(ctx, comment.ID, gen.ReplyChannelPublicReply) {
		return
	}
	e.postPublicReply(ctx, comment, matched)
}

func (e *Engine) sendDM(ctx context.Context, comment gen.Comment, commentCreatedAt time.Time, matched gen.Automation) {
	if !e.claimAttempt(ctx, comment.ID, gen.ReplyChannelDm) {
		return
	}
	e.deliverDM(ctx, comment, commentCreatedAt, matched)
}

func (e *Engine) claimAttempt(ctx context.Context, commentID int64, channel gen.ReplyChannel) bool {
	if _, err := e.store.ClaimReplyAttempt(ctx, gen.ClaimReplyAttemptParams{
		CommentID: commentID,
		Channel:   channel,
	}); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			e.log.Error("claim reply attempt failed", "comment_id", commentID, "channel", channel, "error", err)
		}
		return false
	}
	return true
}

// postPublicReply performs an already-claimed public reply attempt and
// records its outcome.
func (e *Engine) postPublicReply(ctx context.Context, comment gen.Comment, matched gen.Automation) gen.ReplyStatus {
	variantText, err := nextVariant(ctx, e.store, matched.ID)
	if err != nil {
		e.log.Error("select reply variant failed", "comment_id", comment.ID, "automation_id", matched.ID, "error", err)
		e.updateOutcome(ctx, comment.ID, gen.ReplyChannelPublicReply, gen.ReplyStatusFailed, err.Error(), "")
		return gen.ReplyStatusFailed
	}

	if err := e.ig.PostCommentReply(ctx, comment.IgCommentID, variantText); err != nil {
		e.log.Error("post comment reply failed", "comment_id", comment.ID, "error", err)
		e.updateOutcome(ctx, comment.ID, gen.ReplyChannelPublicReply, gen.ReplyStatusFailed, errorDetail(err), "")
		return gen.ReplyStatusFailed
	}

	e.updateOutcome(ctx, comment.ID, gen.ReplyChannelPublicReply, gen.ReplyStatusSent, "", variantText)
	return gen.ReplyStatusSent
}

// deliverDM performs an already-claimed DM attempt and records its outcome.
func (e *Engine) deliverDM(ctx context.Context, comment gen.Comment, commentCreatedAt time.Time, matched gen.Automation) gen.ReplyStatus {
	if !commentCreatedAt.IsZero() && time.Since(commentCreatedAt) > dmWindow {
		e.updateOutcome(ctx, comment.ID, gen.ReplyChannelDm, gen.ReplyStatusSkippedWindowExpired, "", "")
		return gen.ReplyStatusSkippedWindowExpired
	}

	if err := e.ig.SendPrivateReply(ctx, comment.IgCommentID, matched.DmMessage); err != nil {
		e.log.Error("send private reply failed", "comment_id", comment.ID, "error", err)
		e.updateOutcome(ctx, comment.ID, gen.ReplyChannelDm, gen.ReplyStatusFailed, errorDetail(err), "")
		return gen.ReplyStatusFailed
	}

	e.updateOutcome(ctx, comment.ID, gen.ReplyChannelDm, gen.ReplyStatusSent, "", matched.DmMessage)
	return gen.ReplyStatusSent
}

func (e *Engine) updateOutcome(ctx context.Context, commentID int64, channel gen.ReplyChannel, status gen.ReplyStatus, detail, sentText string) {
	err := e.store.UpdateReplyOutcome(ctx, gen.UpdateReplyOutcomeParams{
		CommentID:   commentID,
		Channel:     channel,
		Status:      status,
		ErrorDetail: sql.NullString{String: detail, Valid: detail != ""},
		SentText:    sql.NullString{String: sentText, Valid: sentText != ""},
	})
	if err != nil {
		e.log.Error("update reply outcome failed", "comment_id", commentID, "channel", channel, "error", err)
	}
}

// errorDetail prefers the raw Graph API response body over err.Error() so
// reply_log.error_detail carries enough detail to debug from later.
func errorDetail(err error) string {
	var apiErr *igclient.APIError
	if errors.As(err, &apiErr) {
		return apiErr.RawBody
	}
	return err.Error()
}
