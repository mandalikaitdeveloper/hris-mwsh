package auth_test

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

const (
	idle     = int32(30)
	lifetime = int32(720)
)

func run(t *testing.T, kit *testkit.DB, sql string, args ...any) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

func newAccount(t *testing.T, kit *testkit.DB, username string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	run(t, kit, `INSERT INTO accounts (id, username, display_name) VALUES ($1, $2, 'Contoh')`, id, username)
	return id
}

func newCompany(t *testing.T, kit *testkit.DB, code string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	run(t, kit, `INSERT INTO companies (id, code, name) VALUES ($1, $2, $2)`, id, code)
	return id
}

// openSession stores a session through the repository and returns the hash of its token.
func openSession(t *testing.T, kit *testkit.DB, accountID uuid.UUID, audience actor.Audience, minutes *int32) []byte {
	t.Helper()
	id := uuid.NewV7()
	hash := sha256.Sum256([]byte(id.String()))
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		return auth.InsertSession(ctx, tx, store.InsertSessionParams{
			ID: id, AccountID: accountID, Audience: string(audience), TokenHash: hash[:],
			PasswordAt: time.Now(), LifetimeMinutes: minutes,
		})
	}))
	return hash[:]
}

func find(t *testing.T, kit *testkit.DB, hash []byte, audience actor.Audience) error {
	t.Helper()
	return db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		_, err := auth.FindSession(ctx, tx, store.GetLiveSessionParams{
			TokenHash: hash, Audience: string(audience), IdleMinutes: idle,
		})
		return err
	})
}

func TestFindSessionReturnsTheSessionAndItsAccount(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	accountID := newAccount(t, kit, "abc")
	minutes := lifetime
	hash := openSession(t, kit, accountID, actor.AudienceHR, &minutes)

	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		found, err := auth.FindSession(ctx, tx, store.GetLiveSessionParams{
			TokenHash: hash, Audience: string(actor.AudienceHR), IdleMinutes: idle,
		})
		require.NoError(t, err)
		require.Equal(t, accountID, found.AccountID)
		require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM sessions WHERE id = $1`, found.ID))
		return nil
	}))
}

func TestOnlyALiveSessionOfTheAudienceIsFound(t *testing.T) {
	parallel(t)
	cases := []struct {
		name     string
		audience actor.Audience
		change   string // applied to the sessions table by the owner
	}{
		{name: "the other audience", audience: actor.AudienceEmployee, change: `UPDATE sessions SET updated_at = now()`},
		{name: "a revoked session", audience: actor.AudienceHR, change: `UPDATE sessions SET revoked_at = now()`},
		{name: "past the fixed end", audience: actor.AudienceHR,
			change: `UPDATE sessions SET created_at = now() - interval '13 hours', expires_at = now() - interval '1 second'`},
		{name: "idle too long", audience: actor.AudienceHR,
			change: `UPDATE sessions SET last_seen_at = now() - interval '31 minutes'`},
		{name: "a closed Account", audience: actor.AudienceHR, change: `UPDATE accounts SET status = 'closed'`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			minutes := lifetime
			hash := openSession(t, kit, newAccount(t, kit, "abc"), actor.AudienceHR, &minutes)
			require.NoError(t, find(t, kit, hash, actor.AudienceHR), "the session is live before the change")
			run(t, kit, c.change)

			err := find(t, kit, hash, c.audience)

			require.ErrorIs(t, err, auth.ErrNoSession)
		})
	}
}

func TestASessionWithoutAFixedEndIsFound(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	hash := openSession(t, kit, newAccount(t, kit, "abc"), actor.AudienceEmployee, nil)

	require.NoError(t, find(t, kit, hash, actor.AudienceEmployee))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM sessions WHERE expires_at IS NULL`))
}

func TestInsertSessionSetsTheFixedEndFromTheLifetime(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	minutes := lifetime

	openSession(t, kit, newAccount(t, kit, "abc"), actor.AudienceHR, &minutes)

	require.Equal(t, 1, kit.Count(t,
		`SELECT count(*) FROM sessions WHERE expires_at = created_at + interval '12 hours'`))
}

func TestTouchSessionWritesAtMostOnceAMinute(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	openSession(t, kit, newAccount(t, kit, "abc"), actor.AudienceEmployee, nil)
	var id uuid.UUID
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM sessions`).Scan(&id))
	touch := func() {
		require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
			return auth.TouchSession(ctx, tx, id)
		}))
	}

	run(t, kit, `UPDATE sessions SET last_seen_at = now() - interval '30 seconds'`)
	touch()
	require.Equal(t, 1, kit.Count(t,
		`SELECT count(*) FROM sessions WHERE last_seen_at < now() - interval '20 seconds'`), "too soon to write")

	run(t, kit, `UPDATE sessions SET last_seen_at = now() - interval '2 minutes'`)
	touch()
	require.Equal(t, 1, kit.Count(t,
		`SELECT count(*) FROM sessions WHERE last_seen_at > now() - interval '20 seconds'`))
}

// bind makes an Employee in the Company and binds it to the Account.
func bind(t *testing.T, kit *testkit.DB, accountID, companyID uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	run(t, kit, `INSERT INTO employees (id, company_id, number, name) VALUES ($1, $2, $3, 'Contoh')`,
		id, companyID, id.String()[24:])
	run(t, kit, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		accountID, companyID, id)
	return id
}

func TestFindBoundEmployeeReadsTheOwnRowOnly(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	companyID := newCompany(t, kit, "A")
	mine, other, unbound := newAccount(t, kit, "abc"), newAccount(t, kit, "def"), newAccount(t, kit, "ghi")
	employeeID := bind(t, kit, mine, companyID)
	bind(t, kit, other, companyID)
	find := func(session, asked uuid.UUID) (gotCompany, gotEmployee uuid.UUID, err error) {
		err = db.InAccount(t.Context(), kit.App, session, func(ctx context.Context, tx pgx.Tx) error {
			found, err := auth.FindBoundEmployee(ctx, tx, asked)
			gotCompany, gotEmployee = found.CompanyID, found.EmployeeID
			return err
		})
		return gotCompany, gotEmployee, err
	}

	gotCompany, gotEmployee, err := find(mine, mine)
	require.NoError(t, err)
	require.Equal(t, companyID, gotCompany)
	require.Equal(t, employeeID, gotEmployee)

	_, _, err = find(unbound, unbound)
	require.ErrorIs(t, err, auth.ErrNotBound)
	// The filter alone would return this row, so the policy is what hides it.
	_, _, err = find(mine, other)
	require.ErrorIs(t, err, auth.ErrNotBound)
}
