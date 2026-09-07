package users

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	DisplayName  string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Repository interface {
	Create(ctx context.Context, email, displayName, passwordHash string) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	Roles(ctx context.Context, userID uuid.UUID) ([]string, error)
}
