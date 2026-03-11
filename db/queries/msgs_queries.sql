-- name: CreateMessage :one
INSERT INTO messages (sender_id, content)
VALUES ($1, $2)
RETURNING *;

-- name: GetLobbyMessagesWithSender :many
SELECT
    m.id,
    m.sender_id,
    u.username AS sender_username,
    m.content,
    m.sent_at
FROM
    messages m
JOIN
    users u ON m.sender_id = u.id
ORDER BY
    m.sent_at DESC
LIMIT $1 OFFSET $2;

-- name: DeleteOldMessages :execrows
DELETE FROM messages
WHERE sent_at < $1;