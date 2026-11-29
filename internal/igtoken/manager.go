// Package igtoken keeps the Instagram access token alive: it decides at
// startup whether to trust the env token or the stored (possibly
// auto-refreshed) one, refreshes the long-lived token before it expires, and
// records token failures so the dashboard can warn instead of replies failing
// silently.
package igtoken

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"github.com/firatgecici/ig-automation/internal/db/gen"
	"github.com/firatgecici/ig-automation/internal/igclient"
	"github.com/firatgecici/ig-automation/internal/repo"
)

const (
	// RefreshBefore is how long before expiry the token gets refreshed.
	RefreshBefore = 7 * 24 * time.Hour

	// minRefreshAge: Meta rejects refreshing a token younger than 24h. A
	// token adopted from env has an unknown expiry, so it is refreshed once
	// it passes this age, which also tells us its real expiry.
	minRefreshAge = 25 * time.Hour

	checkInterval = 6 * time.Hour
)

// Bootstrap returns the account with the token the app should use. The env
// token is adopted only when the account is new or IG_ACCESS_TOKEN changed
// since it was last adopted; otherwise the stored token wins, so a restart
// never replaces an auto-refreshed token with a stale env value.
func Bootstrap(ctx context.Context, store *repo.Store, igUserID, envToken string, log *slog.Logger) (gen.IgAccount, error) {
	envHash := hashToken(envToken)

	acct, err := store.GetIGAccountByIGUserID(ctx, igUserID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return gen.IgAccount{}, err
	}
	if err == nil && acct.SeededTokenHash.Valid && acct.SeededTokenHash.String == envHash {
		log.Info("using stored ig access token", "expires_at", formatExpiry(acct.TokenExpiresAt))
		return acct, nil
	}

	acct, err = store.AdoptIGAccountToken(ctx, gen.AdoptIGAccountTokenParams{
		IgUserID:        igUserID,
		AccessToken:     envToken,
		SeededTokenHash: sql.NullString{String: envHash, Valid: true},
	})
	if err != nil {
		return gen.IgAccount{}, err
	}
	log.Info("adopted ig access token from IG_ACCESS_TOKEN")
	return acct, nil
}

type Manager struct {
	store     *repo.Store
	ig        *igclient.Client
	accountID int64
	log       *slog.Logger
}

// NewManager wires itself into ig so any API call rejected for an invalid
// token is recorded immediately, not only at the next periodic check.
func NewManager(store *repo.Store, ig *igclient.Client, accountID int64, log *slog.Logger) *Manager {
	m := &Manager{store: store, ig: ig, accountID: accountID, log: log}
	ig.OnInvalidToken(m.recordInvalid)
	return m
}

// Run checks the token now and then every checkInterval until ctx is done.
func (m *Manager) Run(ctx context.Context) {
	m.check(ctx)
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.check(ctx)
		}
	}
}

func (m *Manager) check(ctx context.Context) {
	acct, err := m.store.GetIGAccountByID(ctx, m.accountID)
	if err != nil {
		m.log.Error("load ig account for token check failed", "error", err)
		return
	}

	if refreshDue(acct, time.Now()) {
		m.refresh(ctx)
		return
	}

	if err := m.ig.CheckToken(ctx); err != nil {
		if !igclient.IsInvalidToken(err) {
			// Network blips etc. say nothing about the token; don't alarm.
			m.log.Warn("ig token health check inconclusive", "error", err)
			return
		}
		m.log.Error("ig access token rejected by Meta", "error", err)
		return // recordInvalid already stored it via the client callback
	}
	m.setHealth(ctx, "")
}

func (m *Manager) refresh(ctx context.Context) {
	token, lifetime, err := m.ig.RefreshToken(ctx)
	if err != nil {
		m.log.Error("ig access token refresh failed", "error", err)
		m.setHealth(ctx, "Token yenilenemedi: "+err.Error())
		return
	}

	expiresAt := time.Now().Add(lifetime)
	if err := m.store.UpdateIGAccountToken(ctx, gen.UpdateIGAccountTokenParams{
		ID:             m.accountID,
		AccessToken:    token,
		TokenExpiresAt: sql.NullTime{Time: expiresAt, Valid: true},
	}); err != nil {
		// Keep using the old token in memory: it is still valid, and the
		// next check will retry the refresh.
		m.log.Error("save refreshed ig access token failed", "error", err)
		return
	}
	m.ig.SetAccessToken(token)
	m.log.Info("refreshed ig access token", "expires_at", expiresAt.Format(time.RFC3339))
}

func (m *Manager) recordInvalid(err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	m.setHealth(ctx, err.Error())
}

func (m *Manager) setHealth(ctx context.Context, tokenErr string) {
	if err := m.store.SetIGAccountTokenHealth(ctx, gen.SetIGAccountTokenHealthParams{
		ID:         m.accountID,
		TokenError: sql.NullString{String: tokenErr, Valid: tokenErr != ""},
	}); err != nil {
		m.log.Error("record ig token health failed", "error", err)
	}
}

// refreshDue: refresh when the known expiry is within RefreshBefore, or when
// the expiry is unknown (token adopted from env) and the token is old enough
// for Meta to accept a refresh.
func refreshDue(acct gen.IgAccount, now time.Time) bool {
	if acct.TokenExpiresAt.Valid {
		return acct.TokenExpiresAt.Time.Sub(now) < RefreshBefore
	}
	return acct.TokenObtainedAt.Valid && now.Sub(acct.TokenObtainedAt.Time) >= minRefreshAge
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func formatExpiry(t sql.NullTime) string {
	if !t.Valid {
		return "unknown"
	}
	return t.Time.Format(time.RFC3339)
}
