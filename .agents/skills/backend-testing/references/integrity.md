# Integrity Tests: Races, Idempotency, Reversal, N+1, Isolation

Rules T07–T11. T01 to T06 prove that one request does the right thing. These tests prove that the wrong, the repeated, and the parallel
request cannot cheat. Write them at the service level first; add the HTTP form where access or input matters.

The example is **a balance** with entries that never change. It is not a design of a leave or money module. All code below passed with
`-race` on 2026-12-30.

## The module under test

`migrations/20270101000400_create_balances.sql`:

```sql
-- +goose Up
-- Example of a balance. Delete strategy: never for both tables (S13).
CREATE TABLE balances (
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    amount      BIGINT NOT NULL DEFAULT 0 CONSTRAINT balances_amount_ck CHECK (amount >= 0),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (company_id, employee_id),
    CONSTRAINT balances_employee_fk FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);

CREATE TABLE balance_entries (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    amount      BIGINT NOT NULL CONSTRAINT balance_entries_amount_ck CHECK (amount <> 0),
    reason      TEXT NOT NULL CONSTRAINT balance_entries_reason_ck CHECK (char_length(reason) BETWEEN 1 AND 500),
    reverses_id UUID,
    created_by  UUID NOT NULL,
    posted_at   TIMESTAMPTZ NOT NULL DEFAULT now(), -- set by the database, never by the request
    CONSTRAINT balance_entries_company_id_uq UNIQUE (company_id, id),
    CONSTRAINT balance_entries_reverses_uq UNIQUE (company_id, reverses_id), -- one reversal per entry
    CONSTRAINT balance_entries_balance_fk FOREIGN KEY (company_id, employee_id) REFERENCES balances (company_id, employee_id),
    CONSTRAINT balance_entries_reverses_fk FOREIGN KEY (company_id, reverses_id) REFERENCES balance_entries (company_id, id)
);
CREATE INDEX balance_entries_employee_idx ON balance_entries (company_id, employee_id, posted_at, id);

ALTER TABLE balances ENABLE ROW LEVEL SECURITY;
ALTER TABLE balances FORCE ROW LEVEL SECURITY;
CREATE POLICY balances_company ON balances
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
ALTER TABLE balance_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE balance_entries FORCE ROW LEVEL SECURITY;
CREATE POLICY balance_entries_company ON balance_entries
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, UPDATE (amount, updated_at) ON balances TO hris_app;
GRANT SELECT, INSERT ON balance_entries TO hris_app; -- a posted entry never changes

-- +goose Down
DROP TABLE balance_entries;
DROP TABLE balances;
```

`queries.sql`:

```sql
-- name: EnsureBalance :exec
INSERT INTO balances (company_id, employee_id) VALUES (@company_id, @employee_id)
ON CONFLICT (company_id, employee_id) DO NOTHING;

-- name: AddToBalance :one
UPDATE balances SET amount = amount + @delta, updated_at = now()
WHERE company_id = @company_id AND employee_id = @employee_id AND amount + @delta >= 0
RETURNING amount;

-- name: GetEntry :one
SELECT * FROM balance_entries WHERE company_id = @company_id AND id = @id;

-- name: InsertEntry :one
INSERT INTO balance_entries (id, company_id, employee_id, amount, reason, reverses_id, created_by)
VALUES (@id, @company_id, @employee_id, @amount, @reason, @reverses_id, @created_by)
RETURNING *;
```

`repository.go`:

