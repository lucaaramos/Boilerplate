package users

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the persistence contract for user device tokens.
type Repository interface {
	UpsertDeviceToken(ctx context.Context, userID, expoPushToken, platform string) (*DeviceToken, error)
	DeleteDeviceToken(ctx context.Context, userID, expoPushToken string) error
	GetDeviceTokensByUserID(ctx context.Context, userID string) ([]string, error)
}

// PostgresRepository implements Repository using raw parameterized SQL over pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) UpsertDeviceToken(ctx context.Context, userID, expoPushToken, platform string) (*DeviceToken, error) {
	const query = `
		INSERT INTO device_tokens (user_id, expo_push_token, platform)
		VALUES ($1::uuid, $2, $3)
		ON CONFLICT (expo_push_token)
		DO UPDATE SET
			user_id = EXCLUDED.user_id,
			platform = EXCLUDED.platform,
			updated_at = NOW()
		RETURNING id::text, user_id::text, expo_push_token, platform, created_at, updated_at
	`

	var dt DeviceToken
	err := r.pool.QueryRow(ctx, query, userID, expoPushToken, platform).Scan(
		&dt.ID,
		&dt.UserID,
		&dt.ExpoPushToken,
		&dt.Platform,
		&dt.CreatedAt,
		&dt.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert device token: %w", err)
	}

	return &dt, nil
}

func (r *PostgresRepository) DeleteDeviceToken(ctx context.Context, userID, expoPushToken string) error {
	const query = `
		DELETE FROM device_tokens
		WHERE user_id = $1::uuid AND expo_push_token = $2
	`

	if _, err := r.pool.Exec(ctx, query, userID, expoPushToken); err != nil {
		return fmt.Errorf("delete device token: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetDeviceTokensByUserID(ctx context.Context, userID string) ([]string, error) {
	const query = `
		SELECT expo_push_token
		FROM device_tokens
		WHERE user_id = $1::uuid
		ORDER BY updated_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get device tokens by user id: %w", err)
	}
	defer rows.Close()

	var tokens []string
	for rows.Next() {
		var token string
		if err := rows.Scan(&token); err != nil {
			return nil, fmt.Errorf("scan device token: %w", err)
		}
		tokens = append(tokens, token)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate device tokens: %w", err)
	}

	return tokens, nil
}
