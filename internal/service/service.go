// Package service holds business logic shared by the REST API and the future
// web view: automation CRUD with validation, a media proxy, and the comment
// log. It depends on repo/ and igclient/ so that api/ and web/ never touch
// the database or the Graph API directly.
package service

import (
	"errors"

	"github.com/firatgecici/ig-automation/internal/automation"
	"github.com/firatgecici/ig-automation/internal/igclient"
	"github.com/firatgecici/ig-automation/internal/repo"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("not found")
)

// Service is scoped to a single Instagram account — Phase 1 only manages one,
// configured via env and seeded into ig_accounts at startup.
type Service struct {
	store     *repo.Store
	ig        *igclient.Client
	engine    *automation.Engine
	accountID int64
}

func New(store *repo.Store, ig *igclient.Client, engine *automation.Engine, accountID int64) *Service {
	return &Service{store: store, ig: ig, engine: engine, accountID: accountID}
}
