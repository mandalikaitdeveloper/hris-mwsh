package migrations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver of goose
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
	"hris/api/migrations"
)

// grants are the rights of hris_app on a table: the table-wide ones, then the columns that it may update.
type grants struct {
	table   string
	columns string
}

// Each entry is an operation of flow.md. A right that is missing here (DELETE of an Account, UPDATE of is_system)
// is a rule of the data model.
var wanted = map[string]grants{
	"companies":             {table: "SELECT"},
	"employees":             {table: "SELECT"},
	"accounts":              {table: "SELECT", columns: "password_hash status updated_at"},
	"account_employees":     {table: "SELECT"},
	"roles":                 {table: "SELECT", columns: "updated_at"},
	"role_keys":             {table: "SELECT"},
	"account_company_roles": {table: "SELECT INSERT UPDATE DELETE"},
	"account_group_roles":   {table: "SELECT"},
	"sessions":              {table: "SELECT INSERT DELETE", columns: "last_seen_at revoked_at updated_at"},
	"sign_in_challenges":    {table: "SELECT INSERT DELETE", columns: "attempts updated_at used_at"},
	"second_factors":        {table: "SELECT INSERT DELETE", columns: "confirmed_at last_step secret updated_at"},
	"recovery_codes":        {table: "SELECT INSERT DELETE"},
	"trusted_devices":       {table: "SELECT INSERT DELETE", columns: "last_used_at updated_at"},
	"access_links":          {table: "SELECT INSERT DELETE", columns: "updated_at used_at voided_at"},
	"handoff_keys":          {table: "SELECT INSERT DELETE", columns: "updated_at used_at"},
}

func TestTheApplicationHoldsExactlyTheGrantsOfTheFlows(t *testing.T) {
	kit := testkit.NewDB(t)
	for table, want := range wanted {
		var got grants
		require.NoError(t, kit.Owner.QueryRow(t.Context(), `
			SELECT
				(SELECT coalesce(string_agg(p, ' ' ORDER BY o), '')
				 FROM unnest(ARRAY['SELECT', 'INSERT', 'UPDATE', 'DELETE', 'TRUNCATE', 'REFERENCES', 'TRIGGER'])
				      WITH ORDINALITY AS x (p, o)
				 WHERE has_table_privilege('hris_app', $1::regclass, p)),
				(SELECT CASE WHEN has_table_privilege('hris_app', $1::regclass, 'UPDATE') THEN ''
				        ELSE coalesce(string_agg(attname, ' ' ORDER BY attname), '') END
				 FROM pg_attribute
				 WHERE attrelid = $1::regclass AND attnum > 0 AND NOT attisdropped
				   AND has_column_privilege('hris_app', attrelid, attnum, 'UPDATE'))`,
			table).Scan(&got.table, &got.columns))
		assert.Equal(t, want, got, table)
	}
}

// The lock order of the module needs SELECT ... FOR UPDATE of a role and an Account; nothing else of them changes.
func TestTheApplicationLocksARoleAndAnAccountButDoesNotChangeTheRole(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	system := systemRole(t, kit)

	require.NoError(t, pgx.BeginFunc(t.Context(), kit.App, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT id FROM roles WHERE id = $1 FOR UPDATE`, system); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(), `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, account)
		return err
	}))

	app := func(statement string) error {
		_, err := kit.App.Exec(t.Context(), statement)
		return err
	}
	for _, statement := range []string{
		`UPDATE roles SET first_held_at = now() WHERE is_system`,
		`UPDATE roles SET is_system = false WHERE is_system`,
		`DELETE FROM roles`,
		`DELETE FROM accounts`,
		`DELETE FROM employees`,
		`DELETE FROM companies`,
		`UPDATE accounts SET username = 'zzz'`,
	} {
		requireCode(t, app(statement), codeDenied)
	}
}

func names(t *testing.T, kit *testkit.DB, query string) []string {
	t.Helper()
	rows, err := kit.Owner.Query(t.Context(), query)
	require.NoError(t, err)
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return found
}

// D02. A partial index does not serve a foreign key.
func TestEveryForeignKeyHasAnIndex(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Empty(t, names(t, kit, `
		SELECT con.conname FROM pg_constraint con
		WHERE con.contype = 'f' AND con.connamespace = 'public'::regnamespace AND NOT EXISTS (
			SELECT 1 FROM pg_index i
			WHERE i.indrelid = con.conrelid AND i.indpred IS NULL
			  AND (i.indkey::int2[])[0:cardinality(con.conkey) - 1] @> con.conkey)`))
}

// D16. FORCE, so the policy binds the owner of the table too.
func TestEveryCompanyTableHasAForcedPolicy(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Empty(t, names(t, kit, `
		SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p')
		  AND a.attname = 'company_id' AND NOT a.attisdropped
		  AND NOT (c.relrowsecurity AND c.relforcerowsecurity
		           AND EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid))`))
}

// D01: the down parts work, and a second up gives the same tables.
func TestTheMigrationsGoDownToNothingAndUpAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	const tables = `SELECT relname FROM pg_class
		WHERE relnamespace = 'public'::regnamespace AND relkind = 'r' AND relname <> 'goose_db_version' ORDER BY 1`
	const objects = `SELECT typname FROM pg_type WHERE typnamespace = 'public'::regnamespace AND typtype = 'e'
		UNION ALL SELECT proname FROM pg_proc WHERE pronamespace = 'public'::regnamespace ORDER BY 1`
	before := names(t, kit, tables)
	require.Contains(t, before, "handoff_keys")
	conn, err := sql.Open("pgx", kit.Owner.Config().ConnString())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files)
	require.NoError(t, err)

	_, err = provider.DownTo(context.WithoutCancel(t.Context()), 0)
	require.NoError(t, err)
	require.Empty(t, names(t, kit, tables))
	require.Empty(t, names(t, kit, objects), "no type and no function stays behind")

	_, err = provider.Up(t.Context())
	require.NoError(t, err)
	require.Equal(t, before, names(t, kit, tables))
}
