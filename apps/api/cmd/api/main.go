// Command api serves HTTP.
package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"

	"hris/api/internal/app"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/httpserver"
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
	slog.SetDefault(app.NewLogger(config))
	pool, err := db.Open(ctx, config.DatabaseURL, config.MaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()
	options, err := redis.ParseURL(config.RedisURL)
	if err != nil {
		return errors.New("REDIS_URL is not valid") // the cause can quote the password
	}
	cache := redis.NewClient(options)
	defer func() { _ = cache.Close() }() // the process ends
	a, err := app.New(app.Deps{
		Pool: pool, Redis: cache, WebServerSecret: config.WebServerSecret,
		Sealed: config.Sealed, RecoveryCodeKey: config.RecoveryCodeKey, RateLimitKey: config.RateLimitKey,
		FileStorage: config.FileStorage, Geocoder: config.Geocoder,
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "serving", "address", config.Addr)
	if err := httpserver.Run(ctx, config.Addr, a.Handler, a.Probe, config.Drain); err != nil {
		return err
	}
	slog.InfoContext(context.WithoutCancel(ctx), "stopped")
	return nil
}
