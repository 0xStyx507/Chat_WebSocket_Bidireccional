package ws

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/example/chat-websocket-bidireccional/backend/internal/auth"
	"github.com/example/chat-websocket-bidireccional/backend/internal/messages"
	"github.com/example/chat-websocket-bidireccional/backend/internal/observability"
	"github.com/example/chat-websocket-bidireccional/backend/internal/rooms"
	"github.com/example/chat-websocket-bidireccional/backend/internal/tasks"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
)

const (
	maxMessageSize = 4000
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
)

var defaultUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type Handler struct {
	tokens        *auth.TokenManager
	rooms         rooms.Repository
	messages      messages.Repository
	hub           *Hub
	allowedOrigin string
	tasks         *tasks.Queue
	metrics       *observability.Metrics
	logger        zerolog.Logger
}

type envelope struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Body      string `json:"body"`
}

type event struct {
	Type      string           `json:"type"`
	EventID   string           `json:"event_id"`
	RoomID    uuid.UUID        `json:"room_id"`
	Message   messages.Message `json:"message"`
	RequestID string           `json:"request_id,omitempty"`
}

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	hub      *Hub
	roomID   uuid.UUID
	userID   uuid.UUID
	closeCh  chan struct{}
	closeMux sync.Once
}

func NewHandler(tokens *auth.TokenManager, roomRepo rooms.Repository, messageRepo messages.Repository, allowedOrigin string, taskQueue *tasks.Queue, metrics *observability.Metrics, logger zerolog.Logger) *Handler {
	return &Handler{tokens: tokens, rooms: roomRepo, messages: messageRepo, hub: NewHub(), allowedOrigin: allowedOrigin, tasks: taskQueue, metrics: metrics, logger: logger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims, err := h.authenticate(r)
	if err != nil {
		http.Error(w, "authentication is required", http.StatusUnauthorized)
		return
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		http.Error(w, "invalid user", http.StatusUnauthorized)
		return
	}
	roomID, err := uuid.Parse(chi.URLParam(r, "roomID"))
	if err != nil {
		http.Error(w, "invalid room", http.StatusBadRequest)
		return
	}
	isMember, err := h.rooms.IsMember(r.Context(), roomID, userID)
	if err != nil || !isMember {
		http.Error(w, "room access denied", http.StatusForbidden)
		return
	}

	upgrader := defaultUpgrader
	upgrader.CheckOrigin = func(request *http.Request) bool {
		origin := request.Header.Get("Origin")
		return origin == "" || origin == h.allowedOrigin
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{conn: conn, send: make(chan []byte, 32), hub: h.hub, roomID: roomID, userID: userID, closeCh: make(chan struct{})}
	h.hub.Register(client)
	if h.metrics != nil {
		h.metrics.WebSocketConnected()
	}
	defer func() {
		h.hub.Unregister(client)
		if h.metrics != nil {
			h.metrics.WebSocketDisconnected()
		}
		client.closeOnce()
	}()

	// Once the browser sees this frame, the subscription can receive live
	// messages while it reconciles persisted history over HTTP.
	_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	if err := conn.WriteJSON(struct {
		Type   string    `json:"type"`
		RoomID uuid.UUID `json:"room_id"`
	}{Type: "connection.ready", RoomID: roomID}); err != nil {
		return
	}

	go client.writePump()
	client.readPump(h)
}

func (h *Handler) authenticate(r *http.Request) (auth.Claims, error) {
	if cookie, err := r.Cookie("access_token"); err == nil {
		return h.tokens.Parse(cookie.Value)
	}
	queryToken := strings.TrimSpace(r.URL.Query().Get("token"))
	if queryToken == "" {
		return auth.Claims{}, errors.New("missing token")
	}
	return h.tokens.Parse(queryToken)
}

func (c *Client) readPump(h *Handler) {
	c.conn.SetReadLimit(maxMessageSize + 1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var input envelope
		if err := json.Unmarshal(raw, &input); err != nil || input.Type != "message.send" {
			if h.metrics != nil {
				h.metrics.WebSocketMessage("rejected")
			}
			continue
		}
		input.Body = strings.TrimSpace(input.Body)
		if len(input.Body) == 0 || len(input.Body) > maxMessageSize {
			if h.metrics != nil {
				h.metrics.WebSocketMessage("rejected")
			}
			continue
		}
		message, err := h.messages.Create(context.Background(), c.roomID, c.userID, input.Body)
		if err != nil {
			continue
		}
		if h.metrics != nil {
			h.metrics.WebSocketMessage("created")
		}
		payload, err := json.Marshal(event{Type: "message.created", EventID: uuid.NewString(), RoomID: c.roomID, Message: message, RequestID: input.RequestID})
		if err == nil {
			h.hub.Broadcast(c.roomID, payload)
		}
		if h.tasks != nil {
			if err := h.tasks.EnqueueMessageAudit(context.Background(), message); err != nil {
				h.logger.Warn().Err(err).Str("message_id", message.ID.String()).Msg("message audit enqueue failed")
			}
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case payload := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.closeCh:
			return
		}
	}
}

func (c *Client) closeOnce() {
	c.closeMux.Do(func() {
		close(c.closeCh)
		_ = c.conn.Close()
	})
}
