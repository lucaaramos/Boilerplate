package config

import (
	"fmt"
	"os"
	"strings"
)

const defaultDevRevenueCatWebhookSecret = "dev-revenuecat-webhook-secret"

// Config holds the runtime configuration for the API server.
type Config struct {
	Env                     string
	Port                    string
	DatabaseURL             string
	JWTAccessSecret         string
	JWTRefreshSecret        string
	RevenueCatWebhookSecret string
}

// Load reads and validates all required environment variables.
// It fails fast by returning an error if any critical variable is missing or invalid.
func Load() (*Config, error) {
	cfg := &Config{
		Env:                     getEnvOrDefault("ENV", "development"),
		Port:                    getEnvOrDefault("PORT", "8080"),
		DatabaseURL:             strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTAccessSecret:         strings.TrimSpace(os.Getenv("JWT_ACCESS_SECRET")),
		JWTRefreshSecret:        strings.TrimSpace(os.Getenv("JWT_REFRESH_SECRET")),
		RevenueCatWebhookSecret: strings.TrimSpace(os.Getenv("REVENUECAT_WEBHOOK_SECRET")),
	}

	switch cfg.Env {
	case "development", "staging", "production":
	default:
		return nil, fmt.Errorf("invalid ENV value %q: must be development, staging, or production", cfg.Env)
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.JWTAccessSecret == "" {
		missing = append(missing, "JWT_ACCESS_SECRET")
	}
	if cfg.JWTRefreshSecret == "" {
		missing = append(missing, "JWT_REFRESH_SECRET")
	}
	if cfg.RevenueCatWebhookSecret == "" {
		if cfg.Env == "development" {
			cfg.RevenueCatWebhookSecret = defaultDevRevenueCatWebhookSecret
		} else {
			missing = append(missing, "REVENUECAT_WEBHOOK_SECRET")
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
