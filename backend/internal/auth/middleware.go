package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type contextKey string

const claimsKey contextKey = "auth_claims"

func Middleware(tokens *TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			value := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if value == "" {
				if cookie, err := r.Cookie("access_token"); err == nil {
					value = cookie.Value
				}
			}
			claims, err := tokens.Parse(value)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"code": "unauthorized", "message": "authentication is required"})
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
		})
	}
}

func UserID(ctx context.Context) (uuid.UUID, error) {
	claims, ok := ctx.Value(claimsKey).(Claims)
	if !ok {
		return uuid.Nil, errors.New("authenticated user is missing")
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, errors.New("authenticated user is invalid")
	}
	return id, nil
}

func RequireRole(required ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(required))
	for _, role := range required {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(claimsKey).(Claims)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"code": "unauthorized", "message": "authentication is required"})
				return
			}
			for _, role := range claims.Roles {
				if _, ok := allowed[role]; ok {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeJSON(w, http.StatusForbidden, map[string]string{"code": "forbidden", "message": "this role cannot perform the operation"})
		})
	}
}
