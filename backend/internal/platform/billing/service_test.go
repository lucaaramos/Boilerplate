package billing

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

type memoryUserState struct {
	isPro        bool
	proExpiresAt *time.Time
}

type memoryBillingRepo struct {
	users  map[string]*memoryUserState
	events map[string]ProcessEventParams
}

func newMemoryBillingRepo(userIDs ...string) *memoryBillingRepo {
	users := make(map[string]*memoryUserState, len(userIDs))
	for _, id := range userIDs {
		users[id] = &memoryUserState{}
	}
	return &memoryBillingRepo{
		users:  users,
		events: make(map[string]ProcessEventParams),
	}
}

func (m *memoryBillingRepo) ProcessSubscriptionEvent(_ context.Context, params ProcessEventParams) (ProcessEventResult, error) {
	var resolvedUserID *string
	userFound := false

	if params.UserID != nil {
		if _, ok := m.users[*params.UserID]; ok {
			resolvedUserID = params.UserID
			userFound = true
		}
	}

	if _, exists := m.events[params.EventID]; exists {
		return ProcessEventResult{Duplicate: true, UserFound: userFound}, nil
	}

	stored := params
	stored.UserID = resolvedUserID
	m.events[params.EventID] = stored

	if resolvedUserID != nil {
		u := m.users[*resolvedUserID]
		switch params.Action {
		case ActionActivatePro:
			u.isPro = true
			u.proExpiresAt = params.ExpiresAt
		case ActionDeactivatePro:
			u.isPro = false
		}
	}

	return ProcessEventResult{Duplicate: false, UserFound: userFound}, nil
}

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestVerifyAuthorization(t *testing.T) {
	svc := NewService(newMemoryBillingRepo(), "super-secret-123", newDiscardLogger())

	if !svc.VerifyAuthorization("super-secret-123") {
		t.Fatal("expected exact secret to succeed")
	}
	if !svc.VerifyAuthorization("Bearer super-secret-123") {
		t.Fatal("expected Bearer secret to succeed")
	}
	if !svc.VerifyAuthorization("bearer super-secret-123") {
		t.Fatal("expected case-insensitive bearer secret to succeed")
	}
	if svc.VerifyAuthorization("wrong-secret") {
		t.Fatal("expected wrong secret to fail")
	}
	if svc.VerifyAuthorization("") {
		t.Fatal("expected empty header to fail")
	}
}

func TestRevenueCatWebhookFlow(t *testing.T) {
	const userID = "11111111-1111-1111-1111-111111111111"
	const missingUserID = "99999999-9999-9999-9999-999999999999"

	repo := newMemoryBillingRepo(userID)
	svc := NewService(repo, "test-secret", newDiscardLogger())
	ctx := context.Background()

	// 1. INITIAL_PURCHASE with unknown extra fields (must NOT fail)
	initialPayload := []byte(`{
		"api_version": "1.0",
		"event": {
			"id": "evt-001",
			"type": "INITIAL_PURCHASE",
			"app_user_id": "11111111-1111-1111-1111-111111111111",
			"product_id": "pro_monthly",
			"store": "APP_STORE",
			"expiration_at_ms": 1893456000000,
			"some_future_field": { "nested": true }
		}
	}`)
	if err := svc.ProcessWebhook(ctx, initialPayload); err != nil {
		t.Fatalf("INITIAL_PURCHASE failed: %v", err)
	}
	if !repo.users[userID].isPro {
		t.Fatal("expected user to be pro after INITIAL_PURCHASE")
	}
	if repo.users[userID].proExpiresAt == nil || repo.users[userID].proExpiresAt.UnixMilli() != 1893456000000 {
		t.Fatalf("unexpected pro_expires_at: %v", repo.users[userID].proExpiresAt)
	}

	// 2. Duplicate event_id is idempotent (ignored without error)
	if err := svc.ProcessWebhook(ctx, initialPayload); err != nil {
		t.Fatalf("duplicate event should not error: %v", err)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected 1 stored event, got %d", len(repo.events))
	}

	// 3. CANCELLATION audits only (must keep is_pro = true)
	cancelPayload := []byte(`{
		"event": {
			"id": "evt-002",
			"type": "CANCELLATION",
			"app_user_id": "11111111-1111-1111-1111-111111111111",
			"product_id": "pro_monthly",
			"store": "APP_STORE"
		}
	}`)
	if err := svc.ProcessWebhook(ctx, cancelPayload); err != nil {
		t.Fatalf("CANCELLATION failed: %v", err)
	}
	if !repo.users[userID].isPro {
		t.Fatal("expected user to remain pro after CANCELLATION")
	}

	// 4. EXPIRATION deactivates Pro
	expirePayload := []byte(`{
		"event": {
			"id": "evt-003",
			"type": "EXPIRATION",
			"app_user_id": "11111111-1111-1111-1111-111111111111",
			"product_id": "pro_monthly",
			"store": "APP_STORE"
		}
	}`)
	if err := svc.ProcessWebhook(ctx, expirePayload); err != nil {
		t.Fatalf("EXPIRATION failed: %v", err)
	}
	if repo.users[userID].isPro {
		t.Fatal("expected user to be non-pro after EXPIRATION")
	}

	// 5. Invalid UUID app_user_id records event with user_id = nil and returns nil
	invalidUUIDPayload := []byte(`{
		"event": {
			"id": "evt-004",
			"type": "INITIAL_PURCHASE",
			"app_user_id": "$RCAnonymousID:abc123",
			"product_id": "pro_monthly"
		}
	}`)
	if err := svc.ProcessWebhook(ctx, invalidUUIDPayload); err != nil {
		t.Fatalf("invalid UUID event should succeed: %v", err)
	}
	if stored := repo.events["evt-004"]; stored.UserID != nil {
		t.Fatalf("expected nil user_id for invalid UUID, got %v", *stored.UserID)
	}

	// 6. Valid UUID that does not exist in users records event with user_id = nil and returns nil
	missingUserPayload := []byte(`{
		"event": {
			"id": "evt-005",
			"type": "INITIAL_PURCHASE",
			"app_user_id": "` + missingUserID + `"
		}
	}`)
	if err := svc.ProcessWebhook(ctx, missingUserPayload); err != nil {
		t.Fatalf("missing user event should succeed: %v", err)
	}
	if stored := repo.events["evt-005"]; stored.UserID != nil {
		t.Fatalf("expected nil user_id for missing user, got %v", *stored.UserID)
	}

	// 7. Malformed JSON returns ErrInvalidWebhookPayload
	if err := svc.ProcessWebhook(ctx, []byte(`{invalid`)); !errors.Is(err, ErrInvalidWebhookPayload) {
		t.Fatalf("expected ErrInvalidWebhookPayload, got %v", err)
	}
}
