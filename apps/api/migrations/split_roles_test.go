package migrations_test

import (
	"context"
	"database/sql"
	"testing"
	"uuid"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
	"hris/api/migrations"
)

// The last migration of the released sign-in, before the roles split (ADR 0025).
const beforeTheSplit = 20261231040005

func newProvider(t *testing.T, kit *testkit.DB) *goose.Provider {
	t.Helper()
	conn, err := sql.Open("pgx", kit.Owner.Config().ConnString())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files)
	require.NoError(t, err)
	return provider
}

// groupState is every fact about the Group roles that both forms of the tables hold.
func groupState(t *testing.T, kit *testkit.DB, roles, keys string) []string {
	t.Helper()
	return names(t, kit, `
		SELECT concat_ws('|', 'role', r.id, r.name, r.is_system, r.first_held_at, r.created_at) FROM `+roles+` r
		UNION ALL SELECT concat_ws('|', 'key', k.role_id, k.key, k.created_at) FROM `+keys+` k
		UNION ALL SELECT concat_ws('|', 'holder', h.account_id, h.role_id, h.created_at) FROM account_group_roles h
		ORDER BY 1`)
}

// D01: the split keeps the Group roles, the system role with first_held_at, their keys, and their holders, up and
// down. The Company roles go.
func TestTheSplitOfTheRolesKeepsTheGroupRolesAndTheirHolders(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	_, err := provider.DownTo(context.WithoutCancel(t.Context()), beforeTheSplit)
	require.NoError(t, err)

	company := newCompany(t, kit, "PTA")
	rudi, dewi, sari := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	const account = `INSERT INTO accounts (id, username, display_name) VALUES ($1, $2, $3)`
	must(t, kit, account, rudi, "ruh", "Rudi Hartono")
	must(t, kit, account, dewi, "dea", nil) // the old form allowed no name
	must(t, kit, account, sari, "saw", "Sari")
	setup, staff := uuid.NewV7(), uuid.NewV7()
	const role = `INSERT INTO roles (id, scope, name) VALUES ($1, $2, $3)`
	must(t, kit, role, setup, "group", "HR Pusat")
	must(t, kit, role, staff, "company", "Staf HR")
	must(t, kit, `INSERT INTO role_keys (role_id, key) VALUES ($1, 'account_setup:access'), ($2, 'account:access')`, setup, staff)
	must(t, kit, `UPDATE roles SET first_held_at = now() - interval '3 days', updated_at = now() WHERE is_system`)
	must(t, kit, `INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM roles WHERE is_system`, rudi)
	must(t, kit, `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, dewi, setup)
	must(t, kit, `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, company, sari, staff)
	const oldRoles, oldKeys = `(SELECT * FROM roles WHERE scope = 'group')`,
		`(SELECT k.* FROM role_keys k JOIN roles g ON g.id = k.role_id AND g.scope = 'group')`
	before := groupState(t, kit, oldRoles, oldKeys)
	require.Len(t, before, 5, "two roles, one key, two holders")

	_, err = provider.Up(t.Context())
	require.NoError(t, err)

	require.Equal(t, before, groupState(t, kit, "group_roles", "group_role_keys"))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM group_roles WHERE is_system AND first_held_at < now() - interval '2 days'`))
	require.Zero(t, kit.Count(t, `SELECT (SELECT count(*) FROM company_roles) + (SELECT count(*) FROM account_company_roles)`))
	require.Equal(t, []string{"Rudi Hartono", "Sari", "dea"}, names(t, kit, `SELECT display_name FROM accounts ORDER BY display_name COLLATE "C"`))
	// The protection holds for the copied row too.
	requireViolation(t, run(t, kit, `UPDATE group_roles SET name = 'Lain' WHERE is_system`), "group_roles_system_protected")

	_, err = provider.DownTo(context.WithoutCancel(t.Context()), beforeTheSplit)
	require.NoError(t, err)

	require.Equal(t, before, groupState(t, kit, oldRoles, oldKeys))
	requireViolation(t, run(t, kit, `UPDATE roles SET name = 'Lain' WHERE is_system`), "roles_system_protected")
	requireViolation(t, run(t, kit, `INSERT INTO role_keys (role_id, key) SELECT id, 'x:read' FROM roles WHERE is_system`),
		"role_keys_system_protected")
}

// catalog describes the columns, constraints, indexes, policies, triggers, and grants of every table but the one of goose.
func catalog(t *testing.T, kit *testkit.DB) []string {
	t.Helper()
	return names(t, kit, `
		WITH tables AS (
			SELECT oid, relname FROM pg_class
			WHERE relnamespace = 'public'::regnamespace AND relkind = 'r' AND relname <> 'goose_db_version')
		SELECT concat_ws(' ', 'column', t.relname, a.attname, format_type(a.atttypid, a.atttypmod), a.attnotnull,
			pg_get_expr(d.adbin, d.adrelid),
			CASE WHEN has_column_privilege('hris_app', t.oid, a.attnum, 'INSERT') THEN 'insert' END,
			CASE WHEN has_column_privilege('hris_app', t.oid, a.attnum, 'UPDATE') THEN 'update' END,
			CASE WHEN has_table_privilege('hris_app', t.oid, 'DELETE') THEN 'delete' END)
		FROM tables t JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum > 0 AND NOT a.attisdropped
		LEFT JOIN pg_attrdef d ON d.adrelid = t.oid AND d.adnum = a.attnum
		UNION ALL SELECT concat_ws(' ', 'constraint', t.relname, c.conname, pg_get_constraintdef(c.oid))
		FROM tables t JOIN pg_constraint c ON c.conrelid = t.oid
		UNION ALL SELECT pg_get_indexdef(i.indexrelid) FROM tables t JOIN pg_index i ON i.indrelid = t.oid
		UNION ALL SELECT concat_ws(' ', 'policy', t.relname, p.polname, p.polcmd, pg_get_expr(p.polqual, p.polrelid))
		FROM tables t JOIN pg_policy p ON p.polrelid = t.oid
		UNION ALL SELECT pg_get_triggerdef(g.oid) FROM tables t JOIN pg_trigger g ON g.tgrelid = t.oid AND NOT g.tgisinternal
		ORDER BY 1`)
}

// D01: the way down leaves exactly the tables that the released migrations made, and a second up the new ones.
func TestTheWayDownOfTheSplitGivesTheOldTablesBack(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	ctx := context.WithoutCancel(t.Context())
	latest := catalog(t, kit)
	_, err := provider.DownTo(ctx, beforeTheSplit)
	require.NoError(t, err)
	afterDown := catalog(t, kit)
	_, err = provider.DownTo(ctx, 0)
	require.NoError(t, err)
	_, err = provider.UpTo(ctx, beforeTheSplit)
	require.NoError(t, err)

	require.Equal(t, catalog(t, kit), afterDown)

	_, err = provider.Up(ctx)
	require.NoError(t, err)
	require.Equal(t, latest, catalog(t, kit))
}