```go
package balance

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/balance/internal/store"
)

// add changes the total in one statement. The condition refuses a negative total under any number of parallel calls (D08).
func add(ctx context.Context, tx pgx.Tx, params store.AddToBalanceParams) (int64, error) {
	q := store.New(tx)
	err := q.EnsureBalance(ctx, store.EnsureBalanceParams{CompanyID: params.CompanyID, EmployeeID: params.EmployeeID})
	if err != nil {
		return 0, fmt.Errorf("ensure balance: %w", mapWriteError(err))
	}
	total, err := q.AddToBalance(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInsufficient
	}
	if err != nil {
		return 0, fmt.Errorf("add to balance: %w", err)
	}
	return total, nil
}

func findEntry(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.BalanceEntry, error) {
	row, err := store.New(tx).GetEntry(ctx, store.GetEntryParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.BalanceEntry{}, ErrEntryNotFound
	}
	if err != nil {
		return store.BalanceEntry{}, fmt.Errorf("get balance entry: %w", err)
	}
	return row, nil
}

func insertEntry(ctx context.Context, tx pgx.Tx, params store.InsertEntryParams) (store.BalanceEntry, error) {
	row, err := store.New(tx).InsertEntry(ctx, params)
	if err != nil {
		return store.BalanceEntry{}, fmt.Errorf("insert balance entry: %w", mapWriteError(err))
	}
	return row, nil
}
```

`service.go`:

```go
package balance

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/balance/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/idempotency"
)

// Post adds an entry and changes the total. A repeat with the same key returns the first answer (S11).
// Errors: ErrEmployeeNotFound, ErrInsufficient, idempotency.ErrKeyReused, idempotency.ErrInProgress.
func (s *Service) Post(ctx context.Context, a actor.Actor, key uuid.UUID, in EntryInput) (EntryDTO, error) {
	if in.Amount == 0 {
		return EntryDTO{}, apierror.ValidationFailed(apierror.Detail{Path: "amount", Code: "invalid", Message: "tidak boleh 0"})
	}
	var out EntryDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		out, err = idempotency.Run(ctx, tx, a, key, "balance.post", in, func() (EntryDTO, error) {
			return record(ctx, tx, a, "balance.post", store.InsertEntryParams{
				ID: uuid.NewV7(), CompanyID: a.CompanyID, EmployeeID: in.EmployeeID,
				Amount: in.Amount, Reason: in.Reason, CreatedBy: a.AccountID,
			})
		})
		return err
	})
	return out, err
}

// Reverse corrects a posted entry with a new entry that names it (S13). It needs no Idempotency-Key: a second
// call finds the unique reversal. Errors: ErrEntryNotFound, ErrAlreadyReversed, ErrInsufficient.
func (s *Service) Reverse(ctx context.Context, a actor.Actor, entryID uuid.UUID, reason string) (EntryDTO, error) {
	var out EntryDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		original, err := findEntry(ctx, tx, a.CompanyID, entryID)
		if err != nil {
			return err
		}
		out, err = record(ctx, tx, a, "balance.reverse", store.InsertEntryParams{
			ID: uuid.NewV7(), CompanyID: a.CompanyID, EmployeeID: original.EmployeeID,
			Amount: -original.Amount, Reason: reason, ReversesID: &original.ID, CreatedBy: a.AccountID,
		})
		return err
	})
	return out, err
}

func record(ctx context.Context, tx pgx.Tx, a actor.Actor, action string, params store.InsertEntryParams) (EntryDTO, error) {
	total, err := add(ctx, tx, store.AddToBalanceParams{
		CompanyID: params.CompanyID, EmployeeID: params.EmployeeID, Delta: params.Amount,
	})
	if err != nil {
		return EntryDTO{}, err
	}
	row, err := insertEntry(ctx, tx, params)
	if err != nil {
		return EntryDTO{}, err
	}
	return toDTO(row, total), audit.Record(ctx, tx, audit.Entry{Actor: a, Action: action, EntityID: row.ID})
}
```

`dto.go`. The header is a required input, and the total is not:

