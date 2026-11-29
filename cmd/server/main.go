package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	"github.com/firatgecici/ig-automation/internal/api"
	"github.com/firatgecici/ig-automation/internal/automation"
	"github.com/firatgecici/ig-automation/internal/config"
	"github.com/firatgecici/ig-automation/internal/db"
	"github.com/firatgecici/ig-automation/internal/db/gen"
	"github.com/firatgecici/ig-automation/internal/igclient"
	"github.com/firatgecici/ig-automation/internal/logging"
	"github.com/firatgecici/ig-automation/internal/repo"
	"github.com/firatgecici/ig-automation/internal/service"
	"github.com/firatgecici/ig-automation/internal/web"
	"github.com/firatgecici/ig-automation/internal/webhook"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	log := logging.New(cfg.LogLevel)

	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Error("migration failed", "error", err)
		os.Exit(1)
	}
	log.Info("migrations applied")

	sqlDB, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Error("db open failed", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Error("db ping failed", "error", err)
		os.Exit(1)
	}

	store := repo.NewStore(sqlDB)
	account, err := seedIGAccount(store, cfg)
	if err != nil {
		log.Error("ig account seed failed", "error", err)
		os.Exit(1)
	}
	log.Info("ig account seeded", "ig_account_id", account.IgUserID)

	ig := igclient.NewClient(cfg.IGAccessToken)
	engine := automation.NewEngine(store, ig, log)
	webhookHandler := webhook.NewHandler(cfg.MetaAppSecret, cfg.WebhookVerifyToken, engine, log)
	svc := service.New(store, ig, engine, account.ID)
	apiRouter := api.NewRouter(svc, log)
	webRouter := web.NewRouter(svc, log)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, req *http.Request) {
		if err := sqlDB.PingContext(req.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	r.Get("/webhook", webhookHandler.Verify)
	r.Post("/webhook", webhookHandler.Receive)
	r.Mount("/api", apiRouter)
	r.Mount("/", webRouter)

	addr := ":" + cfg.Port
	log.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Error("server exited", "error", err)
		os.Exit(1)
	}
}

func seedIGAccount(store *repo.Store, cfg config.Config) (gen.IgAccount, error) {
	return store.UpsertIGAccount(context.Background(), gen.UpsertIGAccountParams{
		IgUserID:    cfg.IGAccountID,
		AccessToken: cfg.IGAccessToken,
	})
}
