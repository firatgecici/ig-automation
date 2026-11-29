-- seeded_token_hash: sha256 of the IG_ACCESS_TOKEN env value last adopted, so
--   startup can tell "operator put a new token in .env" (adopt it) apart from
--   "same old env value" (keep the possibly auto-refreshed DB token).
-- token_obtained_at: when the current access_token was adopted or refreshed;
--   Meta only allows refreshing a token at least 24h old.
-- token_error: last token failure seen (health check, refresh, or an API call
--   rejected as an invalid token); NULL when healthy. Drives the dashboard alert.
ALTER TABLE ig_accounts
    ADD COLUMN seeded_token_hash TEXT,
    ADD COLUMN token_obtained_at TIMESTAMPTZ,
    ADD COLUMN token_checked_at  TIMESTAMPTZ,
    ADD COLUMN token_error       TEXT;
