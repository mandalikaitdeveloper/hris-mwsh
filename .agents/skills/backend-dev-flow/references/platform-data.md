# Platform: Data Path

The packages `db`, `audit`, `pagination`, and `idempotency` (planned). The code was compiled and tested on 2026-12-31 with a role
that owns nothing, so the policies were active.

## `db/db.go`

```go
// Package db opens the pools and owns every transaction (D03, D16, S22).
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/platform/apierror"
)

const (
	statementTimeout = 10 * time.Second
	idleInTxTimeout  = 15 * time.Second
	listTimeout      = 5 * time.Second
	// acquireTimeout sheds load: a request that finds no free connection answers 503 instead of joining a queue (C09).
	acquireTimeout = 3 * time.Second
	attempts       = 3
)

// Open makes the pool of a runtime process and refuses a role that can pass the policies.
func Open(ctx context.Context, url string, maxConns int32, options ...func(*pgxpool.Config)) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("database url is not valid") // the cause can quote the password
	}
	config.MaxConns = maxConns
	config.ConnConfig.RuntimeParams["statement_timeout"] = milliseconds(statementTimeout)
	config.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = milliseconds(idleInTxTimeout)
	for _, option := range options {
		option(config)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := CheckRole(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// CheckRole fails when the role bypasses row level security or owns a table (ADR 0009).
func CheckRole(ctx context.Context, pool *pgxpool.Pool) error {
	var unsafe bool
	err := pool.QueryRow(ctx, `
		SELECT r.rolsuper OR r.rolbypassrls
		    OR EXISTS (SELECT 1 FROM pg_class c WHERE c.relowner = r.oid AND c.relkind IN ('r', 'p'))
		FROM pg_roles r WHERE r.rolname = current_user`).Scan(&unsafe)
	if err != nil {
		return fmt.Errorf("check database role: %w", err)
	}
	if unsafe {
		return errors.New("the database role bypasses row level security or owns a table; use hris_app")
	}
	return nil
}

// InCompany runs fn in one transaction that sees only the rows of the Company.
func InCompany(ctx context.Context, pool *pgxpool.Pool, companyID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return run(ctx, pool, pgx.TxOptions{}, companyID, 0, fn)
}

// InTx runs fn in one transaction without a Company. Company tables look empty in it.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return run(ctx, pool, pgx.TxOptions{}, uuid.Nil(), 0, fn)
}

// ListRead runs one list read on one snapshot with a short time limit (ADR 0004). A Group list passes the nil UUID.
func ListRead(ctx context.Context, pool *pgxpool.Pool, companyID uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	return run(ctx, pool, options, companyID, listTimeout, fn)
}

// run repeats the whole transaction after a deadlock or a serialization failure: PostgreSQL rolled it back completely.
// So fn holds no effect outside tx (D03) and sets its results again on each call.
func run(ctx context.Context, pool *pgxpool.Pool, options pgx.TxOptions, companyID uuid.UUID, limit time.Duration, fn func(ctx context.Context, tx pgx.Tx) error) error {
	for attempt := 1; ; attempt++ {
		err := once(ctx, pool, options, companyID, limit, fn)
		if attempt == attempts || !isRetryable(err) {
			return err
		}
		slog.WarnContext(ctx, "transaction repeated", "request_id", apierror.RequestID(ctx), "attempt", attempt)
		select {
		case <-time.After(rand.N(time.Duration(attempt) * 50 * time.Millisecond)): //nolint:gosec // jitter needs no secret randomness
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func isRetryable(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (pgErr.Code == "40P01" || pgErr.Code == "40001")
}

func acquire(ctx context.Context, pool *pgxpool.Pool) (*pgxpool.Conn, error) {
	waitCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := pool.Acquire(waitCtx)
	if err == nil {
		return conn, nil
	}
	if waitCtx.Err() != nil && ctx.Err() == nil {
		return nil, apierror.Overloaded()
	}
	return nil, fmt.Errorf("acquire connection: %w", err)
}

func once(ctx context.Context, pool *pgxpool.Pool, options pgx.TxOptions, companyID uuid.UUID, limit time.Duration, fn func(ctx context.Context, tx pgx.Tx) error) error {
	conn, err := acquire(ctx, pool)
	if err != nil {
		return err
	}
	defer conn.Release()
	return pgx.BeginTxFunc(ctx, conn, options, func(tx pgx.Tx) error {
		if companyID != uuid.Nil() {
			// The third argument true limits the value to this transaction, so a pooled connection never keeps it.
			if _, err := tx.Exec(ctx, `SELECT set_config('app.company_id', $1, true)`, companyID.String()); err != nil {
				return fmt.Errorf("set company: %w", err)
			}
		}
		if limit > 0 {
			if _, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', $1, true)`, milliseconds(limit)); err != nil {
				return fmt.Errorf("set statement timeout: %w", err)
			}
		}
		return fn(ctx, tx)
	})
}

