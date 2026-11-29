package automation

import (
	"context"
	"database/sql"
	"time"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

type RetryResult struct {
	Sent    int
	Failed  int
	Skipped int // e.g. the DM window closed between listing and sending
}

// RetryableFailures lists an automation's failed reply attempts that can
// still succeed if retried: every failed public reply, and failed DMs only
// while the comment is still inside Meta's private-reply window.
func (e *Engine) RetryableFailures(ctx context.Context, automationID int64) ([]gen.ListRetryableFailuresRow, error) {
	return e.store.ListRetryableFailures(ctx, gen.ListRetryableFailuresParams{
		AutomationID: sql.NullInt64{Int64: automationID, Valid: true},
		DmCutoff:     time.Now().Add(-dmWindow),
	})
}

// RetryFailed re-sends an automation's retryable failed replies using the
// automation's current reply variants and DM text. Each attempt is
// re-claimed (failed -> pending) first, so a concurrent retry can't send the
// same reply twice.
func (e *Engine) RetryFailed(ctx context.Context, automationID int64) (RetryResult, error) {
	var result RetryResult
	runStart := time.Now()

	matched, err := e.store.GetAutomationByID(ctx, automationID)
	if err != nil {
		return result, err
	}

	failures, err := e.RetryableFailures(ctx, automationID)
	if err != nil {
		return result, err
	}

	for _, f := range failures {
		claimed, err := e.store.ReclaimFailedReply(ctx, gen.ReclaimFailedReplyParams{
			CommentID:    f.CommentID,
			Channel:      f.Channel,
			FailedBefore: runStart,
		})
		if err != nil {
			e.log.Error("reclaim failed reply failed", "comment_id", f.CommentID, "channel", f.Channel, "error", err)
			continue
		}
		if claimed == 0 {
			continue
		}

		comment, err := e.store.GetCommentByID(ctx, f.CommentID)
		if err != nil {
			e.log.Error("load comment for retry failed", "comment_id", f.CommentID, "error", err)
			e.updateOutcome(ctx, f.CommentID, f.Channel, gen.ReplyStatusFailed, err.Error(), "")
			result.Failed++
			continue
		}

		var status gen.ReplyStatus
		switch f.Channel {
		case gen.ReplyChannelPublicReply:
			status = e.postPublicReply(ctx, comment, matched)
		case gen.ReplyChannelDm:
			status = e.deliverDM(ctx, comment, commentedAt(comment), matched)
		}

		switch status {
		case gen.ReplyStatusSent:
			result.Sent++
		case gen.ReplyStatusFailed:
			result.Failed++
		default:
			result.Skipped++
		}
		e.log.Info("retried reply", "comment_id", f.CommentID, "channel", f.Channel, "status", status)
	}

	return result, nil
}

func commentedAt(c gen.Comment) time.Time {
	if c.CommentCreatedAt.Valid {
		return c.CommentCreatedAt.Time
	}
	return c.ReceivedAt
}
