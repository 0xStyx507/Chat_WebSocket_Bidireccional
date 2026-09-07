package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/example/chat-websocket-bidireccional/backend/internal/auth"
	"github.com/example/chat-websocket-bidireccional/backend/internal/config"
	"github.com/example/chat-websocket-bidireccional/backend/internal/messages"
	"github.com/example/chat-websocket-bidireccional/backend/internal/observability"
	"github.com/example/chat-websocket-bidireccional/backend/internal/rooms"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
)

type Dependencies struct {
	Auth      *auth.Service
	Rooms     *rooms.Handler
	Messages  *messages.Handler
	WebSocket http.Handler
	Metrics   *observability.Metrics
	Tracing   *observability.Tracing
}

func NewRouter(logger zerolog.Logger, cfg config.Config, deps Dependencies) http.Handler {
	metrics := deps.Metrics
	if metrics == nil {
		metrics = observability.NewMetrics()
	}
	tracing := deps.Tracing
	if tracing == nil {
		tracing, _ = observability.NewTracing(context.Background(), "", "relay-backend")
	}
	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.AllowedOrigin},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(15 * time.Second))
	router.Use(requestLogger(logger))
	router.Use(metrics.HTTPMiddleware)
	router.Use(tracing.HTTPMiddleware)

	router.Get("/health", healthHandler)
	router.Get("/ready", healthHandler)
	router.Handle("/metrics", metrics.Handler())

	router.Route("/api/v1", func(r chi.Router) {
		if deps.Auth != nil {
			handler := auth.NewHandler(deps.Auth)
			r.Post("/auth/register", handler.Register)
			r.Post("/auth/login", handler.Login)
		}
		if deps.Auth != nil && deps.Rooms != nil {
			r.Group(func(r chi.Router) {
				r.Use(auth.Middleware(deps.Auth.TokenManager()))
				r.Get("/rooms", deps.Rooms.List)
				r.Get("/rooms/", deps.Rooms.List)
				r.Post("/rooms", deps.Rooms.Create)
				r.Post("/rooms/", deps.Rooms.Create)
				r.Post("/rooms/{roomID}/members", deps.Rooms.Join)
				if deps.Messages != nil {
					r.Get("/rooms/{roomID}/messages", deps.Messages.List)
				}
				r.With(auth.RequireRole("admin", "operator")).Get("/admin/status", func(w http.ResponseWriter, _ *http.Request) {
					writeJSON(w, http.StatusOK, map[string]string{"status": "operational"})
				})
			})
		}
		if deps.WebSocket != nil {
			r.Handle("/rooms/{roomID}/ws", deps.WebSocket)
		}
		r.Get("/version", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"version": "0.1.0"})
		})
	})

	return router
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func requestLogger(logger zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("request_id", middleware.GetReqID(r.Context())).
				Dur("duration", time.Since(start)).
				Msg("http request")
		})
	}
}
