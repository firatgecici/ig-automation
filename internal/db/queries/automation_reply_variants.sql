-- name: CreateReplyVariant :one
INSERT INTO automation_reply_variants (automation_id, variant_index, reply_text)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListReplyVariantsForAutomation :many
SELECT * FROM automation_reply_variants
WHERE automation_id = $1
ORDER BY variant_index;

-- name: GetReplyVariantByAutomationAndIndex :one
SELECT * FROM automation_reply_variants
WHERE automation_id = $1 AND variant_index = $2;

-- name: DeleteReplyVariantsForAutomation :exec
DELETE FROM automation_reply_variants WHERE automation_id = $1;

-- name: CountReplyVariants :one
SELECT count(*) FROM automation_reply_variants WHERE automation_id = $1;
