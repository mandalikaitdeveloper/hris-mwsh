package db_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// newNotes makes a Company table as the owner, with the two policies of ADR 0022: one for the set Company, and one
// for the set Account that only reads. The real Company tables come with T6.
func newNotes(t *testing.T, kit *testkit.DB) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), `
		CREATE TABLE notes (id UUID PRIMARY KEY, company_id UUID NOT NULL, account_id UUID NOT NULL);
		ALTER TABLE notes ENABLE ROW LEVEL SECURITY;
		ALTER TABLE notes FORCE ROW LEVEL SECURITY;
		CREATE POLICY notes_company ON notes
			USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
		CREATE POLICY notes_self ON notes FOR SELECT
			USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
		GRANT SELECT, INSERT, UPDATE, DELETE ON notes TO hris_app`)
	require.NoError(t, err)
}

func addNote(t *testing.T, kit *testkit.DB, companyID, accountID uuid.UUID) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO notes (id, company_id, account_id) VALUES ($1, $2, $3)`,
		uuid.NewV7(), companyID, accountID)
	require.NoError(t, err)
}

// settings returns app.company_id and app.account_id of the transaction, "" for not set.
func settings(ctx context.Context, t *testing.T, tx pgx.Tx) (company, account string) {
	t.Helper()
	require.NoError(t, tx.QueryRow(ctx, `
		SELECT coalesce(current_setting('app.company_id', true), ''),
		       coalesce(current_setting('app.account_id', true), '')`).Scan(&company, &account))
	return company, account
}

func countNotes(ctx context.Context, t *testing.T, tx pgx.Tx) (n int) {
	t.Helper()
	require.NoError(t, tx.QueryRow(ctx, `SELECT count(*) FROM notes`).Scan(&n))
	return n
}

// singleConnection is a pool of one, so each call of a test uses the same connection again.
func singleConnection(t *testing.T, kit *testkit.DB) *pgxpool.Pool {
	t.Helper()
	config := kit.App.Config()
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func TestRoleThatPassesThePoliciesIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)

	require.NoError(t, db.CheckRole(t.Context(), kit.App))
	require.ErrorContains(t, db.CheckRole(t.Context(), kit.Owner), "bypasses row level security")

	_, err := db.Open(t.Context(), kit.Owner.Config().ConnString(), 1)
	require.ErrorContains(t, err, "bypasses row level security")
}

// newRole makes a role that owns nothing, as the owner of the test database. It exists only inside the
// transaction, which rolls back at the end, also after a failure, so the shared server never keeps it.
func newRole(t *testing.T, tx pgx.Tx, attributes string) string {
	t.Helper()
	role := pgx.Identifier{"hris_core_test_" + strings.ReplaceAll(uuid.New().String(), "-", "")}.Sanitize()
	_, err := tx.Exec(t.Context(), `CREATE ROLE `+role+` `+attributes)
	require.NoError(t, err)
	return role
}

// checkAs runs the role check as a fresh role that setup makes.
func checkAs(t *testing.T, kit *testkit.DB, setup func(t *testing.T, tx pgx.Tx) (role string)) error {
	t.Helper()
	tx, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	// An open transaction would hold its connection, and then the close of the pool would hang.
	defer func() { require.NoError(t, tx.Rollback(context.WithoutCancel(t.Context()))) }()
	role := setup(t, tx)
	_, err = tx.Exec(t.Context(), `SET LOCAL ROLE `+role)
	require.NoError(t, err)
	return db.CheckRole(t.Context(), tx)
}

// The owner of the tests also owns tables, so these cases use roles that have only the one unsafe property.
func TestARoleThatOwnsNothingIsRefusedForItsAttributes(t *testing.T) {
	kit := testkit.NewDB(t)
	attributes := func(attributes string) func(*testing.T, pgx.Tx) string {
		return func(t *testing.T, tx pgx.Tx) string { return newRole(t, tx, attributes) }
	}

	require.ErrorContains(t, checkAs(t, kit, attributes("SUPERUSER")), "bypasses row level security")
	require.ErrorContains(t, checkAs(t, kit, attributes("NOSUPERUSER BYPASSRLS")), "bypasses row level security")
	require.NoError(t, checkAs(t, kit, attributes("NOSUPERUSER NOBYPASSRLS")))
}

func TestARoleThatCanBecomeAnUnsafeRoleIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)
	// memberOf makes a harmless role that is a member of another role.
	memberOf := func(t *testing.T, tx pgx.Tx, other, options string) string {
		member := newRole(t, tx, "NOSUPERUSER NOBYPASSRLS")
		_, err := tx.Exec(t.Context(), `GRANT `+other+` TO `+member+` WITH `+options)
		require.NoError(t, err)
		return member
	}

	for _, options := range []string{"SET TRUE, INHERIT FALSE", "SET FALSE, INHERIT TRUE"} {
		require.ErrorContains(t, checkAs(t, kit, func(t *testing.T, tx pgx.Tx) string {
			return memberOf(t, tx, newRole(t, tx, "BYPASSRLS"), options)
		}), "bypasses row level security", options)

		require.ErrorContains(t, checkAs(t, kit, func(t *testing.T, tx pgx.Tx) string {
			return memberOf(t, tx, newRole(t, tx, "SUPERUSER NOBYPASSRLS"), options)
		}), "bypasses row level security", options)

		require.ErrorContains(t, checkAs(t, kit, func(t *testing.T, tx pgx.Tx) string {
			owner := newRole(t, tx, "NOBYPASSRLS")
			_, err := tx.Exec(t.Context(), `CREATE TABLE owned (id INTEGER); ALTER TABLE owned OWNER TO `+owner)
			require.NoError(t, err)
			return memberOf(t, tx, owner, options)
		}), "owns a table", options)
	}

	require.NoError(t, checkAs(t, kit, func(t *testing.T, tx pgx.Tx) string {
		return memberOf(t, tx, newRole(t, tx, "NOBYPASSRLS"), "SET TRUE")
	}))
}

func TestARoleThatOwnsATableIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `CREATE TABLE owned (id INTEGER); ALTER TABLE owned OWNER TO hris_app`)
	require.NoError(t, err)

	require.ErrorContains(t, db.CheckRole(t.Context(), kit.App), "owns a table")
}

func TestAnUnreadableURLDoesNotEchoItsPassword(t *testing.T) {
	_, err := db.Open(t.Context(), "postgres://someone:zqsecret@localhost:notaport/db", 1)

	require.Error(t, err)
	require.NotContains(t, err.Error(), "zqsecret")
}

func TestThePoolLimitsAreInOrder(t *testing.T) {
	kit := testkit.NewDB(t)
	show := func(ctx context.Context, tx pgx.Tx, name string) (value string) {
		require.NoError(t, tx.QueryRow(ctx, `SELECT current_setting($1)`, name).Scan(&value))
		return value
	}

	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		require.Equal(t, "10s", show(ctx, tx, "statement_timeout"))
		require.Equal(t, "15s", show(ctx, tx, "idle_in_transaction_session_timeout"))
		return nil
	}))
	require.NoError(t, db.ListRead(t.Context(), kit.App, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) error {
		require.Equal(t, "5s", show(ctx, tx, "statement_timeout"))
		return nil
	}))
}

func TestCompanySeesOnlyItsRowsAndDoesNotStayOnTheConnection(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	company, other, account := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	addNote(t, kit, company, account)
	addNote(t, kit, other, account)
	pool := singleConnection(t, kit)

	require.NoError(t, db.InCompany(t.Context(), pool, company, func(ctx context.Context, tx pgx.Tx) error {
		set, setAccount := settings(ctx, t, tx)
		require.Equal(t, company.String(), set)
		require.Empty(t, setAccount)
		require.Equal(t, 1, countNotes(ctx, t, tx))
		return nil
	}))
	require.NoError(t, db.InTx(t.Context(), pool, func(ctx context.Context, tx pgx.Tx) error {
		set, setAccount := settings(ctx, t, tx)
		require.Empty(t, set)
		require.Empty(t, setAccount)
		require.Zero(t, countNotes(ctx, t, tx))
		return nil
	}))
}

func TestAccountSeesOnlyItsRowsAndCannotWrite(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	account, stranger := uuid.NewV7(), uuid.NewV7()
	addNote(t, kit, uuid.NewV7(), account)
	addNote(t, kit, uuid.NewV7(), account)
	addNote(t, kit, uuid.NewV7(), stranger)
	pool := singleConnection(t, kit)

	require.NoError(t, db.InAccount(t.Context(), pool, account, func(ctx context.Context, tx pgx.Tx) error {
		company, set := settings(ctx, t, tx)
		require.Empty(t, company)
		require.Equal(t, account.String(), set)
		require.Equal(t, 2, countNotes(ctx, t, tx))
		return nil
	}))

	err := db.InAccount(t.Context(), pool, account, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `CREATE TEMPORARY TABLE probe (id INTEGER)`)
		return err
	})
	require.ErrorContains(t, err, "read-only transaction")

	require.NoError(t, db.InTx(t.Context(), pool, func(ctx context.Context, tx pgx.Tx) error {
		_, set := settings(ctx, t, tx)
		require.Empty(t, set, "the Account stayed on the pooled connection")
		return nil
	}))
}

func TestAccountThenCompanyNeverSetsBoth(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	company, account := uuid.NewV7(), uuid.NewV7()
	addNote(t, kit, company, account)
	addNote(t, kit, uuid.NewV7(), account)
	addNote(t, kit, company, uuid.NewV7())

	var steps []string
	err := db.InAccountThenCompany(t.Context(), kit.App, db.Target{AccountID: account, CompanyID: company},
		func(ctx context.Context, tx pgx.Tx) error {
			steps = append(steps, "account")
			set, setAccount := settings(ctx, t, tx)
			require.Empty(t, set)
			require.Equal(t, account.String(), setAccount)
			require.Equal(t, 2, countNotes(ctx, t, tx), "the roles of the target in every Company")
			return nil
		},
		func(ctx context.Context, tx pgx.Tx) error {
			steps = append(steps, "company")
			set, setAccount := settings(ctx, t, tx)
			require.Equal(t, company.String(), set)
			require.Empty(t, setAccount)
			require.Equal(t, 2, countNotes(ctx, t, tx), "the rows of the Company")
			_, err := tx.Exec(ctx, `INSERT INTO notes (id, company_id, account_id) VALUES ($1, $2, $3)`,
				uuid.NewV7(), company, account)
			return err
		})

	require.NoError(t, err)
	require.Equal(t, []string{"account", "company"}, steps)
	require.Equal(t, 4, kit.Count(t, `SELECT count(*) FROM notes`))
}

func TestAccountThenCompanyIsOneTransaction(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)
	target := db.Target{AccountID: uuid.NewV7(), CompanyID: uuid.NewV7()}
	var first, second string
	txID := func(into *string) func(context.Context, pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT pg_current_xact_id()::text`).Scan(into)
		}
	}

	require.NoError(t, db.InAccountThenCompany(t.Context(), kit.App, target, txID(&first), txID(&second)))
	require.Equal(t, first, second)

	err := db.InAccountThenCompany(t.Context(), kit.App, target,
		func(context.Context, pgx.Tx) error { return apierror.NotFound("Akun tidak ditemukan.") },
		func(context.Context, pgx.Tx) error {
			t.Fatal("the second part ran after a refusal")
			return nil
		})
	require.Equal(t, apierror.NotFound("Akun tidak ditemukan."), err)
}