```go
package balance

import (
	"time"
	"uuid"

	"hris/api/internal/modules/balance/internal/store"
)

// EntryInput holds a choice, an amount, and a text. The total, the actor, and the time come from the server (S10).
type EntryInput struct {
	EmployeeID uuid.UUID `json:"employee_id"`
	Amount     int64     `json:"amount" minimum:"-1000000000" maximum:"1000000000" doc:"Never 0"`
	Reason     string    `json:"reason" minLength:"1" maxLength:"500"`
}

type EntryDTO struct {
	ID         uuid.UUID  `json:"id"`
	EmployeeID uuid.UUID  `json:"employee_id"`
	Amount     int64      `json:"amount"`
	Balance    int64      `json:"balance" doc:"Total after this entry"`
	ReversesID *uuid.UUID `json:"reverses_id"`
	PostedAt   time.Time  `json:"posted_at"`
}

func toDTO(row store.BalanceEntry, total int64) EntryDTO {
	return EntryDTO{
		ID: row.ID, EmployeeID: row.EmployeeID, Amount: row.Amount, Balance: total,
		ReversesID: row.ReversesID, PostedAt: row.PostedAt,
	}
}

type postInput struct {
	// A value, not a pointer: Huma then requires the header (S11).
	Key  uuid.UUID `header:"Idempotency-Key" required:"true" doc:"One key per form submission"`
	Body EntryInput
}

type entryOutput struct{ Body EntryDTO }
```

## The tests

```go
package balance_test

import (
	"errors"
	"math"
	"net/http"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/balance"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/idempotency"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func newEmployee(t *testing.T, kit *testkit.DB, company uuid.UUID) uuid.UUID {
	t.Helper()
	division, employee := uuid.NewV7(), uuid.NewV7()
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO divisions (id, company_id, code, name) VALUES ($1, $2, 'OPS', 'Operasional')`, division, company)
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(), `
		INSERT INTO employees (id, company_id, division_id, number, full_name) VALUES ($1, $2, $3, '1', 'Contoh Satu')`,
		employee, company, division)
	require.NoError(t, err)
	return employee
}

func setup(t *testing.T, amount int64) (*testkit.DB, *balance.Service, actor.Actor, balance.EntryInput) {
	t.Helper()
	kit := testkit.NewDB(t)
	company := kit.NewCompany(t)
	svc, hr := balance.New(kit.App), testkit.HRActor(company)
	in := balance.EntryInput{EmployeeID: newEmployee(t, kit, company), Amount: amount, Reason: "Contoh"}
	if amount != 0 {
		_, err := svc.Post(t.Context(), hr, uuid.New(), in)
		require.NoError(t, err)
	}
	return kit, svc, hr, in
}

func total(t *testing.T, kit *testkit.DB, employee uuid.UUID) int {
	t.Helper()
	return kit.Count(t, `SELECT amount FROM balances WHERE employee_id = $1`, employee)
}

func TestTenParallelUsesOfTheLastUnitTakeItOnce(t *testing.T) {
	kit, svc, hr, in := setup(t, 1)
	in.Amount = -1

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.Post(t.Context(), hr, uuid.New(), in) })
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorIs(t, err, balance.ErrInsufficient)
	}
	require.Equal(t, 1, succeeded)
	require.Zero(t, total(t, kit, in.EmployeeID))
	require.Equal(t, 2, kit.Count(t, `SELECT count(*) FROM balance_entries`))
	require.Equal(t, 2, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'balance.post'`))
}

// The held lock makes the overlap certain: both calls wait on the same row before one of them decides.
func TestTwoUsesThatOverlapForCertainTakeTheLastUnitOnce(t *testing.T) {
	kit, svc, hr, in := setup(t, 1)
	in.Amount = -1
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM balances WHERE employee_id = $1 FOR UPDATE`, in.EmployeeID)
	require.NoError(t, err)

	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.Post(t.Context(), hr, uuid.New(), in) })
	}
	kit.WaitForLockWaiters(t, 2)
	require.NoError(t, holder.Rollback(t.Context()))
	wg.Wait()

	require.ErrorIs(t, errors.Join(errs...), balance.ErrInsufficient)
	require.True(t, errs[0] == nil || errs[1] == nil)
	require.Zero(t, total(t, kit, in.EmployeeID))
}

