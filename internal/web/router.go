// Package web renders the server-side, mobile-responsive management UI
// (html/template + vanilla JS via fetch()) for automations and the comment
// log. Like api/, it depends only on service/ — never on repo/ or igclient/
// directly. Templates and static assets are embedded so the deployed binary
// is self-contained (matching how migrations are embedded).
package web

import (
	"context"
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/firatgecici/ig-automation/internal/service"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

type Handler struct {
	svc   *service.Service
	log   *slog.Logger
	pages map[string]*template.Template
}

func NewRouter(svc *service.Service, log *slog.Logger) chi.Router {
	h := &Handler{svc: svc, log: log}
	h.pages = parseTemplates(template.FuncMap{"igTokenError": h.igTokenError})

	staticFiles, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}

	r := chi.NewRouter()
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/automations", http.StatusFound)
	})
	r.Get("/automations", h.listAutomations)
	r.Get("/automations/new", h.newAutomationForm)
	r.Post("/automations/new", h.createAutomation)
	r.Get("/automations/{id}", h.automationDetail)
	r.Get("/automations/{id}/edit", h.editAutomationForm)
	r.Post("/automations/{id}/edit", h.updateAutomation)
	r.Post("/automations/{id}/delete", h.deleteAutomation)
	r.Post("/automations/{id}/retry-failed", h.retryFailed)
	r.Get("/comments", h.listComments)
	r.Get("/recipients", h.listRecipients)
	r.Post("/admin/backfill-profiles", h.backfillProfiles)

	return r
}

func parseTemplates(extra template.FuncMap) map[string]*template.Template {
	pages := map[string]*template.Template{}
	names := []string{"automations_list.html", "automation_form.html", "automation_detail.html", "comments_list.html", "recipients_list.html"}
	for _, name := range names {
		pages[name] = template.Must(
			template.New("layout.html").Funcs(funcMap).Funcs(extra).ParseFS(templatesFS, "templates/layout.html", "templates/"+name),
		)
	}
	return pages
}

// igTokenError backs the layout-wide alert shown while Meta is rejecting the
// Instagram access token. A lookup failure hides the alert rather than
// breaking every page render.
func (h *Handler) igTokenError() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	msg, err := h.svc.IGTokenError(ctx)
	if err != nil {
		h.log.Warn("load ig token status failed", "error", err)
		return ""
	}
	return msg
}
