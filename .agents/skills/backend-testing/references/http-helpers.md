# `testkit`: Database, App, Requests

Package `internal/platform/testkit` (planned). The code was compiled and used by all example tests on 2026-12-30.

| Helper | Gives |
|---|---|
| `testkit.NewDB(t)` | one fresh, migrated database: `kit.App` (role `hris_app`) and `kit.Owner` (fixtures, assertions) |
| `testkit.NewApp(t)` | the real router with that database and the test Redis; outside systems are fakes |
| `app.HR(company, keys...)`, `app.Employee(company, employee)` | a Bearer token of each audience |
| `testkit.HRActor(company, keys...)` | an actor for a service test |
| `app.Do(t, testkit.Request{…})` | a request through all middleware |
| `testkit.JSON[T](t, res)` | the body as `T`; an unknown field fails (H04) |
| `testkit.RequireError(t, res, status, code)` | checks status, code, and request id |
| `kit.NewCompany(t)`, `kit.AuditActions(t, id)`, `kit.Count(t, sql, args...)` | fixtures and assertions |
| `testkit.CountStatements(ctx, fn)` | the number of statements (T09) |
| `kit.WaitForLockWaiters(t, n)` | a certain overlap in a race (T07) |

## `db.go`

```go
// Package testkit gives a test a real database and the real app. Only _test.go files import it. It is the one
// platform package that imports internal/app, so a test that uses it lives in the package <feature>_test.
package testkit

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver of goose
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/migrations"
)

// Every database of a test starts with this name. The kit never creates or drops another one (ADR 0002).
const prefix = "hris_core_test_"

// DB is one fresh, migrated database.
type DB struct {
	Owner *pgxpool.Pool // fixtures and assertions; a superuser or owner sees every Company
	App   *pgxpool.Pool // the code under test; the role hris_app, with the policies active
}

// NewDB makes a database for one test and drops it at the end. A missing server fails the test (T05).
func NewDB(t *testing.T) *DB {
	t.Helper()
	ctx := t.Context()
	ownerURL, appURL := env(t, "TEST_DATABASE_URL"), env(t, "TEST_APP_DATABASE_URL")
	template := ensureTemplate(t, ownerURL)

	name := prefix + strings.ReplaceAll(uuid.New().String(), "-", "")
	exec(t, ownerURL, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()+` TEMPLATE `+pgx.Identifier{template}.Sanitize())
	t.Cleanup(func() {
		exec(t, ownerURL, `DROP DATABASE `+pgx.Identifier{name}.Sanitize()+` WITH (FORCE)`)
	})

	owner, err := pgxpool.New(ctx, withDatabase(t, ownerURL, name))
	require.NoError(t, err)
	t.Cleanup(owner.Close)
	app, err := db.Open(ctx, withDatabase(t, appURL, name), 10, func(c *pgxpool.Config) {
		c.ConnConfig.Tracer = statementCounter{}
	})
	require.NoError(t, err)
	t.Cleanup(app.Close)
	return &DB{Owner: owner, App: app}
}

// ensureTemplate migrates one template per state of the migrations. All test packages share it.
func ensureTemplate(t *testing.T, ownerURL string) string {
	t.Helper()
	ctx := t.Context()
	name := prefix + "template_" + migrationsHash(t)
	conn, err := pgx.Connect(ctx, ownerURL)
	require.NoError(t, err, "PostgreSQL must run")
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }() // the lock ends with the connection

	// Test packages run in parallel processes, so a lock in PostgreSQL lets one of them migrate.
	_, err = conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext($1))`, name)
	require.NoError(t, err)
	var exists bool
	require.NoError(t, conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists))
	if exists {
		return name
	}
	// The name becomes final after the last migration, so a broken run never leaves a half template.
	draft := name + "_draft"
	exec(t, ownerURL, `DROP DATABASE IF EXISTS `+pgx.Identifier{draft}.Sanitize()+` WITH (FORCE)`)
	exec(t, ownerURL, `CREATE DATABASE `+pgx.Identifier{draft}.Sanitize())
	migrate(t, withDatabase(t, ownerURL, draft))
	exec(t, ownerURL, `ALTER DATABASE `+pgx.Identifier{draft}.Sanitize()+` RENAME TO `+pgx.Identifier{name}.Sanitize())
	return name
}

func migrate(t *testing.T, databaseURL string) {
	t.Helper()
	conn, err := sql.Open("pgx", databaseURL)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files)
	require.NoError(t, err)
	_, err = provider.Up(t.Context())
	require.NoError(t, err)
}

