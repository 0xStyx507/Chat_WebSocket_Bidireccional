package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	service *Service
}

type credentialsRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(w, r, &request); err != nil {
		return
	}
	result, err := h.service.Register(r.Context(), request.Email, request.DisplayName, request.Password)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}
	h.setAccessCookie(w, result.Token, r)
	writeJSON(w, http.StatusCreated, result)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(w, r, &request); err != nil {
		return
	}
	result, err := h.service.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}
	h.setAccessCookie(w, result.Token, r)
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) setAccessCookie(w http.ResponseWriter, token string, r *http.Request) {
	// #nosec G124 -- development uses HTTP; production enables Secure via configuration.
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.service.SecureCookie() || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   15 * 60,
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"code": "invalid_json", "message": "request body is invalid"})
		return err
	}
	return nil
}

func writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		status, code = http.StatusUnauthorized, "invalid_credentials"
	case errors.Is(err, ErrEmailTaken):
		status, code = http.StatusConflict, "email_taken"
	default:
		status, code = http.StatusInternalServerError, "internal_error"
	}
	message := err.Error()
	if code == "internal_error" {
		message = "request could not be completed"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": message, "request_id": middleware.GetReqID(r.Context())})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
