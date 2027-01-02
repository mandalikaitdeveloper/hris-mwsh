package migrations_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// grants are the rights of hris_app on a table: the table-wide ones, then the columns that it may update and the ones
// that it may insert.
type grants struct {
	table   string
	columns string
	inserts string
}

// Each entry is an operation of flow.md. A right that is missing here (DELETE of an Account, UPDATE of is_system)
// is a rule of the data model.
var wanted = map[string]grants{
	"companies": {
		table: "SELECT INSERT", columns: "address code email logo_key name phone status updated_at version",
	},
	"group_profile":           {table: "SELECT INSERT", columns: "name updated_at version"},
	"file_uploads":            {table: "SELECT INSERT DELETE", columns: "completed_at updated_at"},
	"employees":               {table: "SELECT INSERT", columns: "erased_at name number phone updated_at version"},
	"employee_number_formats": {table: "SELECT INSERT", columns: "digits prefix updated_at version"},
	"employee_periods":        {table: "SELECT INSERT", columns: "end_reason ends_at last_day start_date starts_at updated_at"},
	"employee_terms": {
		table: "SELECT INSERT",
		columns: "end_date extends_id kind probation_end_date registered_on registration_number updated_at valid_from valid_to " +
			"vendor_name",
	},
	"employee_roles":     {table: "SELECT INSERT DELETE", columns: "ends_at role_id starts_at updated_at valid_from valid_to"},
	"employee_locations": {table: "SELECT INSERT DELETE", columns: "is_main location_id updated_at valid_from valid_to"},
	"employee_personal": {
		table: "SELECT INSERT DELETE",
		columns: "address birth_date birth_place citizenship contact_name contact_phone contact_relation marital_status " +
			"religion sex updated_at",
	},
	"employee_ptkp":          {table: "SELECT INSERT DELETE", columns: "status updated_at"},
	"employee_identities":    {table: "SELECT INSERT DELETE", columns: "digest sealed_number updated_at"},
	"held_company_roles":     {table: "SELECT"}, // a view
	"banks":                  {table: "SELECT"},
	"employee_bank_accounts": {table: "SELECT INSERT DELETE", columns: "bank_code digest holder_name sealed_number updated_at"},
	"bank_account_changes":   {table: "SELECT INSERT DELETE", columns: "decided_at decided_by decision_reason status updated_at"},
	"employee_transfers":     {table: "SELECT INSERT", columns: "status updated_at"},
	"accounts": {
		table: "SELECT", columns: "closes_at display_name email password_hash status updated_at version",
		inserts: "display_name email id username",
	},
	"account_employees": {table: "SELECT INSERT DELETE"},
	"divisions":         {table: "SELECT INSERT DELETE", columns: "name parent_id updated_at version"},
	"positions":         {table: "SELECT INSERT DELETE", columns: "name rank updated_at version"},
	"locations": {
		table: "SELECT INSERT DELETE",
		columns: "address code district_code kind latitude longitude name phone postal_code radius_m status time_zone " +
			"updated_at version village_code",
	},
	"provinces":             {table: "SELECT"},
	"regencies":             {table: "SELECT"},
	"districts":             {table: "SELECT"},
	"villages":              {table: "SELECT"},
	"company_roles":         {table: "SELECT INSERT DELETE", columns: "updated_at version"},
	"company_role_keys":     {table: "SELECT INSERT DELETE"},
	"account_company_roles": {table: "SELECT INSERT DELETE", columns: "role_id updated_at"},
	"group_roles":           {table: "SELECT DELETE", columns: "name updated_at version", inserts: "id name"},
	"group_role_keys":       {table: "SELECT INSERT DELETE"},
	"account_group_roles":   {table: "SELECT INSERT DELETE", columns: "role_id updated_at"},
	"sessions":              {table: "SELECT INSERT DELETE", columns: "last_seen_at revoked_at updated_at"},
	"sign_in_challenges":    {table: "SELECT INSERT DELETE", columns: "attempts updated_at used_at"},
	"second_factors":        {table: "SELECT INSERT DELETE", columns: "confirmed_at last_step secret updated_at"},
	"recovery_codes":        {table: "SELECT INSERT DELETE"},
	"trusted_devices":       {table: "SELECT INSERT DELETE", columns: "last_used_at updated_at"},
	"access_links":          {table: "SELECT INSERT DELETE", columns: "updated_at used_at voided_at"},
	"handoff_keys":          {table: "SELECT INSERT DELETE", columns: "updated_at used_at"},
	// No UPDATE of company_id, or a Company could take a shared Jam Kerja over (ADR 0032).
	"work_hours":          {table: "SELECT INSERT DELETE", columns: "name status updated_at version"},
	"work_hours_versions": {table: "SELECT INSERT DELETE", columns: "updated_at valid_to"},
	"work_hours_days":     {table: "SELECT INSERT DELETE", columns: "updated_at"},
	"work_shifts":         {table: "SELECT INSERT DELETE", columns: "code name status updated_at"},
	"work_shift_versions": {table: "SELECT INSERT DELETE", columns: "updated_at valid_to"},
	"work_hours_defaults": {table: "SELECT INSERT DELETE", columns: "updated_at valid_to version work_hours_id"},
	"schedule_days": {
		table: "SELECT INSERT DELETE", columns: "break_minutes end_time ends_next_day place shift_id start_time updated_at value version",
	},
	"schedule_day_changes":   {table: "SELECT INSERT DELETE"}, // DELETE for the erasure only
	"schedule_proposals":     {table: "SELECT INSERT DELETE", columns: "decided_at decided_by decision_reason status updated_at"},
	"schedule_proposal_days": {table: "SELECT INSERT"},
	"location_opening_hours": {table: "SELECT INSERT DELETE", columns: "closes_at closes_next_day opens_at updated_at version"},
	"schedule_settings":      {table: "SELECT INSERT", columns: "rest_hours updated_at version"},
	"holidays":               {table: "SELECT INSERT DELETE", columns: "active edited_at holiday_date name source_date updated_at version"},
	"holiday_changes":        {table: "SELECT INSERT", columns: "decided_at decided_by new_date status updated_at"},
	"holiday_syncs":          {table: "SELECT INSERT DELETE", columns: "added_count ended_at failure outcome updated_at waiting_count"},
	"company_holidays":       {table: "SELECT INSERT DELETE", columns: "decision holiday_date name updated_at version"},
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
				   AND has_column_privilege('hris_app', attrelid, attnum, 'UPDATE')),
				(SELECT CASE WHEN has_table_privilege('hris_app', $1::regclass, 'INSERT') THEN ''
				        ELSE coalesce(string_agg(attname, ' ' ORDER BY attname), '') END
				 FROM pg_attribute
				 WHERE attrelid = $1::regclass AND attnum > 0 AND NOT attisdropped
				   AND has_column_privilege('hris_app', attrelid, attnum, 'INSERT'))`,
			table).Scan(&got.table, &got.columns, &got.inserts))
		assert.Equal(t, want, got, table)
	}
}

// The lock order of the module needs SELECT ... FOR UPDATE of a role and an Account; the rest that nobody may do stays refused.
func TestTheApplicationLocksTheSystemRoleAndAnAccountButCannotChangeWhatTheyProtect(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	system := systemRole(t, kit)

	require.NoError(t, pgx.BeginFunc(t.Context(), kit.App, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT id FROM group_roles WHERE id = $1 FOR UPDATE`, system); err != nil {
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
		`UPDATE group_roles SET first_held_at = now() WHERE is_system`,
		`UPDATE group_roles SET is_system = false WHERE is_system`,
		`INSERT INTO group_roles (id, name, is_system) VALUES (gen_random_uuid(), 'Kedua', true)`,
		`INSERT INTO accounts (id, username, display_name, password_hash) VALUES (gen_random_uuid(), 'zzz', 'Z', 'x')`,
		`DELETE FROM group_profile`,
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

// S09. ADR 0032 names five tables with shared rows, and no other table may follow without an own decision. An audit entry
// of the Group has no Company.
func TestOnlyTheSharedTablesCanHaveNoCompany(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Equal(t, []string{
		"audit_logs", "work_hours", "work_hours_days", "work_hours_versions", "work_shift_versions", "work_shifts",
	}, names(t, kit, `
		SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p')
		  AND a.attname = 'company_id' AND NOT a.attisdropped AND NOT a.attnotnull ORDER BY 1`))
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
	provider := newProvider(t, kit)

	_, err := provider.DownTo(context.WithoutCancel(t.Context()), 0)
	require.NoError(t, err)
	require.Empty(t, names(t, kit, tables))
	require.Empty(t, names(t, kit, objects), "no type and no function stays behind")

	_, err = provider.Up(t.Context())
	require.NoError(t, err)
	require.Equal(t, before, names(t, kit, tables))
}