// IsConstraint reports whether err is a violation of the named constraint or unique index.
func IsConstraint(err error, name string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.ConstraintName == name
}

func milliseconds(d time.Duration) string { return fmt.Sprint(d.Milliseconds()) }
```

- `set_config(…, true)` is `SET LOCAL` with an argument. The value ends with the transaction.
- `CheckRole` stops the API and the worker at the start when the role is a superuser, bypasses policies, or owns a table (ADR 0009). The real
  one in `internal/platform/db/` also refuses a role that is a member of such a role: `SET ROLE` would open the same door.
- `ListRead` and `InCompany` take the Company as an argument, because a worker has no actor.
- A list in the Group mode over a table without `company_id` passes `uuid.Nil()`. Company tables then look empty.

`db/db_test.go`:

```go
package db_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestRoleThatPassesThePoliciesIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)

	require.NoError(t, db.CheckRole(t.Context(), kit.App))
	require.ErrorContains(t, db.CheckRole(t.Context(), kit.Owner), "bypasses row level security")
}

func TestCompanyDoesNotStayOnThePooledConnection(t *testing.T) {
	kit := testkit.NewDB(t)
	read := func(ctx context.Context, tx pgx.Tx) (value string) {
		require.NoError(t, tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.company_id', true), '')`).Scan(&value))
		return value
	}
	company := uuid.NewV7()

	for range 20 {
		require.NoError(t, db.InCompany(t.Context(), kit.App, company, func(ctx context.Context, tx pgx.Tx) error {
			require.Equal(t, company.String(), read(ctx, tx))
			return nil
		}))
		require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
			require.Empty(t, read(ctx, tx))
			return nil
		}))
	}
}

