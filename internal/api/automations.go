package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/firatgecici/ig-automation/internal/service"
)

type automationDTO struct {
	ID            int64    `json:"id"`
	MediaID       string   `json:"media_id"`
	Keywords      []string `json:"keywords,omitempty"`
	DMMessage     string   `json:"dm_message"`
	Active        bool     `json:"active"`
	ReplyVariants []string `json:"reply_variants"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

func toAutomationDTO(a service.Automation) automationDTO {
	return automationDTO{
		ID:            a.ID,
		MediaID:       a.MediaID,
		Keywords:      a.Keywords,
		DMMessage:     a.DMMessage,
		Active:        a.Active,
		ReplyVariants: a.ReplyVariants,
		CreatedAt:     a.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     a.UpdatedAt.Format(time.RFC3339),
	}
}

type automationRequest struct {
	MediaID       string   `json:"media_id"`
	Keywords      []string `json:"keywords"`
	DMMessage     string   `json:"dm_message"`
	Active        bool     `json:"active"`
	ReplyVariants []string `json:"reply_variants"`
}

func (req automationRequest) toInput() service.AutomationInput {
	return service.AutomationInput{
		MediaID:       req.MediaID,
		Keywords:      req.Keywords,
		DMMessage:     req.DMMessage,
		Active:        req.Active,
		ReplyVariants: req.ReplyVariants,
	}
}

func (h *Handler) listAutomations(w http.ResponseWriter, r *http.Request) {
	automations, err := h.svc.ListAutomations(r.Context())
	if err != nil {
		writeServiceError(w, h.log, err, "list automations failed")
		return
	}

	dtos := make([]automationDTO, len(automations))
	for i, a := range automations {
		dtos[i] = toAutomationDTO(a)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (h *Handler) createAutomation(w http.ResponseWriter, r *http.Request) {
	var req automationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}

	a, err := h.svc.CreateAutomation(r.Context(), req.toInput())
	if err != nil {
		writeServiceError(w, h.log, err, "create automation failed")
		return
	}
	writeJSON(w, http.StatusCreated, toAutomationDTO(a))
}

func (h *Handler) getAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid automation id")
		return
	}

	a, err := h.svc.GetAutomation(r.Context(), id)
	if err != nil {
		writeServiceError(w, h.log, err, "get automation failed")
		return
	}
	writeJSON(w, http.StatusOK, toAutomationDTO(a))
}

func (h *Handler) updateAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid automation id")
		return
	}

	var req automationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body")
		return
	}

	a, err := h.svc.UpdateAutomation(r.Context(), id, req.toInput())
	if err != nil {
		writeServiceError(w, h.log, err, "update automation failed")
		return
	}
	writeJSON(w, http.StatusOK, toAutomationDTO(a))
}

func (h *Handler) deleteAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid automation id")
		return
	}

	if err := h.svc.DeleteAutomation(r.Context(), id); err != nil {
		writeServiceError(w, h.log, err, "delete automation failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}
