# Bootstrap: The First `apps/api` Job

**Done on 2026-12-31.** The real files in `apps/api` win over the code of this page. Read it for the reasons and for a part that is not
built yet: `pagination`, `idempotency`, `localtime` (with its `date` override in `sqlc.yaml`), `cmd/seed`. All code of this page and of the files that it
names was compiled, linted, and tested on 2026-12-31 with Go 1.27.5 and PostgreSQL 18.4, in a scratch module `hris/api`. Copy it, then
check the versions again (`AGENTS.md` → Stack). `division`, `employee`, and `balance` are examples: do not ship them, unless the owner
chose that module.

## Order

| # | Part | Source | Verify |
|---|---|---|---|
| 1 | `go.mod`, tools, `.golangci.yml`, `sqlc.yaml`, `package.json` | this page | `go build ./...` |
| 2 | Role `hris_app`, databases, first migrations | this page, `backend-database` | `goose` up, down, up |
| 3 | `platform/{permission,apierror,actor,httpserver,ratelimit}` | `platform-request.md`, `rbac` | package tests |
| 4 | `platform/{db,audit}`; `testkit` with them, because their tests need it | `platform-data.md`, `backend-database` → `references/time-and-history.md` | package tests |
| 5 | `platform/jobs`, `cmd/worker` | `backend-jobs` → `references/setup.md` | start and stop the worker |
| 6 | `internal/app`, `cmd/{api,openapi,migrate}` | `app-and-state.md`, this page | `/health/ready` is 204; unknown path is 404 with `ErrorBody` |
| 7 | `platform/testkit`, `internal/archtest`, contract and schema tests | `backend-testing` → `references/http-helpers.md`, `rules/architecture.md` | `go test -race ./...` |
| 8 | Sign-in and sessions | `backend-auth` | 401 tests in both directions |

`cmd/seed` comes with the first screen that needs data. It refuses a database that is not local, and it makes invented people only.

## `go.mod`

```bash
cd apps/api
go mod init hris/api
go get github.com/danielgtaylor/huma/v2 github.com/jackc/pgx/v5 github.com/redis/go-redis/v9 \
  github.com/riverqueue/river github.com/riverqueue/river/riverdriver/riverpgxv5 golang.org/x/crypto \
  github.com/pressly/goose/v3 github.com/stretchr/testify
go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc github.com/pressly/goose/v3/cmd/goose
go mod tidy
```

`sqlc` and `goose` are tools of the module (ADR 0001): `go tool sqlc`, `go tool goose`. Their dependencies appear as `// indirect` in
`go.mod` and never enter our programs. `golangci-lint` and `govulncheck` are installed on the machine, because their authors advise
against building the linter from a foreign `go.mod`.

Versions that worked together: `huma` 2.41.0, `pgx` 5.14.1, `river` 0.51.3, `go-redis` 9.24.1, `goose` 3.30.2, `sqlc` 1.32.0,
`testify` 1.12.1.

## Layout

ADR 0006 owns it. Additions to the platform list: `httpserver` (global middleware, start, stop, probes), `localtime` (D18), and,
with their first use,
`live`, `csvfile`, and `filestore` (`live-updates`, `import-pipeline`, `file-upload`).

## `.golangci.yml`

