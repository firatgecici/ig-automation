-- name: CreateAutomation :one
INSERT INTO automations (ig_account_id, media_id, keywords, dm_message, active)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAutomationByID :one
SELECT * FROM automations WHERE id = $1 AND deleted_at IS NULL;

-- name: ListAutomationsForAccount :many
SELECT * FROM automations
WHERE ig_account_id = $1 AND (deleted_at IS NULL OR sqlc.arg(include_deleted)::boolean)
ORDER BY id DESC;

-- name: UpdateAutomation :one
UPDATE automations
SET media_id = $2,
    keywords = $3,
    dm_message = $4,
    active = $5,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteAutomation :exec
UPDATE automations SET deleted_at = now(), updated_at = now() WHERE id = $1;

-- name: FindMatchingAutomations :many
SELECT * FROM automations
WHERE ig_account_id = $1 AND media_id = $2 AND active = true AND deleted_at IS NULL
ORDER BY id;

-- name: GetNextVariantIndexForUpdate :one
SELECT next_variant_index FROM automations WHERE id = $1 FOR UPDATE;

-- name: SetNextVariantIndex :exec
UPDATE automations SET next_variant_index = $2 WHERE id = $1;
