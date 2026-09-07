package tasks

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/example/chat-websocket-bidireccional/backend/internal/audit"
	"github.com/example/chat-websocket-bidireccional/backend/internal/messages"
	"github.com/example/chat-websocket-bidireccional/backend/internal/observability"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

const messageAuditTask = "audit.message.created"

type MessageAuditPayload struct {
	MessageID string `json:"message_id"`
	RoomID    string `json:"room_id"`
	SenderID  string `json:"sender_id"`
	Body      string `json:"body"`
}

type Queue struct {
	client  *asynq.Client
	server  *asynq.Server
	mux     *asynq.ServeMux
	logger  zerolog.Logger
	metrics *observability.Metrics
	tracing *observability.Tracing
}

func NewQueue(options *redis.Options, auditRepository audit.Repository, metrics *observability.Metrics, tracing *observability.Tracing, logger zerolog.Logger) *Queue {
	redisOptions := asynq.RedisClientOpt{
		Addr:      options.Addr,
		Password:  options.Password,
		DB:        options.DB,
		TLSConfig: options.TLSConfig,
	}
	server := asynq.NewServer(redisOptions, asynq.Config{
		Concurrency: 5,
		Queues:      map[string]int{"default": 1},
	})
	mux := asynq.NewServeMux()
	mux.HandleFunc(messageAuditTask, messageAuditHandler(auditRepository, metrics, tracing))
	return &Queue{
		client:  asynq.NewClient(redisOptions),
		server:  server,
		mux:     mux,
		logger:  logger,
		metrics: metrics,
		tracing: tracing,
	}
}

func (q *Queue) Start() {
	go func() {
		if err := q.server.Run(q.mux); err != nil {
			q.logger.Error().Err(err).Msg("asynq worker stopped")
		}
	}()
}

func parseUUID(value string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid UUID in message audit task: %w", err)
	}
	return parsed, nil
}

func (q *Queue) EnqueueMessageAudit(ctx context.Context, message messages.Message) error {
	payload, err := json.Marshal(MessageAuditPayload{
		MessageID: message.ID.String(),
		RoomID:    message.RoomID.String(),
		SenderID:  message.SenderID.String(),
		Body:      message.Body,
	})
	if err != nil {
		return err
	}
	_, err = q.client.EnqueueContext(ctx, asynq.NewTask(messageAuditTask, payload), asynq.Queue("default"), asynq.MaxRetry(3))
	if err == nil && q.metrics != nil {
		q.metrics.TaskEnqueued(messageAuditTask)
	}
	if err != nil && q.metrics != nil {
		q.metrics.TaskFailed(messageAuditTask)
	}
	return err
}

func (q *Queue) Shutdown() {
	q.server.Shutdown()
	_ = q.client.Close()
}

func messageAuditHandler(repository audit.Repository, metrics *observability.Metrics, tracing *observability.Tracing) asynq.HandlerFunc {
	return func(ctx context.Context, task *asynq.Task) error {
		if tracing != nil {
			var span trace.Span
			ctx, span = tracing.Start(ctx, "asynq "+messageAuditTask)
			defer span.End()
		}
		var payload MessageAuditPayload
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("decode message audit task: %w", err)
		}
		messageID, err := parseUUID(payload.MessageID)
		if err != nil {
			return err
		}
		roomID, err := parseUUID(payload.RoomID)
		if err != nil {
			return err
		}
		senderID, err := parseUUID(payload.SenderID)
		if err != nil {
			return err
		}
		err = repository.Create(ctx, audit.Event{
			ActorID:      senderID,
			Action:       "message.created",
			ResourceType: "message",
			ResourceID:   messageID.String(),
			Metadata: map[string]any{
				"room_id":     roomID.String(),
				"body_length": len(payload.Body),
			},
		})
		if metrics != nil {
			if err == nil {
				metrics.TaskProcessed(messageAuditTask)
			} else {
				metrics.TaskFailed(messageAuditTask)
			}
		}
		return err
	}
}
