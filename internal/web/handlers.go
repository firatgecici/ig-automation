package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/firatgecici/ig-automation/internal/service"
)

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.pages[name].ExecuteTemplate(w, "layout", data); err != nil {
		h.log.Error("template render failed", "template", name, "error", err)
	}
}

type automationView struct {
	service.Automation
	ThumbnailURL string
	Title        string
	SendCount    int64
}

type automationsListData struct {
	Automations []automationView
	Backfilled  string // non-empty after a backfill run
}

func (h *Handler) listAutomations(w http.ResponseWriter, r *http.Request) {
	automations, err := h.svc.ListAutomations(r.Context())
	if err != nil {
		h.log.Error("list automations failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	views := make([]automationView, len(automations))
	for i, a := range automations {
		views[i] = automationView{Automation: a}

		if count, err := h.svc.CountAutomationSends(r.Context(), a.ID); err == nil {
			views[i].SendCount = count
		} else {
			h.log.Warn("count automation sends failed", "automation_id", a.ID, "error", err)
		}

		media, err := h.svc.GetMedia(r.Context(), a.MediaID)
		if err != nil {
			h.log.Warn("fetch media thumbnail failed", "media_id", a.MediaID, "error", err)
			continue
		}
		views[i].Title = firstSentence(media.Caption)
		views[i].ThumbnailURL = media.ThumbnailURL
		if views[i].ThumbnailURL == "" {
			views[i].ThumbnailURL = media.MediaURL
		}
	}

	h.render(w, "automations_list.html", automationsListData{
		Automations: views,
		Backfilled:  r.URL.Query().Get("backfilled"),
	})
}

const titleMaxLen = 100

// firstSentence extracts a short, display-friendly title from an Instagram
// caption: everything up to the first sentence-ending punctuation or
// newline, always capped at titleMaxLen runes (rune-based so multi-byte
// emoji in captions don't get cut mid-sequence).
func firstSentence(caption string) string {
	caption = strings.TrimSpace(caption)
	if caption == "" {
		return ""
	}

	if end := strings.IndexAny(caption, ".!?\n"); end != -1 {
		caption = strings.TrimSpace(caption[:end+1])
	}

	runes := []rune(caption)
	if len(runes) > titleMaxLen {
		return string(runes[:titleMaxLen]) + "…"
	}
	return caption
}

type automationFormData struct {
	IsEdit           bool
	ID               int64
	Input            service.AutomationInput
	Error            string
	ThumbnailURL     string
	Title            string
	ReplySuggestions []string
}

// defaultDMTemplate is the starting point for a new automation's DM: a fixed
// friendly opener and closer around a placeholder the user replaces with the
// actual info (link, answer, etc.) for that automation.
const defaultDMTemplate = "Merhaba, bize ulaştığınız için çok teşekkür ederiz. 😊\n\n[Bilgiyi buraya ekleyin]\n\nBizi takip etmeyi unutmayın! 🙌"

// replySuggestions are generic public-reply starters, genericized from
// message patterns that have worked well in practice — offered as one-click
// fill-ins so the user isn't starting from a blank input.
var replySuggestions = []string{
	"Mesaj olarak ilettik 🙌",
	"Detaylar DM'de! 😊",
	"Mesajlarınızı kontrol edebilirsiniz ☺️",
	"Bilgileri mesaj kutunuzda paylaştık 🎉",
}

func (h *Handler) newAutomationForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, "automation_form.html", automationFormData{
		IsEdit: false,
		Input: service.AutomationInput{
			DMMessage: defaultDMTemplate,
		},
		ReplySuggestions: replySuggestions,
	})
}

func (h *Handler) editAutomationForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	a, err := h.svc.GetAutomation(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.log.Error("get automation failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	data := automationFormData{
		IsEdit: true,
		ID:     a.ID,
		Input: service.AutomationInput{
			MediaID:       a.MediaID,
			Keywords:      a.Keywords,
			DMMessage:     a.DMMessage,
			Active:        a.Active,
			ReplyVariants: a.ReplyVariants,
		},
		ReplySuggestions: replySuggestions,
	}

	if media, err := h.svc.GetMedia(r.Context(), a.MediaID); err == nil {
		data.Title = firstSentence(media.Caption)
		data.ThumbnailURL = media.ThumbnailURL
		if data.ThumbnailURL == "" {
			data.ThumbnailURL = media.MediaURL
		}
	} else {
		h.log.Warn("fetch media thumbnail failed", "media_id", a.MediaID, "error", err)
	}

	h.render(w, "automation_form.html", data)
}

func parseFormInput(r *http.Request) service.AutomationInput {
	_ = r.ParseForm()

	var variants []string
	for _, v := range r.Form["reply_variant"] {
		v = strings.TrimSpace(v)
		if v != "" {
			variants = append(variants, v)
		}
	}

	var keywords []string
	if kw := strings.TrimSpace(r.FormValue("keywords")); kw != "" {
		for _, k := range strings.Split(kw, ",") {
			k = strings.TrimSpace(k)
			if k != "" {
				keywords = append(keywords, k)
			}
		}
	}

	return service.AutomationInput{
		MediaID:       strings.TrimSpace(r.FormValue("media_id")),
		Keywords:      keywords,
		DMMessage:     strings.TrimSpace(r.FormValue("dm_message")),
		Active:        r.FormValue("active") == "on",
		ReplyVariants: variants,
	}
}