func TestAccountThenCompanyWithoutACompanySetsNone(t *testing.T) {
	kit := testkit.NewDB(t)

	require.NoError(t, db.InAccountThenCompany(t.Context(), kit.App, db.Target{AccountID: uuid.NewV7()},
		func(context.Context, pgx.Tx) error { return nil },
		func(ctx context.Context, tx pgx.Tx) error {
			company, account := settings(ctx, t, tx)
			require.Empty(t, company)
			require.Empty(t, account)
			return nil
		}))
}

func TestListReadIsReadOnlyAndASlowStatementIsATimeout(t *testing.T) {
	kit := testkit.NewDB(t)
	newNotes(t, kit)

	err := db.ListRead(t.Context(), kit.App, uuid.NewV7(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM notes`)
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

func TestAUniqueViolationIsFoundByItsName(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `
		CREATE TABLE codes (code TEXT CONSTRAINT codes_code_uq UNIQUE); GRANT INSERT ON codes TO hris_app`)
	require.NoError(t, err)
	insert := func() error {
		return db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO codes VALUES ('A')`)
			return err
		})
	}
	require.NoError(t, insert())

	err = insert()

	require.True(t, db.IsConstraint(err, "codes_code_uq"), err)
	require.False(t, db.IsConstraint(err, "other_uq"))
}
