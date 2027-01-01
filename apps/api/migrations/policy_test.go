package migrations_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

type tenants struct {
	ptA, ptB             uuid.UUID
	sari, budi           uuid.UUID // accounts: Sari is an Employee of PT A, Budi of PT B
	sariStaff, budiStaff uuid.UUID // employees
	roleA, roleB         uuid.UUID // a Jabatan of each Company, with the key account:access
	idleA                uuid.UUID // a Jabatan of PT A that nobody holds, with the key account:write
}

// Sari holds a Jabatan in both Companies and Budi in PT A, so the Company and the Account each select other rows.
func newTenants(t *testing.T, kit *testkit.DB) tenants {
	t.Helper()
	f := tenants{ptA: newCompany(t, kit, "PTA"), ptB: newCompany(t, kit, "PTB")}
	f.sari, f.budi = newAccount(t, kit, "sri"), newAccount(t, kit, "bds")
	f.sariStaff, f.budiStaff = newEmployee(t, kit, f.ptA, "0007"), newEmployee(t, kit, f.ptB, "0001")
	f.roleA = kit.NewCompanyRole(t, f.ptA, "account:access")
	f.roleB = kit.NewCompanyRole(t, f.ptB, "account:access")
	f.idleA = kit.NewCompanyRole(t, f.ptA, "account:write")
	const bind = `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`
	must(t, kit, bind, f.sari, f.ptA, f.sariStaff)
	must(t, kit, bind, f.budi, f.ptB, f.budiStaff)
	const give = `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`
	must(t, kit, give, f.ptA, f.sari, f.roleA)
	must(t, kit, give, f.ptB, f.sari, f.roleB)
	must(t, kit, give, f.ptA, f.budi, f.roleA)
	return f
}

// pairs reads "company account" of each row that the transaction sees.
func pairs(ctx context.Context, t *testing.T, tx pgx.Tx, table string) []string {
	t.Helper()
	rows, err := tx.Query(ctx, `SELECT company_id::text || ' ' || account_id::text FROM `+pgx.Identifier{table}.Sanitize())
	require.NoError(t, err)
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return found
}

func pair(company, account uuid.UUID) string { return company.String() + " " + account.String() }

func TestThePoliciesOfTheTwoLinkTables(t *testing.T) {
	kit := testkit.NewDB(t)
	f := newTenants(t, kit)
	states := []struct {
		name            string
		run             func(fn func(ctx context.Context, tx pgx.Tx) error) error
		employees, role []string
	}{
		{
			name: "only the Account",
			run: func(fn func(ctx context.Context, tx pgx.Tx) error) error {
				return db.InAccount(t.Context(), kit.App, f.sari, fn)
			},
			employees: []string{pair(f.ptA, f.sari)},
			role:      []string{pair(f.ptA, f.sari), pair(f.ptB, f.sari)},
		},
		{
			name: "only the Company",
			run: func(fn func(ctx context.Context, tx pgx.Tx) error) error {
				return db.InCompany(t.Context(), kit.App, f.ptA, fn)
			},
			employees: []string{pair(f.ptA, f.sari)},
			role:      []string{pair(f.ptA, f.sari), pair(f.ptA, f.budi)},
		},
		{
			name: "nothing",
			run: func(fn func(ctx context.Context, tx pgx.Tx) error) error {
				return db.InTx(t.Context(), kit.App, fn)
			},
		},
	}
	for _, state := range states {
		t.Run(state.name, func(t *testing.T) {
			require.NoError(t, state.run(func(ctx context.Context, tx pgx.Tx) error {
				assert.ElementsMatch(t, state.employees, pairs(ctx, t, tx, "account_employees"))
				assert.ElementsMatch(t, state.role, pairs(ctx, t, tx, "account_company_roles"))
				return nil
			}))
		})
	}
}

// asAccount is a writable transaction with only the Account set; InAccount itself is read only.
func asAccount(t *testing.T, kit *testkit.DB, account uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	return db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.account_id', $1, true)`, account.String()); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// affected is a statement that a policy hides: no error, no row.
func affected(want int64, sql string, args ...any) func(t *testing.T) func(ctx context.Context, tx pgx.Tx) error {
	return func(t *testing.T) func(ctx context.Context, tx pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, sql, args...)
			require.NoError(t, err)
			assert.Equal(t, want, tag.RowsAffected())
			return nil
		}
	}
}

func insertRole(company, account, role uuid.UUID) func(ctx context.Context, tx pgx.Tx) error {
	return func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`,
			company, account, role)
		return err
	}
}

// ADR 0022: the Account policy is for reads only, and a Company writes only its own rows.
func TestARoleIsWrittenOnlyThroughTheCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	f := newTenants(t, kit)
	third := newAccount(t, kit, "aaa")
	const update = `UPDATE account_company_roles SET updated_at = now() WHERE account_id = $1`
	const remove = `DELETE FROM account_company_roles WHERE account_id = $1`

	requireCode(t, asAccount(t, kit, third, insertRole(f.ptA, third, f.roleA)), codeDenied)
	require.NoError(t, asAccount(t, kit, f.sari, affected(0, update, f.sari)(t)))
	require.NoError(t, asAccount(t, kit, f.sari, affected(0, remove, f.sari)(t)))

	nothing := func(fn func(ctx context.Context, tx pgx.Tx) error) error { return db.InTx(t.Context(), kit.App, fn) }
	requireCode(t, nothing(insertRole(f.ptA, third, f.roleA)), codeDenied)
	require.NoError(t, nothing(affected(0, update, f.sari)(t)))
	require.NoError(t, nothing(affected(0, remove, f.sari)(t)))

	inA := func(fn func(ctx context.Context, tx pgx.Tx) error) error {
		return db.InCompany(t.Context(), kit.App, f.ptA, fn)
	}
	requireCode(t, inA(insertRole(f.ptB, third, f.roleB)), codeDenied)
	require.NoError(t, inA(affected(1, update, f.sari)(t)))
	require.NoError(t, inA(insertRole(f.ptA, third, f.roleA)))
	require.NoError(t, inA(affected(1, remove, f.sari)(t)))
	assert.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM account_company_roles WHERE company_id = $1 AND account_id = $2`,
		f.ptB, f.sari), "the role in PT B stays")
}

// S09, D16: an Employee is visible only when the Company of the row is set; an Account does not open it.
func TestAnEmployeeIsVisibleOnlyInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	f := newTenants(t, kit)
	ids := func(ctx context.Context, tx pgx.Tx) []uuid.UUID {
		rows, err := tx.Query(ctx, `SELECT id FROM employees`)
		require.NoError(t, err)
		found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		require.NoError(t, err)
		return found
	}

	require.NoError(t, db.InCompany(t.Context(), kit.App, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		assert.Equal(t, []uuid.UUID{f.sariStaff}, ids(ctx, tx))
		return nil
	}))
	require.NoError(t, db.InAccount(t.Context(), kit.App, f.sari, func(ctx context.Context, tx pgx.Tx) error {
		assert.Empty(t, ids(ctx, tx))
		return nil
	}))
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		assert.Empty(t, ids(ctx, tx))
		return nil
	}))
}
