package users

import (
	"errors"
	"time"
)

var (
	ErrInvalidPushToken = errors.New("expo_push_token is required")
	ErrInvalidPlatform  = errors.New("platform must be 'ios' or 'android'")
)

// DeviceToken represents a row in the device_tokens table.
type DeviceToken struct {
	ID            string
	UserID        string
	ExpoPushToken string
	Platform      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// RegisterDeviceTokenRequest is the payload for POST /api/v1/users/device-token.
type RegisterDeviceTokenRequest struct {
	ExpoPushToken string `json:"expo_push_token"`
	Platform      string `json:"platform"`
}

// DeleteDeviceTokenRequest is the payload for DELETE /api/v1/users/device-token.
type DeleteDeviceTokenRequest struct {
	ExpoPushToken string `json:"expo_push_token"`
}

// DeviceTokenResponse exposes the persisted device token details.
type DeviceTokenResponse struct {
	ID            string    `json:"id"`
	ExpoPushToken string    `json:"expo_push_token"`
	Platform      string    `json:"platform"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func toDeviceTokenResponse(dt *DeviceToken) DeviceTokenResponse {
	return DeviceTokenResponse{
		ID:            dt.ID,
		ExpoPushToken: dt.ExpoPushToken,
		Platform:      dt.Platform,
		UpdatedAt:     dt.UpdatedAt,
	}
}