func TestListReadIsReadOnlyAndASlowStatementIsATimeout(t *testing.T) {
	kit := testkit.NewDB(t)

	err := db.ListRead(t.Context(), kit.App, uuid.NewV7(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM idempotency_keys`)
		return err
	})
	require.ErrorContains(t, err, "read-only transaction")

	err = db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = '20ms'`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `SELECT pg_sleep(5)`)
		return err
	})
	require.ErrorContains(t, apierror.From(err), "timeout")

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	err = db.InTx(ctx, kit.App, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT pg_sleep(5)`)
		return err
	})
	require.ErrorContains(t, apierror.From(err), "timeout")
}
```

- `run` repeats the whole function after a deadlock (C08). So `fn` sets its results new on each call and calls nothing outside.
- A pool without a free connection answers 503 after 3 seconds (C09). `db/retry_test.go` proves both:

```go
package db_test

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestDeadlockRepeatsTheWholeTransactionOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	account, keys := uuid.NewV7(), []uuid.UUID{uuid.NewV7(), uuid.NewV7()}
	for _, key := range keys {
		_, err := kit.Owner.Exec(t.Context(), `INSERT INTO idempotency_keys (account_id, key, request_hash) VALUES ($1, $2, '')`, account, key)
		require.NoError(t, err)
	}
	var calls, held sync.WaitGroup
	held.Add(2)
	errs, runs := make([]error, 2), make([]int, 2)
	for i := range 2 {
		calls.Go(func() {
			errs[i] = db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
				runs[i]++
				for step, key := range []uuid.UUID{keys[i], keys[1-i]} { // the opposite order (against D14)
					_, err := tx.Exec(ctx, `UPDATE idempotency_keys SET response = '{}' WHERE account_id = $1 AND key = $2`, account, key)
					if err != nil {
						return err
					}
					if step == 0 && runs[i] == 1 {
						held.Done()
						held.Wait() // both hold their first row now
					}
				}
				return nil
			})
		})
	}
	calls.Wait()

	require.Equal(t, []error{nil, nil}, errs)
	require.Equal(t, 3, runs[0]+runs[1])
}

func TestFullPoolAnswersUnavailableInsteadOfWaiting(t *testing.T) {
	kit := testkit.NewDB(t)
	config := kit.App.Config()
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	defer pool.Close()
	busy, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	defer busy.Release()

	err = db.InTx(t.Context(), pool, func(context.Context, pgx.Tx) error { return nil })
	require.Equal(t, apierror.Overloaded(), err)
}
```

## `audit/audit.go`

```go
// Package audit writes the append-only history of changes (S02, S17, S28).
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
)

// Entry describes one change. It names fields and never holds a value of personal data (S28).
type Entry struct {
	Actor    actor.Actor
	Action   string // "<module>.<verb>"
	EntityID uuid.UUID
	Changed  []string       // names of the changed fields
	Details  map[string]any // ids, status names, and a reason code only
}

// Record writes the entry in the transaction of the change. Without the entry the change must fail.
func Record(ctx context.Context, tx pgx.Tx, e Entry) error {
	return RecordMany(ctx, tx, e, []uuid.UUID{e.EntityID})
}

// RecordMany writes one entry per record of a bulk action with one statement. It ignores e.EntityID.
func RecordMany(ctx context.Context, tx pgx.Tx, e Entry, entityIDs []uuid.UUID) error {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	payload, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("encode audit details: %w", err)
	}
	changed := e.Changed
	if changed == nil {
		changed = []string{}
	}
	ids := make([]uuid.UUID, len(entityIDs))
	for i := range ids {
		ids[i] = uuid.NewV7()
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (id, company_id, account_id, session_id, action, entity_id, changed, details, request_id)
		SELECT unnest($1::uuid[]), $2, $3, $4, $5, unnest($6::uuid[]), $7, $8, $9`,
		ids, nullable(e.Actor.CompanyID), nullable(e.Actor.AccountID), nullable(e.Actor.SessionID),
		e.Action, entityIDs, changed, payload, apierror.RequestID(ctx))
	if err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}
	return nil
}

func nullable(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}
```

## `pagination/pagination.go`

```go
// Package pagination builds keyset pages over (sort column, id) (D05, D10).
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/apierror"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Kind is the type of a sort column. A cursor with another type is refused before it reaches PostgreSQL.
type Kind int

const (
	Text Kind = iota
	Time
	Int
)

// Column is one allowed sort column. SQL is a constant of the repository, never input.
type Column struct {
	Key  string
	SQL  string
	Kind Kind
}

// Sort is a checked sort order.
type Sort struct {
	Column Column
	Desc   bool
}

func (s Sort) name() string {
	if s.Desc {
		return "-" + s.Column.Key
	}
	return s.Column.Key
}

// ParseSort reads "name" or "-name" against the whitelist.
func ParseSort(raw string, allowed []Column, fallback Sort) (Sort, error) {
	if raw == "" {
		return fallback, nil
	}
	key, desc := strings.CutPrefix(raw, "-")
	for _, column := range allowed {
		if column.Key == key {
			return Sort{Column: column, Desc: desc}, nil
		}
	}
	return Sort{}, invalid("query.sort")
}

type cursor struct {
	Sort  string    `json:"s"`
	Value string    `json:"v"`
	ID    uuid.UUID `json:"i"`
}

// Seek is the checked start of a page. The zero value starts at the first row.
type Seek struct {
	set   bool
	value any
	id    uuid.UUID
}

// ParseCursor reads the opaque cursor. It is valid only with the sort that made it.
func ParseCursor(raw string, sort Sort) (Seek, error) {
	if raw == "" {
		return Seek{}, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return Seek{}, invalid("query.cursor")
	}
	var c cursor
	if err := json.Unmarshal(data, &c); err != nil || c.Sort != sort.name() {
		return Seek{}, invalid("query.cursor")
	}
	value, err := decode(c.Value, sort.Column.Kind)
	if err != nil {
		return Seek{}, invalid("query.cursor")
	}
	return Seek{set: true, value: value, id: c.ID}, nil
}

