package repository

import (
	"context"
	"time"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/workers/booking/internal/config"
)

type SeatState string

const (
	SeatStateAvailable SeatState = "AVAILABLE"
	SeatStateReserved  SeatState = "RESERVED"
	SeatStateSold      SeatState = "SOLD"
	SeatStateBlocked   SeatState = "BLOCKED"
)

type repository struct {
	db  *connections.Postgres
	cfg *config.Config
}

func NewBookingRepository(db *connections.Postgres, cfg *config.Config) *repository {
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
		UPDATE event_session_seats
		SET
			state = $1
		UNSET
			owner_id
		WHERE
			state = $2
	`

	if _, err := tx.Exec(ctx, sql, SeatStateAvailable, SeatStateReserved); err != nil {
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
