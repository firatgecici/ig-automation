package webhook

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/firatgecici/ig-automation/internal/automation"
)

// CommentHandler processes a single parsed comment event. automation.Engine
// implements this.
type CommentHandler interface {
	HandleComment(ctx context.Context, c automation.CommentEvent) error
}

type Handler struct {
	appSecret   string
	verifyToken string
	engine      CommentHandler
	log         *slog.Logger
}

func NewHandler(appSecret, verifyToken string, engine CommentHandler, log *slog.Logger) *Handler {
	return &Handler{appSecret: appSecret, verifyToken: verifyToken, engine: engine, log: log}
}

// Verify handles Meta's GET webhook verification handshake.
func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("hub.mode")
	token := r.URL.Query().Get("hub.verify_token")
	challenge := r.URL.Query().Get("hub.challenge")

	if mode == "subscribe" && subtle.ConstantTimeCompare([]byte(token), []byte(h.verifyToken)) == 1 {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(challenge))
		return
	}

	w.WriteHeader(http.StatusForbidden)
}

// Receive handles Meta's POST webhook event delivery.
func (h *Handler) Receive(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Warn("webhook body read failed", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if !VerifySignature(body, r.Header.Get("X-Hub-Signature-256"), h.appSecret) {
		h.log.Warn("webhook signature verification failed")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	var payload Payload
	if err := json.Unmarshal(body, &payload); err != nil {
		h.log.Warn("webhook payload unmarshal failed", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	for _, event := range payload.CommentEvents() {
		if err := h.engine.HandleComment(r.Context(), event); err != nil {
			h.log.Error("handle comment failed", "ig_comment_id", event.IGCommentID, "error", err)
			// Do not fail the whole delivery for one bad comment; Meta would
			// otherwise re-deliver already-processed comments in this payload.
		}
	}

	w.WriteHeader(http.StatusOK)
}
