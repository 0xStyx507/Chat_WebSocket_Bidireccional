-- name: ListMessages :many
SELECT id, room_id, sender_id, body, created_at
FROM messages
WHERE room_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: CreateMessage :one
INSERT INTO messages (room_id, sender_id, body)
VALUES ($1, $2, $3)
RETURNING id, room_id, sender_id, body, created_at;
