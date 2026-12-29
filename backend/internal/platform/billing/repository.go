package billing

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolationCode = "23505"

// Repository defines the persistence contract for RevenueCat subscription events.
type Repository interface {
	ProcessSubscriptionEvent(ctx context.Context, params ProcessEventParams) (ProcessEventResult, error)
}

// PostgresRepository implements Repository using transactional raw SQL over pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ProcessSubscriptionEvent(ctx context.Context, params ProcessEventParams) (ProcessEventResult, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return ProcessEventResult{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var resolvedUserID *string
	userFound := false

	if params.UserID != nil {
		var exists bool
		const userExistsQuery = `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1::uuid)`
		if err := tx.QueryRow(ctx, userExistsQuery, *params.UserID).Scan(&exists); err != nil {
			return ProcessEventResult{}, fmt.Errorf("check user exists: %w", err)
		}
		if exists {
			resolvedUserID = params.UserID
			userFound = true
		}
	}

	const insertEventQuery = `
		INSERT INTO subscription_events (user_id, event_id, event_type, product_id, store, expires_at, raw_payload)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::jsonb)
	`
	_, err = tx.Exec(ctx, insertEventQuery,
		resolvedUserID,
		params.EventID,
		params.EventType,
		params.ProductID,
		params.Store,
		params.ExpiresAt,
		params.RawPayload,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return ProcessEventResult{Duplicate: true, UserFound: userFound}, nil
		}
		return ProcessEventResult{}, fmt.Errorf("insert subscription event: %w", err)
	}

	if resolvedUserID != nil {
		switch params.Action {
		case ActionActivatePro:
			const activateQuery = `
				UPDATE users
				SET is_pro = TRUE, pro_expires_at = $2, updated_at = NOW()
				WHERE id = $1::uuid
			`
			if _, err := tx.Exec(ctx, activateQuery, *resolvedUserID, params.ExpiresAt); err != nil {
				return ProcessEventResult{}, fmt.Errorf("activate user pro status: %w", err)
			}
		case ActionDeactivatePro:
			const deactivateQuery = `
				UPDATE users
				SET is_pro = FALSE, updated_at = NOW()
				WHERE id = $1::uuid
			`
			if _, err := tx.Exec(ctx, deactivateQuery, *resolvedUserID); err != nil {
				return ProcessEventResult{}, fmt.Errorf("deactivate user pro status: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return ProcessEventResult{}, fmt.Errorf("commit subscription event transaction: %w", err)
	}

	return ProcessEventResult{Duplicate: false, UserFound: userFound}, nil
}
