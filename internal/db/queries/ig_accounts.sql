-- name: AdoptIGAccountToken :one
-- Takes the env-provided token as the account's current token. Its real
-- expiry is unknown until the first refresh, so token_expires_at is cleared.
INSERT INTO ig_accounts (ig_user_id, access_token, seeded_token_hash, token_obtained_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (ig_user_id) DO UPDATE
    SET access_token = EXCLUDED.access_token,
        seeded_token_hash = EXCLUDED.seeded_token_hash,
        token_obtained_at = now(),
        token_expires_at = NULL,
        token_error = NULL,
        updated_at = now()
RETURNING *;

-- name: UpdateIGAccountToken :exec
UPDATE ig_accounts
SET access_token = $2, token_expires_at = $3, token_obtained_at = now(),
    token_checked_at = now(), token_error = NULL, updated_at = now()
WHERE id = $1;

-- name: SetIGAccountTokenHealth :exec
UPDATE ig_accounts SET token_error = $2, token_checked_at = now() WHERE id = $1;

-- name: GetIGAccountByIGUserID :one
SELECT * FROM ig_accounts WHERE ig_user_id = $1;

-- name: GetIGAccountByID :one
SELECT * FROM ig_accounts WHERE id = $1;

-- name: ListIGAccounts :many
SELECT * FROM ig_accounts ORDER BY id;