func decode(raw string, kind Kind) (any, error) {
	switch kind {
	case Time:
		return time.Parse(time.RFC3339Nano, raw)
	case Int:
		return strconv.ParseInt(raw, 10, 64)
	default:
		if strings.ContainsRune(raw, 0) { // PostgreSQL text holds no NUL
			return nil, strconv.ErrSyntax
		}
		return raw, nil
	}
}

// Finish adds the cursor condition, the order, and the limit to a query that ends in a WHERE clause.
// It reads one row more than the page to know whether a next page exists.
func Finish(sql string, args pgx.NamedArgs, sort Sort, seek Seek, limit int) string {
	compare, direction := ">", "ASC"
	if sort.Desc {
		compare, direction = "<", "DESC"
	}
	var b strings.Builder
	b.WriteString(sql)
	if seek.set {
		// The row comparison keeps rows with equal sort values: none is skipped or repeated.
		b.WriteString(" AND (" + sort.Column.SQL + ", id) " + compare + " (@seek_value, @seek_id)")
		args["seek_value"], args["seek_id"] = seek.value, seek.id
	}
	b.WriteString(" ORDER BY " + sort.Column.SQL + " " + direction + ", id " + direction + " LIMIT @limit")
	args["limit"] = limit + 1
	return b.String()
}

// CursorPage is the body of every list answer.
type CursorPage[T any] struct {
	Items      []T     `json:"items" nullable:"false"`
	NextCursor *string `json:"next_cursor" doc:"Opaque. Null on the last page"`
}

// Page cuts the extra row and makes the next cursor. position returns the sort value and the id of a row.
func Page[R, T any](rows []R, limit int, sort Sort, position func(R) (any, uuid.UUID), toDTO func(R) T) (CursorPage[T], error) {
	page := CursorPage[T]{Items: make([]T, 0, min(len(rows), limit))}
	if len(rows) > limit {
		rows = rows[:limit]
		value, id := position(rows[limit-1])
		next, err := encode(sort, value, id)
		if err != nil {
			return CursorPage[T]{}, err
		}
		page.NextCursor = &next
	}
	for _, row := range rows {
		page.Items = append(page.Items, toDTO(row))
	}
	return page, nil
}

func encode(sort Sort, value any, id uuid.UUID) (string, error) {
	var text string
	switch v := value.(type) {
	case time.Time:
		text = v.UTC().Format(time.RFC3339Nano)
	case int64:
		text = strconv.FormatInt(v, 10)
	case string:
		text = v
	default:
		return "", strconv.ErrSyntax
	}
	data, err := json.Marshal(cursor{Sort: sort.name(), Value: text, ID: id})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

// EscapeLike makes a search text literal inside an ILIKE pattern.
func EscapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

func invalid(path string) error {
	return apierror.ValidationFailed(apierror.Detail{Path: path, Code: "invalid", Message: "nilai tidak valid"})
}
```

`pagination/numbered.go` adds the numbered shape (ADR 0028): `Number`, `NumberedPage`, `ReadNumbered`, `Numbered`, `Count`, and `Ordered`. Read the file;
`auth` and `company` show the use. `platform/report` makes the CSV and the print data of a list (`export-csv`).

The cursor is readable for a curious client. It holds only values that the client has already seen in the list. It is not signed: a
changed cursor moves the start of the page inside the same Company and nothing more.

`pagination/pagination_test.go`:

```go
package pagination

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

// FuzzCursor sends random text: no input may panic, and every accepted cursor has the type of the column (T13).
func FuzzCursor(f *testing.F) {
	sort := Sort{Column: Column{Key: "created_at", SQL: "created_at", Kind: Time}, Desc: true}
	valid, err := encode(sort, time.Now(), uuid.NewV7())
	require.NoError(f, err)
	f.Add(valid)
	f.Add("")
	f.Add("eyJzIjoiLWNyZWF0ZWRfYXQifQ")
	f.Fuzz(func(t *testing.T, raw string) {
		seek, err := ParseCursor(raw, sort)
		if err == nil && seek.set {
			require.IsType(t, time.Time{}, seek.value)
		}
	})
}

func TestCursorOfAnotherSortIsRefused(t *testing.T) {
	byName := Sort{Column: Column{Key: "name", SQL: "name", Kind: Text}}
	raw, err := encode(byName, "Ani", uuid.NewV7())
	require.NoError(t, err)

	_, err = ParseCursor(raw, byName)
	require.NoError(t, err)
	byName.Desc = true
	_, err = ParseCursor(raw, byName)
	require.ErrorContains(t, err, "validation_failed")
}
```

## `idempotency/idempotency.go`

```go
// Package idempotency stores the first answer of a request and replays it (S11).
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
)

