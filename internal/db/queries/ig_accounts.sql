-- name: UpsertIGAccount :one
INSERT INTO ig_accounts (ig_user_id, username, display_name, access_token, token_expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (ig_user_id) DO UPDATE
    SET access_token = EXCLUDED.access_token,
        username = EXCLUDED.username,
        display_name = EXCLUDED.display_name,
        token_expires_at = EXCLUDED.token_expires_at,
        updated_at = now()
RETURNING *;

-- name: GetIGAccountByIGUserID :one
SELECT * FROM ig_accounts WHERE ig_user_id = $1;

-- name: GetIGAccountByID :one
SELECT * FROM ig_accounts WHERE id = $1;

-- name: ListIGAccounts :many
SELECT * FROM ig_accounts ORDER BY id;
