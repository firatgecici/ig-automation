package api

import (
	"log/slog"

	"github.com/go-chi/chi/v5"

	"github.com/firatgecici/ig-automation/internal/service"
)

type Handler struct {
	svc *service.Service
	log *slog.Logger
}

// NewRouter builds the /api sub-router: automations CRUD, the media proxy
// (post picker), and the comment log.
func NewRouter(svc *service.Service, log *slog.Logger) chi.Router {
	h := &Handler{svc: svc, log: log}

	r := chi.NewRouter()
	r.Route("/automations", func(r chi.Router) {
		r.Get("/", h.listAutomations)
		r.Post("/", h.createAutomation)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.getAutomation)
			r.Put("/", h.updateAutomation)
			r.Delete("/", h.deleteAutomation)
		})
	})
	r.Get("/media", h.listMedia)
	r.Get("/comments", h.listComments)

	return r
}
