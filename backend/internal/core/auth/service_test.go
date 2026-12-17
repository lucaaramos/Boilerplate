package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryRepo struct {
	usersByEmail map[string]*User
	usersByID    map[string]*User
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		usersByEmail: make(map[string]*User),
		usersByID:    make(map[string]*User),
	}
}

func (m *memoryRepo) CreateUser(_ context.Context, email, passwordHash string) (*User, error) {
	if _, exists := m.usersByEmail[email]; exists {
		return nil, ErrEmailAlreadyExists
	}
	now := time.Now().UTC()
	u := &User{
		ID:           "11111111-1111-1111-1111-111111111111",
		Email:        email,
		PasswordHash: passwordHash,
		IsPro:        false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	m.usersByEmail[email] = u
	m.usersByID[u.ID] = u
	return u, nil
}

func (m *memoryRepo) GetUserByEmail(_ context.Context, email string) (*User, error) {
	u, ok := m.usersByEmail[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *memoryRepo) GetUserByID(_ context.Context, id string) (*User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func TestAuthServiceFlow(t *testing.T) {
	repo := newMemoryRepo()
	svc := NewService(repo, "test-access-secret", "test-refresh-secret")
	ctx := context.Background()

	// Invalid email
	if _, err := svc.Register(ctx, RegisterRequest{Email: "not-an-email", Password: "password123"}); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}

	// Short password
	if _, err := svc.Register(ctx, RegisterRequest{Email: "user@example.com", Password: "short"}); !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}

	// Successful register
	regRes, err := svc.Register(ctx, RegisterRequest{Email: "  User@Example.com ", Password: "password123"})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if regRes.User.Email != "user@example.com" {
		t.Fatalf("expected normalized email user@example.com, got %q", regRes.User.Email)
	}
	if regRes.AccessToken == "" || regRes.RefreshToken == "" {
		t.Fatalf("expected non-empty tokens")
	}

	// Duplicate register
	if _, err := svc.Register(ctx, RegisterRequest{Email: "user@example.com", Password: "password123"}); !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}

	// Login with wrong password
	if _, err := svc.Login(ctx, LoginRequest{Email: "user@example.com", Password: "wrongpassword"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Login success
	loginRes, err := svc.Login(ctx, LoginRequest{Email: "user@example.com", Password: "password123"})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	// Refresh with access token must fail
	if _, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: loginRes.AccessToken}); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("expected ErrInvalidRefreshToken when using access token, got %v", err)
	}

	// Refresh with valid refresh token
	refreshed, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: loginRes.RefreshToken})
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" {
		t.Fatalf("expected non-empty refreshed tokens")
	}

	// GetMe
	me, err := svc.GetMe(ctx, regRes.User.ID)
	if err != nil {
		t.Fatalf("get me failed: %v", err)
	}
	if me.ID != regRes.User.ID || me.Email != "user@example.com" || me.IsPro {
		t.Fatalf("unexpected GetMe response: %+v", me)
	}
}
