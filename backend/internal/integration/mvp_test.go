package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMVPFlowAgainstRunningServer(t *testing.T) {
	baseURL := os.Getenv("INTEGRATION_BASE_URL")
	if baseURL == "" {
		t.Skip("set INTEGRATION_BASE_URL to run the PostgreSQL-backed integration test")
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	email := fmt.Sprintf("integration-%s@example.com", uuid.NewString())

	var registered struct {
		ID string `json:"id"`
	}
	status := postJSON(t, client, baseURL+"/api/v1/auth/register", map[string]string{
		"email":        email,
		"display_name": "Integration QA",
		"password":     "correct-password",
	}, &registered)
	if status != http.StatusCreated || registered.ID == "" {
		t.Fatalf("register: status=%d id=%q", status, registered.ID)
	}

	var room struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	status = postJSON(t, client, baseURL+"/api/v1/rooms", map[string]string{"name": "Integration Room"}, &room)
	if status != http.StatusCreated || room.ID == "" || room.Name != "Integration Room" {
		t.Fatalf("create room: status=%d room=%+v", status, room)
	}

	var rooms []struct {
		ID string `json:"id"`
	}
	status = requestJSON(t, client, http.MethodGet, baseURL+"/api/v1/rooms", nil, &rooms)
	if status != http.StatusOK || !containsRoom(rooms, room.ID) {
		t.Fatalf("list rooms: status=%d rooms=%+v", status, rooms)
	}

	var messages []json.RawMessage
	status = requestJSON(t, client, http.MethodGet, baseURL+"/api/v1/rooms/"+room.ID+"/messages", nil, &messages)
	if status != http.StatusOK || len(messages) != 0 {
		t.Fatalf("list messages: status=%d messages=%d", status, len(messages))
	}

	status = requestJSON(t, client, http.MethodGet, baseURL+"/api/v1/admin/status", nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("user admin access: status=%d", status)
	}
}

func postJSON(t *testing.T, client *http.Client, url string, input any, output any) int {
	t.Helper()
	return requestJSON(t, client, http.MethodPost, url, input, output)
}

func requestJSON(t *testing.T, client *http.Client, method, url string, input any, output any) int {
	t.Helper()
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatal(err)
	}
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if output != nil {
		if err := json.NewDecoder(response.Body).Decode(output); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode
}

func containsRoom(rooms []struct {
	ID string `json:"id"`
}, wanted string) bool {
	for _, room := range rooms {
		if room.ID == wanted {
			return true
		}
	}
	return false
}
