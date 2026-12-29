package users

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryRepo struct {
	tokens map[string]*DeviceToken // keyed by expo_push_token
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		tokens: make(map[string]*DeviceToken),
	}
}

func (m *memoryRepo) UpsertDeviceToken(_ context.Context, userID, expoPushToken, platform string) (*DeviceToken, error) {
	now := time.Now().UTC()
	existing, ok := m.tokens[expoPushToken]
	if ok {
		existing.UserID = userID
		existing.Platform = platform
		existing.UpdatedAt = now
		return existing, nil
	}

	dt := &DeviceToken{
		ID:            "22222222-2222-2222-2222-222222222222",
		UserID:        userID,
		ExpoPushToken: expoPushToken,
		Platform:      platform,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	m.tokens[expoPushToken] = dt
	return dt, nil
}

func (m *memoryRepo) DeleteDeviceToken(_ context.Context, userID, expoPushToken string) error {
	if dt, ok := m.tokens[expoPushToken]; ok && dt.UserID == userID {
		delete(m.tokens, expoPushToken)
	}
	return nil
}

func (m *memoryRepo) GetDeviceTokensByUserID(_ context.Context, userID string) ([]string, error) {
	var res []string
	for _, dt := range m.tokens {
		if dt.UserID == userID {
			res = append(res, dt.ExpoPushToken)
		}
	}
	return res, nil
}

func TestUsersDeviceTokenFlow(t *testing.T) {
	repo := newMemoryRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userA := "11111111-1111-1111-1111-111111111111"
	userB := "33333333-3333-3333-3333-333333333333"
	token := "ExponentPushToken[abc123]"

	// Empty token
	if _, err := svc.RegisterDeviceToken(ctx, userA, RegisterDeviceTokenRequest{
		ExpoPushToken: "   ",
		Platform:      "ios",
	}); !errors.Is(err, ErrInvalidPushToken) {
		t.Fatalf("expected ErrInvalidPushToken, got %v", err)
	}

	// Invalid platform
	if _, err := svc.RegisterDeviceToken(ctx, userA, RegisterDeviceTokenRequest{
		ExpoPushToken: token,
		Platform:      "web",
	}); !errors.Is(err, ErrInvalidPlatform) {
		t.Fatalf("expected ErrInvalidPlatform, got %v", err)
	}

	// Valid registration (with normalization)
	res, err := svc.RegisterDeviceToken(ctx, userA, RegisterDeviceTokenRequest{
		ExpoPushToken: "  " + token + " ",
		Platform:      " iOS ",
	})
	if err != nil {
		t.Fatalf("register device token failed: %v", err)
	}
	if res.ExpoPushToken != token || res.Platform != "ios" {
		t.Fatalf("unexpected response: %+v", res)
	}

	tokensA, err := repo.GetDeviceTokensByUserID(ctx, userA)
	if err != nil || len(tokensA) != 1 || tokensA[0] != token {
		t.Fatalf("expected 1 token for userA, got %v (err=%v)", tokensA, err)
	}

	// Same device switches to userB (UPSERT reassigns ownership)
	res, err = svc.RegisterDeviceToken(ctx, userB, RegisterDeviceTokenRequest{
		ExpoPushToken: token,
		Platform:      "android",
	})
	if err != nil {
		t.Fatalf("reassign device token failed: %v", err)
	}
	if res.Platform != "android" {
		t.Fatalf("expected platform android, got %q", res.Platform)
	}

	tokensA, _ = repo.GetDeviceTokensByUserID(ctx, userA)
	tokensB, _ := repo.GetDeviceTokensByUserID(ctx, userB)
	if len(tokensA) != 0 || len(tokensB) != 1 {
		t.Fatalf("expected token reassigned from userA (%d) to userB (%d)", len(tokensA), len(tokensB))
	}

	// Delete with empty token fails
	if err := svc.DeleteDeviceToken(ctx, userB, DeleteDeviceTokenRequest{ExpoPushToken: ""}); !errors.Is(err, ErrInvalidPushToken) {
		t.Fatalf("expected ErrInvalidPushToken on delete, got %v", err)
	}

	// Delete by non-owner does not remove userB's token
	if err := svc.DeleteDeviceToken(ctx, userA, DeleteDeviceTokenRequest{ExpoPushToken: token}); err != nil {
		t.Fatalf("delete by non-owner failed: %v", err)
	}
	tokensB, _ = repo.GetDeviceTokensByUserID(ctx, userB)
	if len(tokensB) != 1 {
		t.Fatalf("expected userB token to remain, got %d", len(tokensB))
	}

	// Delete by owner removes token
	if err := svc.DeleteDeviceToken(ctx, userB, DeleteDeviceTokenRequest{ExpoPushToken: token}); err != nil {
		t.Fatalf("delete by owner failed: %v", err)
	}
	tokensB, _ = repo.GetDeviceTokensByUserID(ctx, userB)
	if len(tokensB) != 0 {
		t.Fatalf("expected 0 tokens for userB after delete, got %d", len(tokensB))
	}
}
