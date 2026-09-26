-- name: ClaimReplyAttempt :one
INSERT INTO reply_log (comment_id, channel, status)
VALUES ($1, $2, 'pending')
ON CONFLICT (comment_id, channel) DO NOTHING
RETURNING *;

-- name: UpdateReplyOutcome :exec
UPDATE reply_log
SET status = $3, error_detail = $4, sent_text = $5, attempted_at = now()
WHERE comment_id = $1 AND channel = $2;

-- name: RecordReplyOutcomeDirect :one
INSERT INTO reply_log (comment_id, channel, status, error_detail)
VALUES ($1, $2, $3, $4)
ON CONFLICT (comment_id, channel) DO NOTHING
RETURNING *;

-- name: ListReplyLogForComment :many
SELECT * FROM reply_log WHERE comment_id = $1 ORDER BY channel;