```yaml
version: "2"
run:
  timeout: 5m
linters:
  default: standard # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - bodyclose
    - depguard
    - durationcheck
    - errorlint
    - exhaustive
    - forbidigo
    - funlen
    - gochecknoinits
    - gocritic
    - gosec
    - makezero
    - nilerr
    - noctx
    - nolintlint
    - revive
    - rowserrcheck
    - sloglint
    - sqlclosecheck
    - testifylint
    - unconvert
    - unparam
    - usetesting
    - wastedassign
  settings:
    depguard:
      rules:
        all:
          deny:
            - pkg: unsafe # G02
              desc: nothing in this API needs it
            - pkg: log$ # G03
              desc: use log/slog; only cmd/ uses log
            - pkg: github.com/google/uuid # G15
              desc: use the standard package uuid
            - pkg: math/rand$
              desc: use math/rand/v2, or crypto/rand for a secret
    errcheck:
      check-type-assertions: true # G06
    exhaustive:
      default-signifies-exhaustive: true
    forbidigo:
      analyze-types: true
      forbid:
        - pattern: ^panic$ # G01
          msg: return an error
        - pattern: ^fmt\.Print.*$ # G03
          msg: use slog
        - pattern: ^(print|println)$
          msg: use slog
        - pattern: ^os\.Exit$
          msg: only main ends the process
    funlen: # G11
      lines: 60
      statements: 40
    nolintlint: # G05
      require-explanation: true
      require-specific: true
    revive:
      rules:
        - name: blank-imports
        - name: context-as-argument # C-rules
        - name: dot-imports # G10
        - name: error-return
        - name: errorf
        - name: flag-parameter # G09
        - name: indent-error-flow
        - name: argument-limit # G11
          arguments: [7]
        - name: redefines-builtin-id
        - name: unused-parameter
    sloglint:
      context: scope
      static-msg: true # S26: no user value in the message
  exclusions:
    generated: strict
    rules:
      - path: _test\.go$
        linters: [forbidigo, funlen, gosec, noctx, unparam]
      - path: internal/platform/testkit/
        linters: [forbidigo, gosec]
      - path: ^cmd/
        linters: [depguard]
        text: use log/slog
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
formatters:
  enable: [gofmt, gci] # gofumpt sorts "hris/api" as a standard package, so it would fight gci
  settings:
    gci:
      sections: [standard, default, prefix(hris/api)]
```

## `sqlc.yaml`

One block per module. `emit_interface` stays off: a `Querier` interface would have one implementation (A07).

```yaml
version: "2"
overrides:
  go:
    overrides:
      - db_type: uuid
        go_type: { import: uuid, type: UUID }
      - db_type: uuid
        nullable: true
        go_type: { import: uuid, type: UUID, pointer: true }
      - db_type: timestamptz
        go_type: { import: time, type: Time }
      - db_type: timestamptz
        nullable: true
        go_type: { import: time, type: Time, pointer: true }
      - db_type: date
        go_type: { import: hris/api/internal/platform/localtime, type: Date }
      - db_type: date
        nullable: true
        go_type: { import: hris/api/internal/platform/localtime, type: Date, pointer: true }
sql:
  # One block per module, alphabetical.
  - schema: migrations
    queries: internal/modules/balance/queries.sql
    engine: postgresql
    gen:
      go:
        package: store
        out: internal/modules/balance/internal/store
        sql_package: pgx/v5
        emit_pointers_for_null_types: true
        omit_unused_structs: true
  - schema: migrations
    queries: internal/modules/division/queries.sql
    engine: postgresql
    gen:
      go:
        package: store
        out: internal/modules/division/internal/store
        sql_package: pgx/v5
        emit_pointers_for_null_types: true
        omit_unused_structs: true
  - schema: migrations
    queries: internal/modules/employee/queries.sql
    engine: postgresql
    gen:
      go:
        package: store
        out: internal/modules/employee/internal/store
        sql_package: pgx/v5
        emit_pointers_for_null_types: true
        omit_unused_structs: true
```

## `package.json`

Turbo calls these scripts. Go has its own build cache, so Turbo does not cache them.

```json
{
  "name": "@hris/api",
  "private": true,
  "scripts": {
    "dev": "go run ./cmd/api",
    "worker": "go run ./cmd/worker",
    "migrate": "go run ./cmd/migrate",
    "generate": "go tool sqlc generate",
    "check": "go vet ./... && golangci-lint run ./...",
    "test": "go test -race ./...",
    "build": "CGO_ENABLED=0 go build -trimpath -o bin/ ./cmd/...",
    "openapi": "go run ./cmd/openapi"
  }
}
```

- `packages/api-client` lists `@hris/api` as a workspace dependency. Then `--filter=...@hris/api` reaches the packages and both
  web apps.
- `bin/` is ignored by Git. `openapi.json` and `internal/store/` are committed.
- `go run` does not reload. Restart it after a change, or let the owner choose a watcher.

## Database roles

```sql
-- once per PostgreSQL server, as the owner role
CREATE ROLE hris_app LOGIN PASSWORD '…';   -- owns nothing, no BYPASSRLS
CREATE DATABASE hris_core_dev;
```

