package rooms

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/example/chat-websocket-bidireccional/backend/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	repository Repository
}

type createRoomRequest struct {
	Name string `json:"name"`
}

func NewHandler(repository Repository) *Handler {
	return &Handler{repository: repository}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.UserID(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}
	var request createRoomRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body is invalid")
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	if len(request.Name) < 2 || len(request.Name) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_name", "room name must have between 2 and 100 characters")
		return
	}
	room, err := h.repository.Create(r.Context(), request.Name, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "room could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, room)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.repository.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "rooms could not be loaded")
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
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
	if err := h.repository.AddMember(r.Context(), roomID, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "room membership could not be created")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}
