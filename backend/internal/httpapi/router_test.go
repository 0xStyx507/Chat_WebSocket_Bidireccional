package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/chat-websocket-bidireccional/backend/internal/config"
	"github.com/rs/zerolog"
)

func TestHealth(t *testing.T) {
	router := NewRouter(zerolog.Nop(), config.Config{AllowedOrigin: "http://localhost:3000"}, Dependencies{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}
	if got := res.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected JSON content type, got %q", got)
	}
}
