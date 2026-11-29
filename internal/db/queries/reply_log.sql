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

-- name: ListRetryableFailures :many
SELECT rl.comment_id, rl.channel
FROM reply_log rl
JOIN comments c ON c.id = rl.comment_id
WHERE c.matched_automation_id = sqlc.arg(automation_id)
  AND rl.status = 'failed'
  AND (rl.channel = 'public_reply'
       OR coalesce(c.comment_created_at, c.received_at) > sqlc.arg(dm_cutoff)::timestamptz)
ORDER BY c.received_at;

-- name: ReclaimFailedReply :execrows
-- Flips a failed attempt back to pending atomically; acts as the claim for a
-- retry, so two concurrent retries can't both send the same reply. Only
-- failures recorded before the retry run started qualify, so an overlapping
-- run (e.g. a double click) doesn't immediately re-attempt a failure the
-- other run just produced.
UPDATE reply_log
SET status = 'pending', error_detail = NULL, attempted_at = now()
WHERE comment_id = $1 AND channel = $2 AND status = 'failed'
  AND attempted_at < sqlc.arg(failed_before)::timestamptz;
