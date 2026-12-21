package push

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubTokenProvider struct {
	tokens map[string][]string
}

func (s *stubTokenProvider) GetDeviceTokensByUserID(_ context.Context, userID string) ([]string, error) {
	return s.tokens[userID], nil
}

func TestExpoClientSendToUser(t *testing.T) {
	const userID = "11111111-1111-1111-1111-111111111111"

	var receivedMessages []expoMessage
	var receivedContentType string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		receivedContentType = r.Header.Get("Content-Type")

		if err := json.NewDecoder(r.Body).Decode(&receivedMessages); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"data": [
				{ "status": "ok", "id": "ticket-1" },
				{
					"status": "error",
					"message": "Device not registered",
					"details": { "error": "DeviceNotRegistered" }
				}
			]
		}`))
	}))
	defer server.Close()

	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, nil))

	provider := &stubTokenProvider{
		tokens: map[string][]string{
			userID: {
				"ExponentPushToken[valid-1]",
				"ExponentPushToken[stale-2]",
			},
		},
	}

	client := NewExpoClient(provider, log)
	client.endpoint = server.URL

	err := client.SendToUser(
		context.Background(),
		userID,
		"Recordatorio",
		"Tienes una tarea pendiente",
		map[string]any{"screen": "home"},
	)
	if err != nil {
		t.Fatalf("SendToUser failed: %v", err)
	}

	if receivedContentType != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", receivedContentType)
	}
	if len(receivedMessages) != 2 {
		t.Fatalf("expected 2 batched messages, got %d", len(receivedMessages))
	}
	if receivedMessages[0].To != "ExponentPushToken[valid-1]" || receivedMessages[0].Title != "Recordatorio" {
		t.Fatalf("unexpected first message: %+v", receivedMessages[0])
	}
	if receivedMessages[1].To != "ExponentPushToken[stale-2]" || receivedMessages[1].Data["screen"] != "home" {
		t.Fatalf("unexpected second message: %+v", receivedMessages[1])
	}

	logOutput := logBuf.String()
	if !strings.Contains(logOutput, "DeviceNotRegistered") || !strings.Contains(logOutput, "ExponentPushToken[stale-2]") {
		t.Fatalf("expected warning log for DeviceNotRegistered, got: %s", logOutput)
	}
}

func TestExpoClientSendToUserNoTokens(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	var logBuf bytes.Buffer
	client := NewExpoClient(&stubTokenProvider{tokens: map[string][]string{}}, slog.New(slog.NewTextHandler(&logBuf, nil)))
	client.endpoint = server.URL

	if err := client.SendToUser(context.Background(), "no-tokens-user", "Hi", "Body", nil); err != nil {
		t.Fatalf("expected nil error when user has no tokens, got %v", err)
	}
	if called {
		t.Fatal("expected no HTTP call when user has no tokens")
	}
}

func TestExpoClientSendToUserHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream unavailable"))
	}))
	defer server.Close()

	var logBuf bytes.Buffer
	provider := &stubTokenProvider{
		tokens: map[string][]string{
			"user-1": {"ExponentPushToken[abc]"},
		},
	}
	client := NewExpoClient(provider, slog.New(slog.NewTextHandler(&logBuf, nil)))
	client.endpoint = server.URL

	if err := client.SendToUser(context.Background(), "user-1", "Hi", "Body", nil); err == nil {
		t.Fatal("expected error on 502 response")
	}
}
