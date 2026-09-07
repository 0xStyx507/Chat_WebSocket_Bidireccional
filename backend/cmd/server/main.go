package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/chat-websocket-bidireccional/backend/internal/audit"
	"github.com/example/chat-websocket-bidireccional/backend/internal/auth"
	"github.com/example/chat-websocket-bidireccional/backend/internal/config"
	"github.com/example/chat-websocket-bidireccional/backend/internal/httpapi"
	"github.com/example/chat-websocket-bidireccional/backend/internal/messages"
	"github.com/example/chat-websocket-bidireccional/backend/internal/observability"
	"github.com/example/chat-websocket-bidireccional/backend/internal/platform/postgres"
	"github.com/example/chat-websocket-bidireccional/backend/internal/rooms"
	"github.com/example/chat-websocket-bidireccional/backend/internal/tasks"
	"github.com/example/chat-websocket-bidireccional/backend/internal/users"
	"github.com/example/chat-websocket-bidireccional/backend/internal/ws"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid configuration")
	}
	tracing, err := observability.NewTracing(context.Background(), cfg.OTLPEndpoint, "relay-backend")
	if err != nil {
		logger.Fatal().Err(err).Msg("OpenTelemetry initialization failed")
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := tracing.Shutdown(shutdownCtx); err != nil {
			logger.Error().Err(err).Msg("OpenTelemetry shutdown failed")
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		logger.Fatal().Err(err).Msg("database connection failed")
	}
	defer db.Close()

	redisOptions, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid Redis configuration")
	}
	redisClient := redis.NewClient(redisOptions)
	redisCtx, redisCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := redisClient.Ping(redisCtx).Err(); err != nil {
		redisCancel()
		_ = redisClient.Close()
		logger.Fatal().Err(err).Msg("Redis connection failed")
	}
	redisCancel()
	defer redisClient.Close()

	metrics := observability.NewMetrics()
	taskQueue := tasks.NewQueue(redisOptions, audit.NewPostgresRepository(db), metrics, tracing, logger)
	taskQueue.Start()
	defer taskQueue.Shutdown()

	authService := auth.NewService(users.NewPostgresRepository(db), cfg.JWTSecret, cfg.Environment == "production")
	roomRepository := rooms.NewPostgresRepository(db)
	roomHandler := rooms.NewHandler(roomRepository)
	messageRepository := messages.NewPostgresRepository(db)
	messageHandler := messages.NewHandler(messageRepository, roomRepository)
	webSocketHandler := ws.NewHandler(authService.TokenManager(), roomRepository, messageRepository, cfg.AllowedOrigin, taskQueue, metrics, logger)

	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.NewRouter(logger, cfg, httpapi.Dependencies{
			Auth:      authService,
			Rooms:     roomHandler,
			Messages:  messageHandler,
			WebSocket: webSocketHandler,
			Metrics:   metrics,
			Tracing:   tracing,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info().Str("addr", cfg.HTTPAddr).Msg("http server started")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal().Err(err).Msg("http server stopped unexpectedly")
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("graceful shutdown failed")
	}
}
