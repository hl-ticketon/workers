package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/ticketon-hl/workers/booking/internal/config"
)

type BookingRepository interface {
	DeleteExpiredBookings(ctx context.Context, expiryTime time.Duration) error
}

type BookingCleanupWorker struct {
	cfg         *config.Config
	log         *slog.Logger
	bookingRepo BookingRepository
	ticker      *time.Ticker
	stopChan    chan bool
}

func NewBookingCleanupWorker(
	cfg *config.Config,
	log *slog.Logger,
	bookingRepo BookingRepository,
) *BookingCleanupWorker {
	return &BookingCleanupWorker{
		cfg:         cfg,
		log:         log,
		bookingRepo: bookingRepo,
		stopChan:    make(chan bool),
	}
}

func (w *BookingCleanupWorker) Name() string {
	return "BookingCleanupWorker"
}

func (w *BookingCleanupWorker) Start(ctx context.Context) error {
	w.ticker = time.NewTicker(w.cfg.Worker.CleanupInterval)

	for {
		select {
		case <-w.ticker.C:
			w.cleanup(ctx)
		case <-w.stopChan:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (w *BookingCleanupWorker) Stop() error {
	w.ticker.Stop()
	close(w.stopChan)
	return nil
}

func (w *BookingCleanupWorker) cleanup(ctx context.Context) {
	if err := w.bookingRepo.DeleteExpiredBookings(ctx, w.cfg.BookingExpiry); err != nil {
		w.log.Error("Failed to cleanup expired bookings", "error", err)
	} else {
		w.log.Info("Cleaned up expired bookings")
	}
}