var (
	ErrKeyReused  = apierror.New(http.StatusUnprocessableEntity, apierror.CodeIdempotencyKeyReused, "Permintaan ini sudah dipakai untuk data lain.")
	ErrInProgress = apierror.New(http.StatusConflict, apierror.CodeIdempotencyInProgress, "Permintaan yang sama masih diproses.")
)

// Run executes effect once per (account, key). A repeat with the same operation and body gets the stored answer.
// The claim, the effect, and the answer share tx, so a failed effect leaves no key behind.
func Run[In, Out any](ctx context.Context, tx pgx.Tx, a actor.Actor, key uuid.UUID, operation string, input In, effect func() (Out, error)) (Out, error) {
	var zero Out
	hash, err := requestHash(operation, a.CompanyID, input)
	if err != nil {
		return zero, err
	}
	stored, err := claim(ctx, tx, a.AccountID, key, hash)
	if err != nil {
		return zero, err
	}
	if stored != nil {
		var out Out
		if err := json.Unmarshal(stored, &out); err != nil {
			return zero, fmt.Errorf("read stored answer: %w", err)
		}
		return out, nil
	}
	out, err := effect()
	if err != nil {
		return zero, err
	}
	body, err := json.Marshal(out)
	if err != nil {
		return zero, fmt.Errorf("encode answer: %w", err)
	}
	_, err = tx.Exec(ctx, `UPDATE idempotency_keys SET response = $3 WHERE account_id = $1 AND key = $2`, a.AccountID, key, body)
	if err != nil {
		return zero, fmt.Errorf("store answer: %w", err)
	}
	return out, nil
}

// claim returns the stored answer of a finished request, or nil when this request is the first.
func claim(ctx context.Context, tx pgx.Tx, accountID, key uuid.UUID, hash []byte) ([]byte, error) {
	// A second request waits on the unique index until the first one ends. The wait holds a connection, so it is short.
	var previous string
	if err := tx.QueryRow(ctx, `SELECT current_setting('lock_timeout')`).Scan(&previous); err != nil {
		return nil, fmt.Errorf("read lock timeout: %w", err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
		return nil, fmt.Errorf("set lock timeout: %w", err)
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (account_id, key, request_hash) VALUES ($1, $2, $3)
		ON CONFLICT (account_id, key) DO NOTHING`, accountID, key, hash)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "55P03" {
		return nil, ErrInProgress
	}
	if err != nil {
		return nil, fmt.Errorf("claim idempotency key: %w", err)
	}
	// The effect takes its own row locks and must be able to wait for them.
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`, previous); err != nil {
		return nil, fmt.Errorf("restore lock timeout: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil, nil
	}
	var storedHash, response []byte
	err = tx.QueryRow(ctx, `SELECT request_hash, response FROM idempotency_keys WHERE account_id = $1 AND key = $2`,
		accountID, key).Scan(&storedHash, &response)
	if err != nil {
		return nil, fmt.Errorf("read idempotency key: %w", err)
	}
	if string(storedHash) != string(hash) {
		return nil, ErrKeyReused
	}
	return response, nil
}

func requestHash(operation string, companyID uuid.UUID, input any) ([]byte, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	sum := sha256.New()
	sum.Write([]byte(operation + "\x00" + companyID.String() + "\x00"))
	sum.Write(body)
	return sum.Sum(nil), nil
}
```

- The unique key makes the second request wait. After the commit of the first one, it reads the stored answer. After a rollback, it
  becomes the first one itself.
- `claim` changes `lock_timeout` for its own `INSERT` only and puts the old value back.
- The package needs `READ COMMITTED`, the default of `db.InCompany`: the second statement must see the row that was just committed.
