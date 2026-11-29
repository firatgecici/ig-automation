-- name: ClaimComment :one
INSERT INTO comments (ig_comment_id, media_id, commenter_ig_user_id, commenter_username, comment_text, comment_created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (ig_comment_id) DO NOTHING
RETURNING *;

-- name: GetCommentByIGCommentID :one
SELECT * FROM comments WHERE ig_comment_id = $1;

-- name: GetCommentByID :one
SELECT * FROM comments WHERE id = $1;

-- name: CountSentRepliesForAutomation :one
SELECT count(*) FROM comments c
JOIN reply_log rl ON rl.comment_id = c.id
WHERE c.matched_automation_id = $1 AND rl.channel = 'public_reply' AND rl.status = 'sent';

-- name: ListDMRecipients :many
SELECT
    c.commenter_ig_user_id,
    count(*) AS message_count,
    max(c.received_at)::timestamptz AS last_sent_at,
    coalesce((array_agg(rl.sent_text ORDER BY c.received_at DESC))[1], '')::text AS last_sent_text,
    coalesce((array_agg(c.comment_text ORDER BY c.received_at DESC))[1], '')::text AS last_comment_text
FROM comments c
JOIN reply_log rl ON rl.comment_id = c.id
WHERE rl.channel = 'dm' AND rl.status = 'sent'
GROUP BY c.commenter_ig_user_id
ORDER BY last_sent_at DESC;

-- name: CountDMRecipients :one
SELECT count(DISTINCT c.commenter_ig_user_id) AS total
FROM comments c
JOIN reply_log rl ON rl.comment_id = c.id
WHERE rl.channel = 'dm' AND rl.status = 'sent';

-- name: SetMatchedAutomation :exec
UPDATE comments SET matched_automation_id = $2 WHERE id = $1;

-- name: ListRecentCommentsWithOutcomes :many
SELECT
    c.id, c.ig_comment_id, c.media_id, c.commenter_ig_user_id, c.commenter_username, c.commenter_profile_pic, c.comment_text,
    c.matched_automation_id, c.received_at, c.comment_created_at,
    pr.status AS public_reply_status, pr.error_detail AS public_reply_error, pr.sent_text AS public_reply_text,
    dm.status AS dm_status, dm.error_detail AS dm_error, dm.sent_text AS dm_text
FROM comments c
LEFT JOIN reply_log pr ON pr.comment_id = c.id AND pr.channel = 'public_reply'
LEFT JOIN reply_log dm ON dm.comment_id = c.id AND dm.channel = 'dm'
WHERE c.received_at < sqlc.arg(before) AND c.matched_automation_id IS NOT NULL
ORDER BY c.received_at DESC
LIMIT sqlc.arg(limit_count);

-- name: ListCommentsByAutomation :many
SELECT
    c.id, c.ig_comment_id, c.media_id, c.commenter_ig_user_id, c.commenter_username, c.commenter_profile_pic, c.comment_text,
    c.matched_automation_id, c.received_at, c.comment_created_at,
    pr.status AS public_reply_status, pr.error_detail AS public_reply_error, pr.sent_text AS public_reply_text,
    dm.status AS dm_status, dm.error_detail AS dm_error, dm.sent_text AS dm_text
FROM comments c
LEFT JOIN reply_log pr ON pr.comment_id = c.id AND pr.channel = 'public_reply'
LEFT JOIN reply_log dm ON dm.comment_id = c.id AND dm.channel = 'dm'
WHERE c.matched_automation_id = $1
ORDER BY c.received_at DESC
LIMIT $2;

-- name: ListDistinctCommentersWithoutProfilePic :many
SELECT DISTINCT commenter_ig_user_id
FROM comments
WHERE commenter_profile_pic IS NULL;

-- name: UpdateCommenterProfileForUserID :exec
UPDATE comments
SET commenter_username = $2, commenter_profile_pic = $3
WHERE commenter_ig_user_id = $1;

-- name: ListDMRecipientsByAutomation :many
SELECT
    c.commenter_ig_user_id,
    coalesce(max(c.commenter_username), '')::text AS commenter_username,
    count(*) AS message_count,
    max(c.received_at)::timestamptz AS last_sent_at,
    coalesce((array_agg(rl.sent_text ORDER BY c.received_at DESC))[1], '')::text AS last_sent_text,
    coalesce((array_agg(c.comment_text ORDER BY c.received_at DESC))[1], '')::text AS last_comment_text
FROM comments c
JOIN reply_log rl ON rl.comment_id = c.id
WHERE rl.channel = 'dm' AND rl.status = 'sent' AND c.matched_automation_id = $1
GROUP BY c.commenter_ig_user_id
ORDER BY last_sent_at DESC;