| Variable | Role | Used by |
|---|---|---|
| `DATABASE_URL` | `hris_app` | API and worker |
| `MIGRATE_DATABASE_URL` | owner | `cmd/migrate`, `go tool goose` |
| `TEST_DATABASE_URL` | owner with `CREATEDB` | `testkit`: creates `hris_core_test_*` |
| `TEST_APP_DATABASE_URL` | `hris_app` | `testkit`: the code under test |
| `REDIS_URL`, `REDIS_TEST_URL` | – | index 6 and index 7 |
| `API_ADDR`, `DB_MAX_CONNS`, `LOG_FORMAT`, `API_DRAIN` | – | optional: `127.0.0.1:3200`, `10`, `json` for a server, `5s` behind a proxy |

Put the names into `.env.example` in the same commit. The setup commands go into `AGENTS.md` → Local setup.

## First migrations

`migrations/embed.go`:

```go
// Package migrations embeds the goose migrations, so a deploy needs only the migrate binary.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
```

`migrations/20270101000000_create_platform.sql`. The Company module replaces the minimal `companies` table:

```sql
-- +goose Up
-- The role hris_app exists before the first migration (AGENTS.md → Local setup). It owns nothing.

-- Delete strategy: never. The Company module replaces this minimum.
CREATE TABLE companies (
    id         UUID PRIMARY KEY,
    name       TEXT NOT NULL CONSTRAINT companies_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
GRANT SELECT ON companies TO hris_app;

-- Delete strategy: never by the application (S17). company_id is NULL for a Group change.
CREATE TABLE audit_logs (
    id         UUID PRIMARY KEY,
    company_id UUID CONSTRAINT audit_logs_company_fk REFERENCES companies (id),
    account_id UUID,
    session_id UUID,
    action     TEXT NOT NULL CONSTRAINT audit_logs_action_ck CHECK (action ~ '^[a-z_]+\.[a-z_]+$'),
    entity_id  UUID NOT NULL,
    changed    TEXT[] NOT NULL,
    details    JSONB NOT NULL,
    request_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_company_created_idx ON audit_logs (company_id, created_at, id);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_id, created_at);
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs FORCE ROW LEVEL SECURITY;
CREATE POLICY audit_logs_company ON audit_logs
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON audit_logs TO hris_app;

-- Delete strategy: hard. The schedule retention.idempotency_keys deletes rows older than 24 hours.
CREATE TABLE idempotency_keys (
    account_id   UUID NOT NULL,
    key          UUID NOT NULL,
    request_hash BYTEA NOT NULL,
    response     JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, key)
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
GRANT SELECT, INSERT, UPDATE (response), DELETE ON idempotency_keys TO hris_app;

-- +goose Down
DROP TABLE idempotency_keys;
DROP TABLE audit_logs;
DROP TABLE companies;
```

The tables of River come from its own command (`backend-jobs` → `references/setup.md`).

## Commands

`cmd/api/main.go`. `Deps.Authenticate` stays nil until the sign-in exists; every route group then answers 401:

```go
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
	a, err := app.New(app.Deps{Pool: pool, Redis: cache})
	if err != nil {
		return err
	}
	return httpserver.Run(ctx, config.Addr, a.Handler, a.Probe, config.Drain)
}
```

`cmd/migrate/main.go`:

```go
// Command migrate applies the embedded migrations as the owner role.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"hris/api/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Getenv("MIGRATE_DATABASE_URL")); err != nil {
		log.Fatal(err) //nolint:gocritic // the process ends, so the deferred stop is not needed
	}
}

func run(ctx context.Context, url string) (err error) {
	if url == "" {
		return errors.New("MIGRATE_DATABASE_URL is not set")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	locker, err := lock.NewPostgresSessionLocker() // two deploys at once: the second one waits
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	results, err := provider.Up(ctx)
	for _, result := range results {
		log.Println(result) //nolint:gosec // the names of our own files
	}
	return err
}
```

`cmd/openapi/main.go`:

```go
// Command openapi writes the contract. It needs no database: nothing connects before the first request.
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"

	"hris/api/internal/app"
)

func main() {
	if err := run("openapi.json"); err != nil {
		log.Fatal(err)
	}
}

func run(path string) error {
	a, err := app.New(app.Deps{})
	if err != nil {
		return err
	}
	raw, err := json.Marshal(a.API.OpenAPI())
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return err
	}
	out.WriteByte('\n')
	return os.WriteFile(path, out.Bytes(), 0o600)
}
```

## After the job

- Remove the paths that now exist from `scripts/planned-paths.json`.
- Change "planned" in the skills to the real file, and delete a template that the code replaced.
- Add an entry for each measured surprise with `lessons-learned`.
