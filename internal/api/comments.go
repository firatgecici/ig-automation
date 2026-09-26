package api

import (
	"net/http"
	"strconv"
	"time"
)

type commentOutcomeDTO struct {
	ID                  int64   `json:"id"`
	IGCommentID         string  `json:"ig_comment_id"`
	MediaID             string  `json:"media_id"`
	CommenterIGUserID   string  `json:"commenter_ig_user_id"`
	CommentText         string  `json:"comment_text"`
	MatchedAutomationID *int64  `json:"matched_automation_id,omitempty"`
	ReceivedAt          string  `json:"received_at"`
	CommentCreatedAt    *string `json:"comment_created_at,omitempty"`
	PublicReplyStatus   string  `json:"public_reply_status,omitempty"`
	PublicReplyError    string  `json:"public_reply_error,omitempty"`
	PublicReplyText     string  `json:"public_reply_text,omitempty"`
	DMStatus            string  `json:"dm_status,omitempty"`
	DMError             string  `json:"dm_error,omitempty"`
	DMText              string  `json:"dm_text,omitempty"`
}

const defaultCommentsLimit = 25

// listComments returns the paginated comment log with joined public-reply/DM
// outcomes. `before` (RFC3339) + `limit` implement simple keyset pagination
// over received_at, matching ListRecentCommentsWithOutcomes.
func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) {
	before := time.Now()
	if v := r.URL.Query().Get("before"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			before = t
		}
	}

	limit := int32(defaultCommentsLimit)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = int32(n)
		}
	}

	comments, err := h.svc.ListRecentComments(r.Context(), before, limit)
	if err != nil {
		writeServiceError(w, h.log, err, "list comments failed")
		return
	}

	dtos := make([]commentOutcomeDTO, len(comments))
	for i, c := range comments {
		var createdAt *string
		if c.CommentCreatedAt != nil {
			s := c.CommentCreatedAt.Format(time.RFC3339)
			createdAt = &s
		}
		dtos[i] = commentOutcomeDTO{
			ID:                  c.ID,
			IGCommentID:         c.IGCommentID,
			MediaID:             c.MediaID,
			CommenterIGUserID:   c.CommenterIGUserID,
			CommentText:         c.CommentText,
			MatchedAutomationID: c.MatchedAutomationID,
			ReceivedAt:          c.ReceivedAt.Format(time.RFC3339),
			CommentCreatedAt:    createdAt,
			PublicReplyStatus:   c.PublicReplyStatus,
			PublicReplyError:    c.PublicReplyError,
			PublicReplyText:     c.PublicReplyText,
			DMStatus:            c.DMStatus,
			DMError:             c.DMError,
			DMText:              c.DMText,
		}
	}
	writeJSON(w, http.StatusOK, dtos)
}
