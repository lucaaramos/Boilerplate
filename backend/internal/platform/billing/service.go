package billing

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"strings"
	"time"
)

// Service encapsulates RevenueCat webhook validation and subscription synchronization logic.
type Service struct {
	repo          Repository
	webhookSecret string
	log           *slog.Logger
}

// NewService creates a new billing Service.
func NewService(repo Repository, webhookSecret string, log *slog.Logger) *Service {
	return &Service{
		repo:          repo,
		webhookSecret: webhookSecret,
		log:           log,
	}
}

// VerifyAuthorization validates the Authorization header against the configured webhook secret
// using constant-time comparison. It accepts either "<secret>" or "Bearer <secret>".
func (s *Service) VerifyAuthorization(authHeader string) bool {
	if s.webhookSecret == "" {
		return false
	}
	token := strings.TrimSpace(authHeader)
	if token == "" {
		return false
	}
	if len(token) > 7 && strings.EqualFold(token[:7], "Bearer ") {
		token = strings.TrimSpace(token[7:])
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(s.webhookSecret)) == 1
}

// ProcessWebhook parses a raw RevenueCat webhook JSON payload, persists the event idempotently,
// and updates the user's Pro subscription status accordingly.
func (s *Service) ProcessWebhook(ctx context.Context, rawPayload []byte) error {
	var payload RevenueCatWebhookPayload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return ErrInvalidWebhookPayload
	}

	eventID := strings.TrimSpace(payload.Event.ID)
	eventType := strings.ToUpper(strings.TrimSpace(payload.Event.Type))
	if eventID == "" || eventType == "" {
		return ErrInvalidWebhookPayload
	}

	appUserID := strings.TrimSpace(payload.Event.AppUserID)
	var userIDPtr *string
	if appUserID != "" && isValidUUID(appUserID) {
		userIDPtr = &appUserID
	} else {
		s.log.Warn("revenuecat webhook has missing or invalid app_user_id; storing event with null user_id",
			slog.String("event_id", eventID),
			slog.String("event_type", eventType),
			slog.String("app_user_id", appUserID),
		)
	}

	var expiresAt *time.Time
	if payload.Event.ExpirationAtMs != nil && *payload.Event.ExpirationAtMs > 0 {
		t := time.UnixMilli(*payload.Event.ExpirationAtMs).UTC()
		expiresAt = &t
	}

	params := ProcessEventParams{
		EventID:    eventID,
		EventType:  eventType,
		UserID:     userIDPtr,
		ProductID:  nullableString(payload.Event.ProductID),
		Store:      nullableString(payload.Event.Store),
		ExpiresAt:  expiresAt,
		RawPayload: rawPayload,
		Action:     actionForEventType(eventType),
	}

	result, err := s.repo.ProcessSubscriptionEvent(ctx, params)
	if err != nil {
		return err
	}

	if result.Duplicate {
		s.log.Info("duplicate revenuecat webhook event ignored",
			slog.String("event_id", eventID),
			slog.String("event_type", eventType),
		)
		return nil
	}

	if userIDPtr != nil && !result.UserFound {
		s.log.Warn("revenuecat webhook user not found; stored event with null user_id",
			slog.String("event_id", eventID),
			slog.String("event_type", eventType),
			slog.String("app_user_id", appUserID),
		)
	}

	return nil
}

func actionForEventType(eventType string) SubscriptionAction {
	switch eventType {
	case "INITIAL_PURCHASE", "RENEWAL", "UNCANCELLATION", "PRODUCT_CHANGE":
		return ActionActivatePro
	case "EXPIRATION":
		return ActionDeactivatePro
	case "CANCELLATION", "BILLING_ISSUE", "TEST":
		return ActionAuditOnly
	default:
		return ActionAuditOnly
	}
}

func nullableString(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// isValidUUID checks standard 36-character UUID syntax (8-4-4-4-12 hex digits).
func isValidUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
