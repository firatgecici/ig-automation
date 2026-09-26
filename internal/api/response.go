// Package api exposes the service layer over HTTP as a JSON REST API, mounted
// under /api. It never touches the database or the Graph API directly —
// everything goes through service.Service.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/firatgecici/ig-automation/internal/service"
)

type envelope struct {
	Data  any       `json:"data,omitempty"`
	Error *apiError `json:"error,omitempty"`
}

type apiError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Error: &apiError{Message: message, Code: code}})
}

// writeServiceError maps service-layer sentinel errors to the right HTTP
// status; anything unrecognized is logged and returned as a generic 500 so
// internal details never leak to the client.
func writeServiceError(w http.ResponseWriter, log *slog.Logger, err error, logMsg string) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	default:
		log.Error(logMsg, "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
