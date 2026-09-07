package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Environment   string
	HTTPAddr      string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	AllowedOrigin string
	OTLPEndpoint  string
}

func Load() (Config, error) {
	cfg := Config{
		Environment:   valueOr("APP_ENV", "development"),
		HTTPAddr:      valueOr("HTTP_ADDR", ":8080"),
		DatabaseURL:   valueOr("DATABASE_URL", "postgres://chat:chat@localhost:5432/chat?sslmode=disable"),
		RedisURL:      valueOr("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:     valueOr("JWT_SECRET", "development-only-secret-change-me-32-bytes"),
		AllowedOrigin: valueOr("ALLOWED_ORIGIN", "http://localhost:3000"),
		OTLPEndpoint:  valueOr("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
	}

	if cfg.Environment == "production" && len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must have at least 32 characters in production")
	}
	if strings.TrimSpace(cfg.AllowedOrigin) == "" {
		return Config{}, errors.New("ALLOWED_ORIGIN cannot be empty")
	}
	return cfg, nil
}

func valueOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
