package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const (
	defaultExpoPushURL = "https://exp.host/--/api/v2/push/send"
	defaultHTTPTimeout = 10 * time.Second
)

// TokenProvider retrieves all registered Expo push tokens for a given user.
type TokenProvider interface {
	GetDeviceTokensByUserID(ctx context.Context, userID string) ([]string, error)
}

type expoMessage struct {
	To    string         `json:"to"`
	Title string         `json:"title,omitempty"`
	Body  string         `json:"body,omitempty"`
	Sound string         `json:"sound,omitempty"`
	Data  map[string]any `json:"data,omitempty"`
}

type expoTicketDetails struct {
	Error string `json:"error,omitempty"`
}

type expoTicket struct {
	Status  string             `json:"status"`
	ID      string             `json:"id,omitempty"`
	Message string             `json:"message,omitempty"`
	Details *expoTicketDetails `json:"details,omitempty"`
}

type expoPushResponse struct {
	Data []expoTicket `json:"data"`
}

// ExpoClient sends push notifications via the Expo Push Notifications API v2.
type ExpoClient struct {
	tokens     TokenProvider
	httpClient *http.Client
	endpoint   string
	log        *slog.Logger
}

// NewExpoClient creates a new ExpoClient with a 10-second HTTP timeout.
func NewExpoClient(tokens TokenProvider, log *slog.Logger) *ExpoClient {
	return &ExpoClient{
		tokens: tokens,
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
		endpoint: defaultExpoPushURL,
		log:      log,
	}
}

// SendToUser looks up all Expo push tokens for the user and sends a batched push notification.
func (c *ExpoClient) SendToUser(ctx context.Context, userID string, title string, body string, data map[string]any) error {
	tokens, err := c.tokens.GetDeviceTokensByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("fetch user device tokens: %w", err)
	}
	if len(tokens) == 0 {
		return nil
	}

	messages := make([]expoMessage, 0, len(tokens))
	for _, token := range tokens {
		messages = append(messages, expoMessage{
			To:    token,
			Title: title,
			Body:  body,
			Sound: "default",
			Data:  data,
		})
	}

	payload, err := json.Marshal(messages)
	if err != nil {
		return fmt.Errorf("marshal expo push messages: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create expo push request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send expo push request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read expo push response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("expo push api returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed expoPushResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return fmt.Errorf("decode expo push response: %w", err)
	}

	for i, ticket := range parsed.Data {
		if ticket.Status == "error" {
			token := ""
			if i < len(tokens) {
				token = tokens[i]
			}
			errCode := ""
			if ticket.Details != nil {
				errCode = ticket.Details.Error
			}
			c.log.Warn("expo push ticket error",
				slog.String("user_id", userID),
				slog.String("expo_push_token", token),
				slog.String("error_code", errCode),
				slog.String("message", ticket.Message),
			)
		}
	}

	return nil
}
