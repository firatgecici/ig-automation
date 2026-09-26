package service

import (
	"context"
	"time"
)

type MessagedUser struct {
	IGUserID        string
	Username        string
	Name            string
	ProfilePicURL   string
	MessageCount    int64
	LastSentAt      time.Time
	LastSentText    string
	LastCommentText string
}

// CountMessagedUsers returns the number of distinct users who have received
// at least one successfully sent DM.
func (s *Service) CountMessagedUsers(ctx context.Context) (int64, error) {
	return s.store.CountDMRecipients(ctx)
}

// ListMessagedUsers returns every distinct user who has received a
// successfully sent DM, most recently messaged first, enriched with
// profile info (username/name/photo) on a best-effort basis — a lookup
// failure for one user doesn't fail the whole list.
func (s *Service) ListMessagedUsers(ctx context.Context) ([]MessagedUser, error) {
	rows, err := s.store.ListDMRecipients(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]MessagedUser, len(rows))
	for i, r := range rows {
		users[i] = MessagedUser{
			IGUserID:        r.CommenterIgUserID,
			MessageCount:    r.MessageCount,
			LastSentAt:      r.LastSentAt,
			LastSentText:    r.LastSentText,
			LastCommentText: r.LastCommentText,
		}

		profile, err := s.ig.GetUser(ctx, r.CommenterIgUserID)
		if err != nil {
			continue
		}
		users[i].Username = profile.Username
		users[i].Name = profile.Name
		users[i].ProfilePicURL = profile.ProfilePicURL
	}
	return users, nil
}
