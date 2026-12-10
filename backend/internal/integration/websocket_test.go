package integration

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type chatMessage struct {
	ID       string `json:"id"`
	RoomID   string `json:"room_id"`
	SenderID string `json:"sender_id"`
	Body     string `json:"body"`
}

func TestTwoClientsExchangeMessages(t *testing.T) {
	baseURL := os.Getenv("INTEGRATION_BASE_URL")
	if baseURL == "" {
		t.Skip("set INTEGRATION_BASE_URL to run the WebSocket integration test")
	}

	alice, aliceID := registerChatClient(t, baseURL, "Alice")
	bob, bobID := registerChatClient(t, baseURL, "Bob")
	if aliceID == bobID {
		t.Fatal("expected separate user accounts")
	}

	var room struct {
		ID string `json:"id"`
	}
	if status := postJSON(t, alice, baseURL+"/api/v1/rooms", map[string]string{"name": "WebSocket QA"}, &room); status != http.StatusCreated || room.ID == "" {
		t.Fatalf("create room: status=%d id=%q", status, room.ID)
	}
	roomURL := baseURL + "/api/v1/rooms/" + room.ID
	if status := postJSON(t, bob, roomURL+"/members", nil, nil); status != http.StatusNoContent {
		t.Fatalf("Bob joins room: status=%d", status)
	}

	aliceSocket := dialChatRoom(t, alice.Jar, roomURL+"/ws")
	// A successful upgrade can precede hub registration. Wait for Alice's
	// own broadcast before Bob sends; Bob's send is processed only after he is registered.
	introBody := "Alice ya está en la sala"
	introRequestID := sendChatMessage(t, aliceSocket, introBody)
	introMessage := readChatMessage(t, aliceSocket, room.ID, aliceID, introRequestID, introBody)

	bobSocket := dialChatRoom(t, bob.Jar, roomURL+"/ws")
	bobMessage := exchangeMessage(t, bobSocket, aliceSocket, room.ID, bobID, "Hola, Alice")
	aliceMessage := exchangeMessage(t, aliceSocket, bobSocket, room.ID, aliceID, "Hola, Bob")
	if aliceMessage.ID == bobMessage.ID {
		t.Fatal("expected a distinct ID for each message")
	}

	var history []chatMessage
	if status := requestJSON(t, bob, http.MethodGet, roomURL+"/messages", nil, &history); status != http.StatusOK {
		t.Fatalf("read room history: status=%d", status)
	}
	persisted := make(map[chatMessage]int)
	for _, message := range history {
		persisted[message]++
	}
	if len(history) != 3 || persisted[introMessage] != 1 || persisted[aliceMessage] != 1 || persisted[bobMessage] != 1 {
		t.Fatalf("history should contain each broadcast exactly once: %+v", history)
	}
}

func registerChatClient(t *testing.T, baseURL, displayName string) (*http.Client, string) {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	var user struct {
		ID string `json:"id"`
	}
	status := postJSON(t, client, baseURL+"/api/v1/auth/register", map[string]string{
		"email":        fmt.Sprintf("relay-qa-%s@example.com", uuid.NewString()),
		"display_name": displayName,
		"password":     "fictional-qa-password",
	}, &user)
	if status != http.StatusCreated || user.ID == "" {
		t.Fatalf("register %s: status=%d id=%q", displayName, status, user.ID)
	}
	return client, user.ID
}

func dialChatRoom(t *testing.T, jar http.CookieJar, endpoint string) *websocket.Conn {
	t.Helper()
	wsURL, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	switch wsURL.Scheme {
	case "http":
		wsURL.Scheme = "ws"
	case "https":
		wsURL.Scheme = "wss"
	default:
		t.Fatalf("unexpected integration URL scheme: %s", wsURL.Scheme)
	}
	dialer := websocket.Dialer{Jar: jar, HandshakeTimeout: 5 * time.Second}
	conn, response, err := dialer.Dial(wsURL.String(), nil)
	if err != nil {
		if response != nil {
			defer response.Body.Close()
			t.Fatalf("connect room WebSocket: status=%d: %v", response.StatusCode, err)
		}
		t.Fatalf("connect room WebSocket: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func exchangeMessage(t *testing.T, sender, peer *websocket.Conn, roomID, senderID, body string) chatMessage {
	t.Helper()
	requestID := sendChatMessage(t, sender, body)
	received := readChatMessage(t, peer, roomID, senderID, requestID, body)
	if echo := readChatMessage(t, sender, roomID, senderID, requestID, body); echo != received {
		t.Fatalf("sender and peer received different messages: %+v, %+v", echo, received)
	}
	return received
}

func sendChatMessage(t *testing.T, sender *websocket.Conn, body string) string {
	t.Helper()
	requestID := uuid.NewString()
	if err := sender.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := sender.WriteJSON(map[string]string{"type": "message.send", "request_id": requestID, "body": body}); err != nil {
		t.Fatalf("send message: %v", err)
	}
	return requestID
}

func readChatMessage(t *testing.T, conn *websocket.Conn, roomID, senderID, requestID, body string) chatMessage {
	t.Helper()
	var event struct {
		Type      string      `json:"type"`
		RequestID string      `json:"request_id"`
		RoomID    string      `json:"room_id"`
		Message   chatMessage `json:"message"`
	}
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("read broadcast for %q: %v", body, err)
	}
	message := event.Message
	if event.Type != "message.created" || event.RequestID != requestID || event.RoomID != roomID ||
		message.ID == "" || message.RoomID != roomID || message.SenderID != senderID || message.Body != body {
		t.Fatalf("unexpected broadcast for %q: %+v", body, event)
	}
	return message
}