func TestRepeatWithTheSameKeyReturnsTheFirstAnswer(t *testing.T) {
	kit, svc, hr, in := setup(t, 0)
	in.Amount = 5
	key := uuid.New()

	first, err := svc.Post(t.Context(), hr, key, in)
	require.NoError(t, err)
	second, err := svc.Post(t.Context(), hr, key, in)
	require.NoError(t, err)

	require.Equal(t, first.ID, second.ID)
	require.True(t, first.PostedAt.Equal(second.PostedAt))
	require.Equal(t, 5, total(t, kit, in.EmployeeID))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'balance.post'`))
}

func TestSameKeyWithAnotherBodyIsRefused(t *testing.T) {
	kit, svc, hr, in := setup(t, 0)
	in.Amount = 5
	key := uuid.New()
	_, err := svc.Post(t.Context(), hr, key, in)
	require.NoError(t, err)

	in.Amount = 6
	_, err = svc.Post(t.Context(), hr, key, in)

	require.ErrorIs(t, err, idempotency.ErrKeyReused)
	require.Equal(t, 5, total(t, kit, in.EmployeeID))
}

func TestTenParallelCallsWithOneKeyHaveOneEffect(t *testing.T) {
	kit, svc, hr, in := setup(t, 0)
	in.Amount = 5
	key := uuid.New()

	ids, errs := make([]uuid.UUID, 10), make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			var entry balance.EntryDTO
			entry, errs[i] = svc.Post(t.Context(), hr, key, in)
			ids[i] = entry.ID
		})
	}
	wg.Wait()

	answers := map[uuid.UUID]bool{}
	for i, err := range errs {
		if err != nil {
			require.ErrorIs(t, err, idempotency.ErrInProgress)
			continue
		}
		answers[ids[i]] = true
	}
	require.Len(t, answers, 1)
	require.Equal(t, 5, total(t, kit, in.EmployeeID))
}

func TestFailedPostLeavesNoKeyBehind(t *testing.T) {
	_, svc, hr, in := setup(t, 1)
	key := uuid.New()
	in.Amount = -2
	_, err := svc.Post(t.Context(), hr, key, in)
	require.ErrorIs(t, err, balance.ErrInsufficient)

	in.Amount = 3
	_, err = svc.Post(t.Context(), hr, key, in)

	require.NoError(t, err)
}

func TestTenParallelReversalsRestoreTheBalanceOnce(t *testing.T) {
	kit, svc, hr, in := setup(t, 100)
	in.Amount = -10
	entry, err := svc.Post(t.Context(), hr, uuid.New(), in)
	require.NoError(t, err)

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.Reverse(t.Context(), hr, entry.ID, "Salah input") })
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorIs(t, err, balance.ErrAlreadyReversed)
	}
	require.Equal(t, 1, succeeded)
	require.Equal(t, 100, total(t, kit, in.EmployeeID))
}

func TestPostedEntryCannotBeChangedByTheApplicationRole(t *testing.T) {
	kit, _, hr, _ := setup(t, 1)
	for _, statement := range []string{
		`UPDATE balance_entries SET amount = 9`, `DELETE FROM balance_entries`,
		`UPDATE audit_logs SET action = 'a.b'`, `DELETE FROM audit_logs`, `TRUNCATE audit_logs`,
	} {
		_, err := kit.App.Exec(t.Context(), statement)
		require.ErrorContains(t, err, "permission denied", statement)
	}
	require.NotEqual(t, uuid.Nil(), hr.AccountID)
}

func TestPostOverHTTPNeedsAKeyAndRefusesTamperedInput(t *testing.T) {
	app := testkit.NewApp(t)
	company := app.NewCompany(t)
	employee := newEmployee(t, app.DB, company)
	request := func(key uuid.UUID, body map[string]any) testkit.Response {
		body["employee_id"], body["reason"] = employee, "Contoh"
		return app.Do(t, testkit.Request{
			Method: http.MethodPost, Path: "/hr/balance-entries", CompanyID: company,
			Token: app.HR(company, permission.BalanceAdjust), IdempotencyKey: key, Body: body,
		})
	}

	testkit.RequireError(t, request(uuid.Nil(), map[string]any{"amount": 5}), 422, "validation_failed")
	testkit.RequireError(t, request(uuid.New(), map[string]any{"amount": 5, "balance": 999}), 422, "validation_failed")
	testkit.RequireError(t, request(uuid.New(), map[string]any{"amount": 0}), 422, "validation_failed")
	testkit.RequireError(t, request(uuid.New(), map[string]any{"amount": int64(math.MaxInt64)}), 422, "validation_failed")
	testkit.RequireError(t, request(uuid.New(), map[string]any{"amount": -1}), 409, "invalid_state")
	require.Zero(t, app.Count(t, `SELECT count(*) FROM balance_entries`))
	require.Equal(t, http.StatusCreated, request(uuid.New(), map[string]any{"amount": 5}).Status)
}
```

## Reading them

| Test | Proves | Breaks when you remove |
|---|---|---|
| `TestTenParallelUsesOfTheLastUnitTakeItOnce` | D08 | `AND amount + @delta >= 0` |
| `TestTwoUsesThatOverlapForCertainTakeTheLastUnitOnce` | the same, with a certain overlap | the same |
| `TestRepeatWithTheSameKeyReturnsTheFirstAnswer` | S11 | `idempotency.Run` |
| `TestSameKeyWithAnotherBodyIsRefused` | the hash | the body in the hash |
| `TestTenParallelCallsWithOneKeyHaveOneEffect` | the claim waits | the unique key |
| `TestFailedPostLeavesNoKeyBehind` | one transaction | the shared `tx` |
| `TestTenParallelReversalsRestoreTheBalanceOnce` | S13, D13 | `balance_entries_reverses_uq` |
| `TestPostedEntryCannotBeChangedByTheApplicationRole` | S13, S17 | a wider `GRANT` |
| `TestPostOverHTTPNeedsAKeyAndRefusesTamperedInput` | S10, S12, H02 | the tags, or the strict body |

## Races (T07)

**Pattern A, many calls.** At least 10 goroutines with `wg.Go`. Collect results by index. After `wg.Wait()`, count the successes, assert the exact
error of each other call, then read the invariant as the owner: balance, entries, audit, jobs.

**Pattern B, a held lock.** Parallel calls can finish one after the other by luck, and the test passes without a guard. Hold the row lock in
the test, start the calls, wait until PostgreSQL shows them waiting, then release. Use it for each guard whose failure would cost money
or trust.

- The pool of the kit has 10 connections. More calls wait for one, which is fine.
- A service method that takes a second connection while it holds one can block the test. That is a bug: fix the method.
- Write one race per guarded path. The race of "suspend" says nothing about "transfer".
- A race test that passed once proves little. Run it with `-count=20`, and break the guard once.

## Statement count (T09)

`TestListRunsTheSameStatementsForOneAndTwentyRows` in `../../backend-module/templates/06-tests.md`. Assert that the first count is above zero: a counter
that never counts would make 0 equal to 0. For a record with child rows, compare 1 and 20 children.

## Isolation (T10)

Two Companies, each with a record. Company B reads, changes, deletes, runs each action, and lists. Run it with `kit.App` and with
`kit.Owner` (`../../backend-dev-flow/references/rules/testing.md` → T10). For a `/me/*` operation, do the same with two employees of **one** Company.

## Abuse cases (T11)

Start from the seven questions of `backend-security-review` → Abuse-case walk. The assertion always has two parts: the refusal, and the
state that did not change.
