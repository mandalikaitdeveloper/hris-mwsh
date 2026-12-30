// Package jobs configures River (ADR 0003). Modules own their job arguments and workers.
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

const (
	maxAttempts = 10
	jobTimeout  = 2 * time.Minute // J12
	// softStop is shorter than the time that the supervisor waits before it kills the process.
	softStop = 30 * time.Second

	// The jobs that run at the same time, per queue. The heavy queue holds imports and large exports.
	defaultWorkers = 8
	heavyWorkers   = 2
	// riverConns is for River itself: it listens, elects a leader, and fetches beside the running jobs.
	riverConns = 4
)

// Client inserts jobs. In the worker it also runs them.
type Client = river.Client[pgx.Tx]

// Registration adds the workers of one module.
type Registration func(*river.Workers)

// NewInserter makes the client of the API process. It has no queue, so it never runs a job (J01).
func NewInserter(pool *pgxpool.Pool) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{MaxAttempts: maxAttempts})
	if err != nil {
		return nil, fmt.Errorf("make job inserter: %w", err)
	}
	return client, nil
}

func queues() map[string]river.QueueConfig {
	return map[string]river.QueueConfig{
		river.QueueDefault: {MaxWorkers: defaultWorkers},
		"heavy":            {MaxWorkers: heavyWorkers},
	}
}

// PoolSize is the size of the pool of the worker. It is configured plus the connections of River, and never less
// than the job workers need: each running job can hold a connection (J08).
func PoolSize(configured int32) int32 {
	return max(configured, defaultWorkers+heavyWorkers) + riverConns
}

// Work runs the jobs and the schedules until ctx ends. Then it takes no new job and gives the running ones softStop.
//
// River refuses to start without a worker, so a program without any registration only waits for the end of ctx.
func Work(
	ctx context.Context, pool *pgxpool.Pool, registrations []Registration, schedules []*river.PeriodicJob, logger *slog.Logger,
) error {
	if len(registrations) == 0 {
		logger.InfoContext(ctx, "no module has a job yet, so the worker waits")
		<-ctx.Done()
		return nil
	}
	client, err := newWorker(pool, registrations, schedules, logger)
	if err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	<-client.Stopped()
	return nil
}

func newWorker(
	pool *pgxpool.Pool, registrations []Registration, schedules []*river.PeriodicJob, logger *slog.Logger,
) (*Client, error) {
	workers := river.NewWorkers()
	for _, register := range registrations {
		register(workers)
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
		// Keep the sum below the pool size of the worker (J08).
		Queues:          queues(),
		PeriodicJobs:    schedules,
		MaxAttempts:     maxAttempts,
		JobTimeout:      jobTimeout,
		SoftStopTimeout: softStop,
		Logger:          logger,
		// REINDEX needs the table owner, and the worker is not the owner (ADR 0009).
		ReindexerIndexNames: []string{},
	})
	if err != nil {
		return nil, fmt.Errorf("make job worker: %w", err)
	}
	return client, nil
}
