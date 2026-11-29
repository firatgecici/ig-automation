package igtoken

import (
	"database/sql"
	"testing"
	"time"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

func TestRefreshDue(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) sql.NullTime { return sql.NullTime{Time: now.Add(d), Valid: true} }

	tests := []struct {
		name string
		acct gen.IgAccount
		want bool
	}{
		{"known expiry far away", gen.IgAccount{TokenExpiresAt: at(30 * 24 * time.Hour)}, false},
		{"known expiry just over a week", gen.IgAccount{TokenExpiresAt: at(RefreshBefore + time.Hour)}, false},
		{"known expiry within a week", gen.IgAccount{TokenExpiresAt: at(RefreshBefore - time.Hour)}, true},
		{"already expired", gen.IgAccount{TokenExpiresAt: at(-time.Hour)}, true},
		{"unknown expiry, freshly adopted", gen.IgAccount{TokenObtainedAt: at(-time.Hour)}, false},
		{"unknown expiry, under 24h old", gen.IgAccount{TokenObtainedAt: at(-23 * time.Hour)}, false},
		{"unknown expiry, old enough to refresh", gen.IgAccount{TokenObtainedAt: at(-minRefreshAge)}, true},
		{"nothing known", gen.IgAccount{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := refreshDue(tt.acct, now); got != tt.want {
				t.Errorf("refreshDue() = %v, want %v", got, tt.want)
			}
		})
	}
}
