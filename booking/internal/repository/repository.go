package repository

import (
	"context"
	"time"

	"github.com/ticketon-hl/shared/models"
	"github.com/ticketon-hl/shared/postgres"
	"github.com/ticketon-hl/workers/booking/internal/config"
)

type repository struct {
	db  *postgres.Postgres
	cfg *config.Config
}

func NewBookingRepository(db *postgres.Postgres, cfg *config.Config) *repository {
	return &repository{
		db:  db,
		cfg: cfg,
	}
}

func (r *repository) DeleteExpiredBookings(ctx context.Context, expiryTime time.Duration) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	sql := `
		UPDATE event_seats
		SET
			state = $1
		UNSET
			owner_id
		WHERE
			state = $2
	`

	if _, err := tx.Exec(ctx, sql, models.SeatStateAvailable, models.SeatStateReserved); err != nil {
		return err
	}

	sql = `
		DELETE FROM reservation_seats
		WHERE reservation_id IN (
			SELECT id FROM reservations
			WHERE created_at < NOW() - INTERVAL '$1'
		)
	`

	if _, err := tx.Exec(ctx, sql, expiryTime); err != nil {
		return err
	}

	sql = `
		DELETE FROM reservations
		WHERE
			created_at < NOW() - INTERVAL '$1'
	`

	if _, err := tx.Exec(ctx, sql, expiryTime); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
