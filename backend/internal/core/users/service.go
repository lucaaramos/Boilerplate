package users

import (
	"context"
	"strings"
)

// Service encapsulates business rules for user device token management.
type Service struct {
	repo Repository
}

// NewService creates a new users Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) RegisterDeviceToken(ctx context.Context, userID string, req RegisterDeviceTokenRequest) (*DeviceTokenResponse, error) {
	token := strings.TrimSpace(req.ExpoPushToken)
	if token == "" {
		return nil, ErrInvalidPushToken
	}

	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if platform != "ios" && platform != "android" {
		return nil, ErrInvalidPlatform
	}

	dt, err := s.repo.UpsertDeviceToken(ctx, userID, token, platform)
	if err != nil {
		return nil, err
	}

	res := toDeviceTokenResponse(dt)
	return &res, nil
}

func (s *Service) DeleteDeviceToken(ctx context.Context, userID string, req DeleteDeviceTokenRequest) error {
	token := strings.TrimSpace(req.ExpoPushToken)
	if token == "" {
		return ErrInvalidPushToken
	}

	return s.repo.DeleteDeviceToken(ctx, userID, token)
}
