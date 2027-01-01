// Command worker runs the background jobs and the schedules.
package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"hris/api/internal/app"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/jobs"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err) //nolint:gocritic // the process ends, so the deferred stop is not needed
	}
}

func run(ctx context.Context) error {
	config, err := app.LoadConfig()
	if err != nil {
		return err
	}
	logger := app.NewLogger(config)
	slog.SetDefault(logger)
	pool, err := db.Open(ctx, config.DatabaseURL, jobs.PoolSize(config.MaxConns))
	if err != nil {
		return err
	}
	defer pool.Close()
	a, err := app.New(app.Deps{Pool: pool, FileStorage: config.FileStorage})
	if err != nil {
		return err
	}
	registrations, schedules := a.Jobs()
	logger.InfoContext(ctx, "worker started")
	// The signal ends ctx: River takes no new job and gives the running ones their time.
	if err := jobs.Work(ctx, pool, registrations, schedules, logger); err != nil {
		return err
	}
	logger.InfoContext(context.WithoutCancel(ctx), "worker stopped")
	return nil
}
