package billing

import (
	"errors"
	"time"
)

var (
	ErrInvalidWebhookPayload = errors.New("invalid revenuecat webhook payload")
)

// SubscriptionAction defines how a RevenueCat event affects a user's Pro status.
type SubscriptionAction int

const (
	ActionAuditOnly SubscriptionAction = iota
	ActionActivatePro
	ActionDeactivatePro
)

// RevenueCatWebhookPayload represents the top-level webhook envelope from RevenueCat.
// Unknown fields are intentionally allowed to remain forward-compatible with RevenueCat API changes.
type RevenueCatWebhookPayload struct {
	APIVersion string          `json:"api_version"`
	Event      RevenueCatEvent `json:"event"`
}

// RevenueCatEvent captures the fields extracted from a RevenueCat webhook event.
type RevenueCatEvent struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	AppUserID      string `json:"app_user_id"`
	ProductID      string `json:"product_id"`
	Store          string `json:"store"`
	ExpirationAtMs *int64 `json:"expiration_at_ms"`
}

// ProcessEventParams holds the normalized data persisted inside a single SQL transaction.
type ProcessEventParams struct {
	EventID    string
	EventType  string
	UserID     *string
	ProductID  *string
	Store      *string
	ExpiresAt  *time.Time
	RawPayload []byte
	Action     SubscriptionAction
}

// ProcessEventResult reports the outcome of processing a subscription event.
type ProcessEventResult struct {
	Duplicate bool
	UserFound bool
}
