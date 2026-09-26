package webhook

import (
	"time"

	"github.com/firatgecici/ig-automation/internal/automation"
)

// Payload mirrors Meta's webhook delivery shape for Instagram field changes.
// Field names are based on Meta's documented "comments" change shape and should
// be re-verified against a real captured delivery (see README risks section) —
// unknown fields are ignored by encoding/json so this is safe to widen later.
type Payload struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

type Entry struct {
	ID      string   `json:"id"` // ig_user_id the webhook was delivered to
	Time    int64    `json:"time"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Field string       `json:"field"`
	Value CommentValue `json:"value"`
}

type CommentValue struct {
	ID       string   `json:"id"` // ig_comment_id
	Text     string   `json:"text"`
	From     FromUser `json:"from"`
	Media    Media    `json:"media"`
	ParentID string   `json:"parent_id,omitempty"`
}

type FromUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type Media struct {
	ID string `json:"id"`
}

// CommentEvents flattens the payload into one automation.CommentEvent per
// "comments" field change, using the entry's delivery time as a stand-in for
// the comment's creation time (Meta's comments payload does not reliably
// include a per-comment timestamp; verify against real deliveries).
func (p Payload) CommentEvents() []automation.CommentEvent {
	var events []automation.CommentEvent
	for _, entry := range p.Entry {
		deliveredAt := time.Unix(entry.Time, 0)
		for _, change := range entry.Changes {
			if change.Field != "comments" {
				continue
			}
			v := change.Value
			events = append(events, automation.CommentEvent{
				IGCommentID:       v.ID,
				MediaID:           v.Media.ID,
				CommenterIGUserID: v.From.ID,
				CommenterUsername: v.From.Username,
				RecipientIGUserID: entry.ID,
				Text:              v.Text,
				CreatedAt:         deliveredAt,
			})
		}
	}
	return events
}