func (h *Handler) createAutomation(w http.ResponseWriter, r *http.Request) {
	input := parseFormInput(r)

	if _, err := h.svc.CreateAutomation(r.Context(), input); err != nil {
		h.renderFormError(w, false, 0, input, err)
		return
	}
	http.Redirect(w, r, "/automations", http.StatusSeeOther)
}

func (h *Handler) updateAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	input := parseFormInput(r)
	if _, err := h.svc.UpdateAutomation(r.Context(), id, input); err != nil {
		h.renderFormError(w, true, id, input, err)
		return
	}
	http.Redirect(w, r, "/automations", http.StatusSeeOther)
}

func (h *Handler) renderFormError(w http.ResponseWriter, isEdit bool, id int64, input service.AutomationInput, err error) {
	if !errors.Is(err, service.ErrValidation) {
		h.log.Error("automation form submit failed", "error", err)
	}
	w.WriteHeader(http.StatusUnprocessableEntity)
	h.render(w, "automation_form.html", automationFormData{
		IsEdit:           isEdit,
		ID:               id,
		Input:            input,
		Error:            err.Error(),
		ReplySuggestions: replySuggestions,
	})
}

func (h *Handler) deleteAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := h.svc.DeleteAutomation(r.Context(), id); err != nil && !errors.Is(err, service.ErrNotFound) {
		h.log.Error("delete automation failed", "error", err)
	}
	http.Redirect(w, r, "/automations", http.StatusSeeOther)
}

type commentsListData struct {
	Comments []service.CommentOutcome
}

const commentsPageSize = 50

func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) {
	comments, err := h.svc.ListRecentComments(r.Context(), time.Now(), commentsPageSize)
	if err != nil {
		h.log.Error("list comments failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.render(w, "comments_list.html", commentsListData{Comments: comments})
}

type recipientsListData struct {
	Count      int64
	Recipients []service.MessagedUser
}

func (h *Handler) listRecipients(w http.ResponseWriter, r *http.Request) {
	count, err := h.svc.CountMessagedUsers(r.Context())
	if err != nil {
		h.log.Error("count messaged users failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	recipients, err := h.svc.ListMessagedUsers(r.Context())
	if err != nil {
		h.log.Error("list messaged users failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.render(w, "recipients_list.html", recipientsListData{Count: count, Recipients: recipients})
}

type automationDetailData struct {
	automationView
	Comments    []service.CommentOutcome
	Retryable   service.RetryablePending
	RetryNotice string
	RetryOK     bool
}

const detailCommentsLimit = 100

func (h *Handler) automationDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	a, err := h.svc.GetAutomation(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
		} else {
			h.log.Error("get automation failed", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	view := automationView{Automation: a}
	if count, err := h.svc.CountAutomationSends(r.Context(), id); err == nil {
		view.SendCount = count
	}
	if media, err := h.svc.GetMedia(r.Context(), a.MediaID); err == nil {
		view.Title = firstSentence(media.Caption)
		view.ThumbnailURL = media.ThumbnailURL
		if view.ThumbnailURL == "" {
			view.ThumbnailURL = media.MediaURL
		}
	}

	comments, err := h.svc.ListCommentsByAutomation(r.Context(), id, detailCommentsLimit)
	if err != nil {
		h.log.Error("list comments by automation failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	data := automationDetailData{
		automationView: view,
		Comments:       comments,
	}
	if pending, err := h.svc.CountRetryableFailures(r.Context(), id); err == nil {
		data.Retryable = pending
	} else {
		h.log.Warn("count retryable failures failed", "automation_id", id, "error", err)
	}
	data.RetryNotice, data.RetryOK = retryNotice(r)

	h.render(w, "automation_detail.html", data)
}

// retryFailed re-sends an automation's retryable failed replies, then
// redirects back to the detail page with the outcome in the query string.
func (h *Handler) retryFailed(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Detached from the request so a closed tab can't abort the run midway
	// and strand already-reclaimed attempts in "pending".
	res, err := h.svc.RetryFailedReplies(context.WithoutCancel(r.Context()), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.log.Error("retry failed replies failed", "automation_id", id, "error", err)
		http.Redirect(w, r, fmt.Sprintf("/automations/%d?retry_error=1", id), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/automations/%d?retry_sent=%d&retry_failed=%d&retry_skipped=%d",
		id, res.Sent, res.Failed, res.Skipped), http.StatusSeeOther)
}

func retryNotice(r *http.Request) (string, bool) {
	q := r.URL.Query()
	if q.Get("retry_error") != "" {
		return "Tekrar deneme sırasında bir hata oluştu, logları kontrol et.", false
	}
	if !q.Has("retry_sent") {
		return "", false
	}
	sent, _ := strconv.Atoi(q.Get("retry_sent"))
	failed, _ := strconv.Atoi(q.Get("retry_failed"))
	skipped, _ := strconv.Atoi(q.Get("retry_skipped"))

	msg := fmt.Sprintf("Tekrar deneme tamamlandı: %d gönderim başarılı", sent)
	if failed > 0 {
		msg += fmt.Sprintf(", %d başarısız", failed)
	}
	if skipped > 0 {
		msg += fmt.Sprintf(", %d DM süresi dolduğu için atlandı", skipped)
	}
	return msg + ".", failed == 0
}

func (h *Handler) backfillProfiles(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.BackfillCommenterProfiles(r.Context())
	if err != nil {
		h.log.Error("backfill profiles failed", "error", err)
	}
	http.Redirect(w, r, "/automations?backfilled="+strconv.Itoa(n), http.StatusSeeOther)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}
