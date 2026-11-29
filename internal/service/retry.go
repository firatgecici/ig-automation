package service

import (
	"context"
	"database/sql"
	"errors"
)

// RetryablePending summarizes an automation's failed replies that a retry
// could still deliver.
type RetryablePending struct {
	Comments int // distinct comments affected
	Attempts int // individual public-reply / DM sends
}

type RetryResult struct {
	Sent    int
	Failed  int
	Skipped int
}

func (s *Service) CountRetryableFailures(ctx context.Context, automationID int64) (RetryablePending, error) {
	rows, err := s.engine.RetryableFailures(ctx, automationID)
	if err != nil {
		return RetryablePending{}, err
	}
	comments := map[int64]struct{}{}
	for _, r := range rows {
		comments[r.CommentID] = struct{}{}
	}
	return RetryablePending{Comments: len(comments), Attempts: len(rows)}, nil
}

func (s *Service) RetryFailedReplies(ctx context.Context, automationID int64) (RetryResult, error) {
	res, err := s.engine.RetryFailed(ctx, automationID)
	if errors.Is(err, sql.ErrNoRows) {
		return RetryResult{}, ErrNotFound
	}
	return RetryResult{Sent: res.Sent, Failed: res.Failed, Skipped: res.Skipped}, err
}