func migrationsHash(t *testing.T) string {
	t.Helper()
	sum := sha256.New()
	files, err := fs.Glob(migrations.Files, "*.sql") // sorted
	require.NoError(t, err)
	for _, file := range files {
		content, err := migrations.Files.ReadFile(file)
		require.NoError(t, err)
		sum.Write([]byte(file))
		sum.Write(content)
	}
	return hex.EncodeToString(sum.Sum(nil))[:12]
}

func exec(t *testing.T, databaseURL, statement string) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context()) // a cleanup runs after the test context ended
	conn, err := pgx.Connect(ctx, databaseURL)
	require.NoError(t, err)
	defer func() { _ = conn.Close(ctx) }() // a short admin connection
	_, err = conn.Exec(ctx, statement)
	require.NoError(t, err)
}

func env(t *testing.T, name string) string {
	t.Helper()
	value := os.Getenv(name)
	require.NotEmpty(t, value, "%s is not set (AGENTS.md → Local setup)", name)
	return value
}

func withDatabase(t *testing.T, raw, name string) string {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	u.Path = "/" + name
	return u.String()
}
```

- The first test after a change of the migrations builds a template. Every test then clones it, which is much faster than the
  migrations.
- Test packages run as parallel processes. The advisory lock lets one of them build the template, and the rename makes it visible only
  when it is complete.
- A missing PostgreSQL or variable fails the test. It never skips (T05).
- Old templates: `../../backend-database/references/troubleshooting.md`.

## `statements.go`

```go
package testkit

import (
	"context"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
)

type counterKey struct{}

// CountStatements returns the number of statements that fn sends through the App pool with its context (T09).
func CountStatements(ctx context.Context, fn func(ctx context.Context)) int64 {
	var count atomic.Int64
	fn(context.WithValue(ctx, counterKey{}, &count))
	return count.Load()
}

// statementCounter counts per context, so parallel tests do not see each other.
type statementCounter struct{}

func (statementCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if count, ok := ctx.Value(counterKey{}).(*atomic.Int64); ok {
		count.Add(1)
	}
	return ctx
}

func (statementCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}
```

The tracer sees each statement of the pool, with `BEGIN`, `set_config`, and `COMMIT`. The counter lives in the context, so
parallel tests do
not mix. A call that drops the `ctx` is not counted: that is a bug of its own (C07).

## `fixtures.go`

```go
package testkit

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

// NewCompany inserts a Company as the owner.
func (d *DB) NewCompany(t *testing.T) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := d.Owner.Exec(t.Context(), `INSERT INTO companies (id, name) VALUES ($1, $2)`, id, "Perusahaan "+id.String())
	require.NoError(t, err)
	return id
}

// AuditActions returns the actions that the audit log holds for a record, oldest first.
func (d *DB) AuditActions(t *testing.T, entityID uuid.UUID) []string {
	t.Helper()
	var actions []string
	err := d.Owner.QueryRow(t.Context(), `
		SELECT coalesce(array_agg(action ORDER BY created_at, id), '{}') FROM audit_logs WHERE entity_id = $1`,
		entityID).Scan(&actions)
	require.NoError(t, err)
	return actions
}

// Count returns the result of a count query that a test reads as the owner.
func (d *DB) Count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, d.Owner.QueryRow(t.Context(), sql, args...).Scan(&n))
	return n
}

