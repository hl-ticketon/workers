package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/worker-utils/workers"

	"github.com/hl-ticketon/workers/booking/internal/config"
	"github.com/hl-ticketon/workers/booking/internal/repository"
	"github.com/hl-ticketon/workers/booking/internal/service"
)

func main() {
	cfg := config.Inst()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	ctx := context.Background()
	db, err := connections.NewPostgresClient(ctx, cfg.DB.URL, log)
	if err != nil {
		log.Error("error occurred while preparing postgres database connection", slog.String("error", err.Error()))
		os.Exit(1)
	}

	bookingWorker := service.NewBookingCleanupWorker(cfg, log, repository.NewBookingRepository(db, cfg))
	workerManager := workers.NewWorkerManager(log)
	workerManager.RegisterWorker(bookingWorker)
	workerManager.StartAll(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	log.Info("Shutting down workers...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	done := make(chan bool, 1)
	go func() {
		workerManager.StopAll()
		done <- true
	}()

	select {
	case <-ctx.Done():
		log.Error("Server shutdown timed out")
		os.Exit(1)
	case <-done:
		log.Info("Server gracefully stopped")
		os.Exit(0)
	}
}
