package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

type CommentOutcome struct {
	ID                  int64
	IGCommentID         string
	MediaID             string
	CommenterIGUserID   string
	CommenterUsername   string
	CommentText         string
	MatchedAutomationID *int64
	ReceivedAt          time.Time
	CommentCreatedAt    *time.Time
	PublicReplyStatus   string
	PublicReplyError    string
	PublicReplyText     string
	DMStatus            string
	DMError             string
	DMText              string
}

// ListRecentComments returns comments received before the given time, most
// recent first, joined with their public-reply/DM outcomes.
func (s *Service) ListRecentComments(ctx context.Context, before time.Time, limit int32) ([]CommentOutcome, error) {
	rows, err := s.store.ListRecentCommentsWithOutcomes(ctx, gen.ListRecentCommentsWithOutcomesParams{
		Before:     before,
		LimitCount: limit,
	})
	if err != nil {
		return nil, err
	}

	result := make([]CommentOutcome, len(rows))
	for i, r := range rows {
		result[i] = CommentOutcome{
			ID:                  r.ID,
			IGCommentID:         r.IgCommentID,
			MediaID:             r.MediaID,
			CommenterIGUserID:   r.CommenterIgUserID,
			CommenterUsername:   r.CommenterUsername.String,
			CommentText:         r.CommentText,
			MatchedAutomationID: nullInt64Ptr(r.MatchedAutomationID),
			ReceivedAt:          r.ReceivedAt,
			CommentCreatedAt:    nullTimePtr(r.CommentCreatedAt),
			PublicReplyStatus:   nullReplyStatusString(r.PublicReplyStatus),
			PublicReplyError:    r.PublicReplyError.String,
			PublicReplyText:     r.PublicReplyText.String,
			DMStatus:            nullReplyStatusString(r.DmStatus),
			DMError:             r.DmError.String,
			DMText:              r.DmText.String,
		}
	}
	return result, nil
}

// BackfillCommenterUsernames fetches usernames from the Instagram API for
// every commenter that has no stored username, and updates the DB.
// Best-effort: individual lookup failures are skipped. Returns count updated.
func (s *Service) BackfillCommenterUsernames(ctx context.Context) (int, error) {
	ids, err := s.store.ListDistinctCommentersWithoutUsername(ctx)
	if err != nil {
		return 0, err
	}
	updated := 0
	for _, id := range ids {
		user, err := s.ig.GetUser(ctx, id)
		if err != nil || user.Username == "" {
			continue
		}
		if err := s.store.UpdateCommenterUsernameForUserID(ctx, gen.UpdateCommenterUsernameForUserIDParams{
			CommenterIgUserID: id,
			CommenterUsername: sql.NullString{String: user.Username, Valid: true},
		}); err != nil {
			continue
		}
		updated++
	}
	return updated, nil
}

func (s *Service) ListCommentsByAutomation(ctx context.Context, automationID int64, limit int32) ([]CommentOutcome, error) {
	rows, err := s.store.ListCommentsByAutomation(ctx, gen.ListCommentsByAutomationParams{
		MatchedAutomationID: sql.NullInt64{Int64: automationID, Valid: true},
		Limit:               limit,
	})
	if err != nil {
		return nil, err
	}

	result := make([]CommentOutcome, len(rows))
	for i, r := range rows {
		result[i] = CommentOutcome{
			ID:                  r.ID,
			IGCommentID:         r.IgCommentID,
			MediaID:             r.MediaID,
			CommenterIGUserID:   r.CommenterIgUserID,
			CommenterUsername:   r.CommenterUsername.String,
			CommentText:         r.CommentText,
			MatchedAutomationID: nullInt64Ptr(r.MatchedAutomationID),
			ReceivedAt:          r.ReceivedAt,
			CommentCreatedAt:    nullTimePtr(r.CommentCreatedAt),
			PublicReplyStatus:   nullReplyStatusString(r.PublicReplyStatus),
			PublicReplyError:    r.PublicReplyError.String,
			PublicReplyText:     r.PublicReplyText.String,
			DMStatus:            nullReplyStatusString(r.DmStatus),
			DMError:             r.DmError.String,
			DMText:              r.DmText.String,
		}
	}
	return result, nil
}

func nullInt64Ptr(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func nullTimePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func nullReplyStatusString(s gen.NullReplyStatus) string {
	if !s.Valid {
		return ""
	}
	return string(s.ReplyStatus)
}
