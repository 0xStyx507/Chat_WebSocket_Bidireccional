-- name: ListRooms :many
SELECT id, name, created_by, created_at
FROM rooms
ORDER BY created_at DESC;

-- name: CreateRoom :one
INSERT INTO rooms (name, created_by)
VALUES ($1, $2)
RETURNING id, name, created_by, created_at;
