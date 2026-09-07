package messages

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, roomID, senderID uuid.UUID, body string) (Message, error) {
	var message Message
	err := r.db.QueryRow(ctx, `
		INSERT INTO messages (room_id, sender_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, room_id, sender_id, body, created_at
	`, roomID, senderID, body).Scan(
		&message.ID, &message.RoomID, &message.SenderID, &message.Body, &message.CreatedAt,
	)
	return message, err
}

func (r *PostgresRepository) List(ctx context.Context, roomID uuid.UUID, limit int) ([]Message, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, room_id, sender_id, body, created_at
		FROM messages
		WHERE room_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, roomID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.RoomID, &message.SenderID, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

var _ Repository = (*PostgresRepository)(nil)
