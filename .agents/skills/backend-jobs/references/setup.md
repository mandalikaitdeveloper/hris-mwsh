# Setup: Tables, `platform/jobs`, Worker

## Tables of River (J02)

`goose` owns the schema (ADR 0003), so River's own migrator does not run. Its command prints the SQL:

```bash
go run github.com/riverqueue/river/cmd/river@v0.51.3 migrate-get --all --exclude-version 1 --up
go run github.com/riverqueue/river/cmd/river@v0.51.3 migrate-get --all --exclude-version 1 --down
```

Put both outputs into one migration. Version 1 only holds River's own migration table, so it is left out. The bodies hold
functions, so each
part needs `StatementBegin`. The grants come at the end of the first part:

```sql
-- +goose Up
-- River v0.51.3: output of "river migrate-get --all --exclude-version 1 --up"
-- +goose StatementBegin
-- … the output …
GRANT SELECT, INSERT, UPDATE, DELETE ON river_job, river_leader, river_queue, river_notification TO hris_app;
GRANT USAGE ON SEQUENCE river_job_id_seq, river_notification_id_seq TO hris_app;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- … the output of --down …
-- +goose StatementEnd
```

The API needs `INSERT` and `SELECT`, the worker all four. Both use the role `hris_app`. When a new River version has a new schema
version,
its changelog says so: print only that version with `--version <n>` into a new migration.

These tables have no `company_id`, so no policy protects them. That is one more reason for arguments without personal data (J04).

## `internal/platform/jobs/jobs.go`

```go
// Package jobs configures River (ADR 0003). Modules own their job arguments and workers.
package jobs

import (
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
	jobTimeout  = 2 * time.Minute
	// softStop is shorter than the time that the supervisor waits before it kills the process.
	softStop = 30 * time.Second
)

// Client inserts jobs. In the worker it also runs them.
type Client = river.Client[pgx.Tx]

// NewInserter makes the client of the API process. It has no queue, so it never runs a job (J01).
func NewInserter(pool *pgxpool.Pool) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{MaxAttempts: maxAttempts})
	if err != nil {
		return nil, fmt.Errorf("make job inserter: %w", err)
	}
	return client, nil
}

// NewWorker makes the client of the worker process.
func NewWorker(pool *pgxpool.Pool, workers *river.Workers, schedules []*river.PeriodicJob, logger *slog.Logger) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
		// Keep the sum below the pool size of the worker (J08).
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 8},
			"heavy":            {MaxWorkers: 2}, // imports and large exports
		},
		PeriodicJobs:    schedules,
		MaxAttempts:     maxAttempts,
		JobTimeout:      jobTimeout, // J12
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
```

- The client of the API has no `Queues` and no `Workers`. It can insert, and it cannot work (J01).
- `MaxAttempts` 10 with River's pauses covers some hours. Set another value per job with `InsertOpts` on its argument type.
- River reindexes its own indexes at night. That needs the table owner, so it is off. Look at the size of `river_job_*` indexes
  once in a
  while (`docs/conventions/operations.md`).
- `RescueStuckJobsAfter` is 1 hour by default. After that, River runs a job again whose worker died. A long job keeps its
  `Timeout` below it.

## `cmd/worker/main.go`

```go
// Command worker runs the background jobs and the schedules.
package main

import (
	"context"
	"fmt"
	"log"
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
	pool, err := db.Open(ctx, config.DatabaseURL, config.MaxConns+4) // River holds a few connections itself
	if err != nil {
		return err
	}
	defer pool.Close()
	a, err := app.New(app.Deps{Pool: pool})
	if err != nil {
		return err
	}
	client, err := jobs.NewWorker(pool, a.Workers(app.CompanyIDs(pool)), app.Schedules(), logger)
	if err != nil {
		return err
	}
	// The signal ends ctx: River takes no new job and gives the running ones SoftStopTimeout.
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	<-client.Stopped()
	return nil
}
```

A stop signal ends `ctx`. River then takes no new job and gives the running ones 30 seconds (`SoftStopTimeout`), then cancels
their `ctx`.
The supervisor waits longer than that.

## Local run

`bun run --cwd apps/api worker` uses `DATABASE_URL`. Tests never need a running worker, except the few that prove the behavior of River
(`module-jobs.md`). Look at jobs with SQL: `SELECT id, kind, state, attempt, errors FROM river_job ORDER BY id DESC LIMIT 20`.
