package messages

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/example/chat-websocket-bidireccional/backend/internal/auth"
	"github.com/example/chat-websocket-bidireccional/backend/internal/rooms"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	messages Repository
	rooms    rooms.Repository
}

func NewHandler(messages Repository, rooms rooms.Repository) *Handler {
	return &Handler{messages: messages, rooms: rooms}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.UserID(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}
	roomID, err := uuid.Parse(chi.URLParam(r, "roomID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_room_id", "room id is invalid")
		return
	}
	isMember, err := h.rooms.IsMember(r.Context(), roomID, userID)
	if err != nil || !isMember {
		writeError(w, http.StatusForbidden, "room_access_denied", "you are not a member of this room")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.messages.List(r.Context(), roomID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "messages could not be loaded")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}
