// Package automation contains the comment-matching and reply engine: the
// domain logic that decides what to do with an incoming Instagram comment.
package automation

import "time"

// CommentEvent is a transport-agnostic representation of an incoming
// Instagram comment, produced by the webhook layer from Meta's payload.
type CommentEvent struct {
	IGCommentID       string
	MediaID           string
	CommenterIGUserID string
	CommenterUsername string // may be empty if not provided by webhook
	RecipientIGUserID string // the ig_user_id the webhook was delivered to (our account)
	Text              string
	CreatedAt         time.Time
}
