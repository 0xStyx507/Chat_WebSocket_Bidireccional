package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ActorID      uuid.UUID
	Action       string
	ResourceType string
	ResourceID   string
	Metadata     map[string]any
	CreatedAt    time.Time
}

type Repository interface {
	Create(ctx context.Context, event Event) error
}