// WaitForLockWaiters returns when n sessions of this database wait for a lock. A race test holds a row lock,
// starts its calls, waits here, and then releases the lock. So the calls overlap for certain (T07).
func (d *DB) WaitForLockWaiters(t *testing.T, n int) {
	t.Helper()
	require.Eventually(t, func() bool {
		var waiting int
		err := d.Owner.QueryRow(t.Context(), `
			SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting)
		return err == nil && waiting >= n
	}, 10*time.Second, 20*time.Millisecond)
}
```

A fixture that one module needs stays in the test file of that module. It uses the service, or SQL as the owner for a state that no
operation can make.

## `app.go`

```go
package testkit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"uuid"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

// App is the real router on a fresh database.
type App struct {
	*DB

	Notices *Notices

	handler  http.Handler
	mu       sync.Mutex
	sessions map[string]actor.Actor
}

// NewApp wires the app as cmd/api does. Only the systems outside are fakes (T04).
func NewApp(t *testing.T) *App {
	t.Helper()
	options, err := redis.ParseURL(env(t, "REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })

	a := &App{DB: NewDB(t), Notices: &Notices{}, sessions: map[string]actor.Actor{}}
	wired, err := app.New(app.Deps{Pool: a.App, Redis: cache, Authenticate: a.authenticate, Notifier: a.Notices})
	require.NoError(t, err)
	a.handler = wired.Handler
	return a
}

// authenticate stands in for the sign-in module. With that module, HR and Employee insert a real session row,
// NewApp passes the real Authenticator, and this method goes away.
func (a *App) authenticate(_ context.Context, c actor.Credentials) (actor.Actor, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	session, ok := a.sessions[c.Token]
	if !ok || session.Audience != c.Audience {
		return actor.Actor{}, apierror.Unauthenticated()
	}
	if c.CompanyID != nil && *c.CompanyID != session.CompanyID {
		return actor.Actor{}, apierror.NotFound("Perusahaan tidak ditemukan.")
	}
	return session, nil
}

// HR returns the token of an Account with exactly these keys in one Company.
func (a *App) HR(companyID uuid.UUID, keys ...permission.Key) string {
	return a.add(HRActor(companyID, keys...))
}

// Employee returns the token of an employee session.
func (a *App) Employee(companyID, employeeID uuid.UUID) string {
	return a.add(actor.Actor{
		AccountID: uuid.NewV7(), SessionID: uuid.NewV7(), CompanyID: companyID, EmployeeID: &employeeID,
		Audience: actor.AudienceEmployee,
	})
}

func (a *App) add(session actor.Actor) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	token := uuid.New().String()
	a.sessions[token] = session
	return token
}

// HRActor returns the actor of a service test.
func HRActor(companyID uuid.UUID, keys ...permission.Key) actor.Actor {
	return actor.Actor{
		AccountID: uuid.NewV7(), SessionID: uuid.NewV7(), CompanyID: companyID, Audience: actor.AudienceHR,
	}.WithKeys(keys...)
}

// Request describes one call. An empty Token sends no Authorization header.
type Request struct {
	Method, Path   string
	Token          string
	CompanyID      uuid.UUID
	IdempotencyKey uuid.UUID
	Body           any
}

// Response holds the status and the raw body.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Do sends the request through every middleware.
func (a *App) Do(t *testing.T, in Request) Response {
	t.Helper()
	var body io.Reader
	if in.Body != nil {
		raw, err := json.Marshal(in.Body)
		require.NoError(t, err)
		body = bytes.NewReader(raw)
	}
	r := httptest.NewRequestWithContext(t.Context(), in.Method, in.Path, body)
	if in.Body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if in.Token != "" {
		r.Header.Set("Authorization", "Bearer "+in.Token)
	}
	if in.CompanyID != uuid.Nil() {
		r.Header.Set("X-Company-Id", in.CompanyID.String())
	}
	if in.IdempotencyKey != uuid.Nil() {
		r.Header.Set("Idempotency-Key", in.IdempotencyKey.String())
	}
	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)
	return Response{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
}

// JSON decodes the body into T. An unknown field fails, so a leaked field is found (H04).
func JSON[T any](t *testing.T, res Response) T {
	t.Helper()
	var out T
	decoder := json.NewDecoder(bytes.NewReader(res.Body))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&out), "body: %s", res.Body)
	return out
}

// RequireError checks the status and the code of an error answer, and that it carries a request id.
func RequireError(t *testing.T, res Response, status int, code apierror.Code) apierror.ErrorBody {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	body := JSON[apierror.ErrorBody](t, res)
	require.Equal(t, code, body.Code)
	require.NotEmpty(t, body.RequestID)
	return body
}

// Notices is the fake of employee.Notifier.
type Notices struct {
	mu   sync.Mutex
	sent []uuid.UUID
	Fail error
}

func (n *Notices) EmployeeSuspended(_ context.Context, _, employeeID uuid.UUID) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.Fail != nil {
		return n.Fail
	}
	n.sent = append(n.sent, employeeID)
	return nil
}

// Sent returns the employees that got a notice.
func (n *Notices) Sent() []uuid.UUID {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]uuid.UUID(nil), n.sent...)
}
```

`authenticate` is a stand-in until the sign-in module exists. Then `HR` and `Employee` insert a real session, and the real
`Authenticator`
runs. A stand-in proves the route groups, not the session query.

## Pattern for one operation

```go
app := testkit.NewApp(t)
company := app.NewCompany(t)
request := testkit.Request{
	Method: http.MethodPost, Path: "/hr/divisions", CompanyID: company,
	Token: app.HR(company, permission.DivisionWrite), Body: map[string]any{"code": "FIN", "name": "Keuangan"},
}

res := app.Do(t, request)

require.Equal(t, http.StatusCreated, res.Status, "body: %s", res.Body)
```

Send the body as a `map`, not as the DTO. Then the test sees a renamed field, and it can send a field that must be refused.
