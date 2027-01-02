package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func ownerURL(kit *testkit.DB) string { return kit.Owner.Config().ConnString() }

func seedWith(t *testing.T, kit *testkit.DB, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, ownerURL(kit), &out)
	return out.String(), err
}

func mustSeed(t *testing.T, kit *testkit.DB, args ...string) string {
	t.Helper()
	out, err := seedWith(t, kit, args...)
	require.NoError(t, err)
	return out
}

func execute(t *testing.T, kit *testkit.DB, sql string, args ...any) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

var tables = []string{
	"companies", "employees", "accounts", "account_employees", "divisions", "positions", "company_roles",
	"company_role_keys", "account_company_roles", "employee_periods", "employee_roles", "group_roles", "group_role_keys", "account_group_roles", "sessions", "sign_in_challenges", "second_factors", "recovery_codes", "trusted_devices",
	"access_links", "handoff_keys", "locations", "audit_logs",
}

// snapshot is every row of every table, so a test sees any change, also an updated time.
func snapshot(t *testing.T, kit *testkit.DB) map[string]string {
	t.Helper()
	all := map[string]string{}
	for _, table := range tables {
		var rows string
		require.NoError(t, kit.Owner.QueryRow(t.Context(),
			`SELECT coalesce(string_agg(r::text, E'\n' ORDER BY r::text), '') FROM `+table+` r`).Scan(&rows))
		all[table] = rows
	}
	return all
}

func TestTheSeedRefusesADatabaseThatIsNotLocal(t *testing.T) {
	for name, url := range map[string]string{
		"a remote host":              "postgres://u:rahasia@db.contoh.invalid:5432/hris_core_dev",
		"a remote host parameter":    "postgres://u:rahasia@127.0.0.1/hris_core_dev?host=db.contoh.invalid",
		"a remote fallback host":     "postgres://u:rahasia@127.0.0.1,db.contoh.invalid/hris_core_dev",
		"a private network address":  "postgres://u:rahasia@10.0.0.5/hris_core_dev",
		"a keyword and value string": "host=db.contoh.invalid user=u password=rahasia dbname=hris_core_dev",
	} {
		var out bytes.Buffer
		err := run(t.Context(), nil, url, &out)
		require.ErrorIs(t, err, errNotLocal, name)
		require.NotContains(t, err.Error(), "rahasia", name) // S04
		require.Empty(t, out.String(), name)
	}
}

func TestTheSeedTakesEveryFormOfALocalHost(t *testing.T) {
	for name, url := range map[string]string{
		"IPv4":        "postgres://u@127.0.0.1/hris_core_dev",
		"IPv6":        "postgres://u@[::1]/hris_core_dev",
		"localhost":   "postgres://u@localhost/hris_core_dev",
		"unix socket": "host=/tmp user=u dbname=hris_core_dev",
	} {
		config, err := localConfig(url)
		require.NoError(t, err, name)
		require.Equal(t, "hris_core_dev", config.ConnConfig.Database, name)
	}
}

// The environment fills an empty host, so the check reads the parsed config and not the text of the URL.
func TestTheSeedRefusesARemoteHostFromTheEnvironment(t *testing.T) {
	t.Setenv("PGHOST", "db.contoh.invalid")

	_, err := localConfig("postgres:///hris_core_dev")

	require.ErrorIs(t, err, errNotLocal)
}

func TestTheSeedRefusesANameWithoutThePrefixOfOurDatabases(t *testing.T) {
	for _, database := range []string{"hris", "hris_dev", "hris_test", "postgres", "dev_hris_core_"} {
		var out bytes.Buffer
		err := run(t.Context(), nil, "postgres://u:rahasia@127.0.0.1/"+database, &out)
		require.ErrorIs(t, err, errNotOurDatabase, database)
		require.NotContains(t, err.Error(), "rahasia", database)
		require.Empty(t, out.String(), database)
	}
}

func TestAWrongCallOfTheSeedChangesNothing(t *testing.T) {
	for name, call := range map[string]struct {
		args []string
		url  string
		want string
	}{
		"an extra argument": {args: []string{"reset-access"}, url: "postgres://127.0.0.1/hris_core_dev", want: "argumen berlebih"},
		"an unknown flag":   {args: []string{"-reset"}, url: "postgres://127.0.0.1/hris_core_dev", want: "flag provided but not defined"},
		"no database":       {want: "MIGRATE_DATABASE_URL is not set"},
		"a bad url":         {url: "postgres://u:rahasia@[", want: "MIGRATE_DATABASE_URL is not valid"},
	} {
		var out bytes.Buffer
		err := run(t.Context(), call.args, call.url, &out)
		require.ErrorContains(t, err, call.want, name)
		require.NotContains(t, err.Error(), "rahasia", name)
		require.Empty(t, out.String(), name)
	}
}

func TestTheSeedRefusesADatabaseWithDataThatItDidNotMake(t *testing.T) {
	for name, foreign := range map[string]func(t *testing.T, kit *testkit.DB){
		"an Account": func(t *testing.T, kit *testkit.DB) { kit.NewAccount(t) },
		"a Company":  func(t *testing.T, kit *testkit.DB) { kit.NewCompany(t) },
		// An Employee needs a Company, so the case uses a Company of the seed.
		"an Employee": func(t *testing.T, kit *testkit.DB) {
			mustSeed(t, kit)
			kit.NewEmployee(t, companies[0].id)
		},
	} {
		kit := testkit.NewDB(t)
		foreign(t, kit)
		before := snapshot(t, kit)

		for _, args := range [][]string{nil, {"-reset-access"}} {
			out, err := seedWith(t, kit, args...)

			require.ErrorIs(t, err, errForeignData, name)
			require.Empty(t, out, name)
			require.Equal(t, before, snapshot(t, kit), name)
		}
	}
}

func TestTheSeedWritesAllOrNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	// The name of the Group role is taken, so a late insert fails.
	execute(t, kit, `INSERT INTO group_roles (id, name) VALUES ($1, $2)`, uuid.NewV7(), groupRole.name)
	before := snapshot(t, kit)

	_, err := seedWith(t, kit)

	require.Error(t, err)
	require.Equal(t, before, snapshot(t, kit))
}

// N8: the people, their rights, and the Companies.
func TestTheSeedMakesTheInventedPeople(t *testing.T) {
	kit := testkit.NewDB(t)
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	out := mustSeed(t, kit)

	rows, err := kit.Owner.Query(t.Context(), `
		SELECT concat_ws('|', a.username, a.email, a.display_name,
			coalesce((SELECT c.code FROM account_employees e JOIN companies c ON c.id = e.company_id
				WHERE e.account_id = a.id), '-'),
			coalesce((SELECT string_agg(c.code || CASE WHEN r.employee_id IS NULL THEN '' ELSE '*' END, ',' ORDER BY c.code)
				FROM held_company_roles r JOIN companies c ON c.id = r.company_id WHERE r.account_id = a.id AND r.holds_now), '-'),
			coalesce((SELECT CASE WHEN ro.is_system THEN 'system' ELSE 'group' END FROM account_group_roles g
				JOIN group_roles ro ON ro.id = g.role_id WHERE g.account_id = a.id), '-'),
			CASE WHEN a.status = 'closed' THEN 'closed' WHEN a.password_hash IS NULL THEN 'no password' ELSE 'active' END)
		FROM accounts a ORDER BY a.username`)
	require.NoError(t, err)
	var people []string
	for rows.Next() {
		var row string
		require.NoError(t, rows.Scan(&row))
		people = append(people, row)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []string{
		"ags|agus@contoh.test|Agus Setiawan|-|SATU|-|active",    // rights for people only (AC7 of organization)
		"bus|budi@contoh.test|Budi Santoso|SATU|SATU*|-|active", // the star is the dated Jabatan of an Employee
		"dea|dewi@contoh.test|Dewi Anggraini|-|-|group|active",
		"lim|lina@contoh.test|Lina Marlina|-|SATU|-|closed",
		"map|maya@contoh.test|Maya Puspita|-|DUA|group|active", // PT Dua sees her, and only the Group changes her
		"rik|rina@contoh.test|Rina Kusuma|SATU|DUA,SATU*|-|active",
		"ruh|rudi@contoh.test|Rudi Hartono|-|-|system|active",
		"saw|sari@contoh.test|Sari Wulandari|SATU|SATU*|-|active",
		"top|tono@contoh.test|Tono Prasetyo|-|SATU|-|no password",
		"yuh|yusuf@contoh.test|Yusuf Hidayat|DUA|SATU|-|active", // an Employee elsewhere
	}, people)

	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM companies WHERE code = 'TIGA' AND status = 'inactive'`))
	require.Equal(t, 2, kit.Count(t, `SELECT count(*) FROM companies WHERE status = 'active'`))
	keysOf := func(table string, role uuid.UUID) []string {
		var keys []string
		require.NoError(t, kit.Owner.QueryRow(t.Context(),
			`SELECT array_agg(key ORDER BY key) FROM `+table+` WHERE role_id = $1`, role).Scan(&keys))
		return keys
	}
	require.Equal(t, keyNames(permission.Company), keysOf("company_role_keys", hrManagerSatu.id))
	require.Equal(t, keyNames(permission.Company), keysOf("company_role_keys", hrManagerDua.id))
	require.Empty(t, keysOf("company_role_keys", warehouseStaff.id))
	require.Equal(t, keyNames(permission.Group), keysOf("group_role_keys", groupRole.id))
	require.Equal(t, []string{"account:read", "account:write"}, keysOf("company_role_keys", hrStaffSatu.id))
	require.Equal(t, []string{"account_setup:read", "account_setup:write", "company_setup:read"}, keysOf("group_role_keys", peopleRole.id))
	require.Equal(t, 3, kit.Count(t, `SELECT count(*) FROM positions`))
	require.Equal(t, 5, kit.Count(t, `SELECT count(*) FROM divisions`))
	// BR29: the system role was held, so cmd/bootstrap refuses from now on.
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM group_roles WHERE is_system AND first_held_at IS NOT NULL`))
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM second_factors`))
	require.Positive(t, kit.Count(t, `SELECT count(*) FROM audit_logs`))

	require.GreaterOrEqual(t, utf8.RuneCountInString(firstPassword), 15)
	require.Contains(t, out, firstPassword)
	for _, person := range seedPeople {
		require.Contains(t, out, strings.ToUpper(person.username()))
		require.Contains(t, out, person.name)
	}
	// The seed never shows a hash.
	require.NotContains(t, out+logged.String(), "$argon2id")
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM audit_logs a WHERE a::text ~ 'argon2id|contoh\.test|Hartono'`)) // S28
}

func keyNames(scope permission.Scope) []string {
	var names []string
	for _, key := range permission.All(scope) {
		names = append(names, string(key))
	}
	return names
}

// A database that the seed filled before ADR 0025 lost its Company roles in the migration. The next run builds the
// structure for the people that exist, and a structure that somebody changed stays as it is.
func TestTheSeedBuildsTheStructureForPeopleThatExist(t *testing.T) {
	kit := testkit.NewDB(t)
	mustSeed(t, kit)
	want := snapshot(t, kit)
	for _, table := range []string{"account_company_roles", "employee_roles", "company_role_keys", "company_roles", "positions"} {
		execute(t, kit, `DELETE FROM `+table)
	}
	execute(t, kit, `DELETE FROM divisions WHERE parent_id IS NOT NULL`)
	execute(t, kit, `DELETE FROM divisions`)

	mustSeed(t, kit)

	require.Equal(t, 6, kit.Count(t, `SELECT count(*) FROM account_company_roles`))
	require.Equal(t, 3, kit.Count(t, `SELECT count(*) FROM employee_roles`))
	require.Equal(t, 2*len(keyNames(permission.Company))+2, kit.Count(t, `SELECT count(*) FROM company_role_keys`))
	require.Equal(t, want["accounts"], snapshot(t, kit)["accounts"])

	execute(t, kit, `DELETE FROM account_company_roles WHERE role_id = $1`, hrManagerDua.id)
	execute(t, kit, `DELETE FROM company_role_keys WHERE role_id = $1`, hrManagerDua.id)
	execute(t, kit, `DELETE FROM company_roles WHERE id = $1`, hrManagerDua.id)
	changed := snapshot(t, kit)

	mustSeed(t, kit)

	require.Equal(t, changed, snapshot(t, kit))
}

// The migration of the employment deletes each Jabatan of an Account, and an Employee of an earlier seed has no period. The
// next run gives both back, and the one after it changes nothing, also not what somebody took away since.
func TestTheSeedGivesTheEmployeesOfAnEarlierSeedTheirEmployment(t *testing.T) {
	kit := testkit.NewDB(t)
	mustSeed(t, kit)
	want := snapshot(t, kit)
	for _, table := range []string{"employee_roles", "employee_periods", "account_company_roles"} {
		execute(t, kit, `DELETE FROM `+table)
	}

	mustSeed(t, kit)

	require.Equal(t, 4, kit.Count(t, `SELECT count(*) FROM employee_periods WHERE start_date = '2026-01-05' AND last_day IS NULL`))
	require.Equal(t, 3, kit.Count(t, `SELECT count(*) FROM employee_roles`))
	require.Equal(t, 6, kit.Count(t, `SELECT count(*) FROM account_company_roles`))
	for _, table := range []string{"accounts", "employees", "company_roles", "company_role_keys", "divisions"} {
		require.Equal(t, want[table], snapshot(t, kit)[table], table)
	}

	execute(t, kit, `DELETE FROM account_company_roles WHERE company_id = $1`, companyDua.id)
	changed := snapshot(t, kit)
	mustSeed(t, kit)
	require.Equal(t, changed, snapshot(t, kit))
}

// A database of an earlier seed has fewer people. The next run adds them with their roles and changes no row that exists,
// also not a Jabatan whose rights somebody changed.
func TestTheSeedAddsThePeopleThatAnEarlierSeedDidNotKnow(t *testing.T) {
	kit := testkit.NewDB(t)
	mustSeed(t, kit)
	newcomers := []uuid.UUID{fixedID("a6"), fixedID("a7"), fixedID("a8"), fixedID("a9"), fixedID("aa")}
	for _, table := range []string{"account_company_roles", "account_group_roles", "account_employees"} {
		execute(t, kit, `DELETE FROM `+table+` WHERE account_id = ANY($1)`, newcomers)
	}
	execute(t, kit, `DELETE FROM accounts WHERE id = ANY($1)`, newcomers)
	execute(t, kit, `DELETE FROM employee_periods WHERE employee_id = $1`, fixedID("ea"))
	execute(t, kit, `DELETE FROM employees WHERE id = $1`, fixedID("ea"))
	execute(t, kit, `DELETE FROM company_role_keys WHERE role_id = $1`, hrStaffSatu.id)
	execute(t, kit, `DELETE FROM company_roles WHERE id = $1`, hrStaffSatu.id)
	execute(t, kit, `DELETE FROM group_role_keys WHERE role_id = $1`, peopleRole.id)
	execute(t, kit, `DELETE FROM group_roles WHERE id = $1`, peopleRole.id)
	// Somebody gave the Jabatan of Budi a right and renamed a Division.
	execute(t, kit, `INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, 'company:read')`, companySatu.id, warehouseStaff.id)
	execute(t, kit, `UPDATE divisions SET name = 'Logistik' WHERE id = $1`, warehouseSatu.id)
	old := snapshot(t, kit)

	mustSeed(t, kit)

	now := snapshot(t, kit)
	for _, table := range tables {
		for row := range strings.SplitSeq(old[table], "\n") {
			require.Contains(t, now[table], row, table)
		}
	}
	require.Equal(t, len(seedPeople), kit.Count(t, `SELECT count(*) FROM accounts`))
	require.Equal(t, 6, kit.Count(t, `SELECT count(*) FROM account_company_roles`))
	require.Equal(t, 3, kit.Count(t, `SELECT count(*) FROM employee_roles`))
	require.Equal(t, 2, kit.Count(t, `SELECT count(*) FROM company_role_keys WHERE role_id = $1`, hrStaffSatu.id))
	require.Equal(t, old["divisions"], now["divisions"])

	mustSeed(t, kit)
	require.Equal(t, now, snapshot(t, kit))
}

func TestEachPersonSignsInToTheAppsOfTheirRights(t *testing.T) {
	a := testkit.NewApp(t)
	mustSeed(t, a.DB)

	answer := func(path, name string) (int, string) {
		res := a.Do(t, testkit.Request{
			Method: http.MethodPost, Path: path, Body: map[string]any{"name": name, "password": firstPassword},
		})
		var body struct {
			Next string `json:"next"`
		}
		require.NoError(t, json.Unmarshal(res.Body, &body))
		return res.Status, body.Next
	}

	// The HR app: an HR person has no second factor yet, so each one sees the setup.
	for _, name := range []string{"ruh", "saw", "rik", "dea", "ags", "map"} {
		status, next := answer("/auth/hr/sign-in", name)
		require.Equal(t, http.StatusOK, status, name)
		require.Equal(t, "setup", next, name)
	}
	for _, name := range []string{"bus", "lim", "top", "yuh"} { // no right, closed, or no password
		status, _ := answer("/auth/hr/sign-in", name)
		require.Equal(t, http.StatusUnauthorized, status, name)
	}

	for _, name := range []string{"saw", "rik", "bus", "yuh"} {
		status, _ := answer("/auth/employee/sign-in", name)
		require.Equal(t, http.StatusOK, status, name)
	}
	for _, name := range []string{"ruh", "dea"} { // no Employee
		status, _ := answer("/auth/employee/sign-in", name)
		require.Equal(t, http.StatusUnauthorized, status, name)
	}
}

// changeAccess is what a person can do with the seed people while they try the screens.
func changeAccess(t *testing.T, kit *testkit.DB, account uuid.UUID) {
	t.Helper()
	// Token hashes are unique in the database, so each Account gets its own.
	hash := func(n byte) []byte { return append(slices.Repeat([]byte{n}, 16), account[:]...) }
	session := uuid.NewV7()
	execute(t, kit, `UPDATE accounts SET password_hash = 'changed', updated_at = now() WHERE id = $1`, account)
	execute(t, kit, `INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
		VALUES ($1, $2, 'hr', $3, now(), now() + interval '1 hour')`, session, account, hash(1))
	execute(t, kit, `INSERT INTO handoff_keys (id, session_id, token_hash, audience, expires_at)
		VALUES ($1, $2, $3, 'employee', now() + interval '1 minute')`, uuid.NewV7(), session, hash(2))
	execute(t, kit, `INSERT INTO sign_in_challenges (id, account_id, kind, token_hash, password_at, expires_at)
		VALUES ($1, $2, 'code', $3, now(), now() + interval '1 minute')`, uuid.NewV7(), account, hash(3))
	execute(t, kit, `INSERT INTO second_factors (account_id, secret, confirmed_at) VALUES ($1, $2, now())`,
		account, hash(4))
	execute(t, kit, `INSERT INTO recovery_codes (account_id, code_hash) VALUES ($1, $2)`, account, hash(5))
	execute(t, kit, `INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
		VALUES ($1, $2, $3, 'Ponsel', now() + interval '1 day')`, uuid.NewV7(), account, hash(6))
	execute(t, kit, `INSERT INTO access_links (id, account_id, token_hash, purpose, expires_at)
		VALUES ($1, $2, $3, 'reset', now() + interval '1 hour')`, uuid.NewV7(), account, hash(7))
}

func TestASecondRunChangesNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	first := mustSeed(t, kit)
	changeAccess(t, kit, seedPeople[1].accountID)
	before := snapshot(t, kit)

	second := mustSeed(t, kit)

	require.Equal(t, before, snapshot(t, kit))
	require.Equal(t, first, second)
}

func TestResetAccessGivesTheSeedPeopleTheFirstPasswordAndNothingElse(t *testing.T) {
	a := testkit.NewApp(t)
	mustSeed(t, a.DB)
	for _, person := range seedPeople[:2] {
		changeAccess(t, a.DB, person.accountID)
		execute(t, a.DB, `DELETE FROM handoff_keys`)
	}
	execute(t, a.DB, `INSERT INTO handoff_keys (id, session_id, token_hash, audience, expires_at)
		SELECT $1, id, $2, 'employee', now() + interval '1 minute' FROM sessions LIMIT 1`,
		uuid.NewV7(), slices.Repeat([]byte{9}, 32))
	before := snapshot(t, a.DB)

	mustSeed(t, a.DB, "-reset-access")

	after := snapshot(t, a.DB)
	for _, table := range []string{
		"sessions", "handoff_keys", "sign_in_challenges", "second_factors", "recovery_codes", "trusted_devices",
		"access_links",
	} {
		require.Empty(t, after[table], table)
	}
	for _, table := range []string{
		"companies", "employees", "account_employees", "divisions", "positions", "company_roles", "company_role_keys",
		"account_company_roles", "group_roles", "group_role_keys", "account_group_roles", "locations",
	} {
		require.Equal(t, before[table], after[table], table)
	}
	require.NotEqual(t, before["audit_logs"], after["audit_logs"])
	res := a.Do(t, testkit.Request{
		Method: http.MethodPost, Path: "/auth/employee/sign-in",
		Body: map[string]any{"name": "saw", "password": firstPassword},
	})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
}

// Each seed person can sign in with a password that BR16 accepts.
func TestThePasswordRuleAcceptsTheSeedPassword(t *testing.T) {
	for _, p := range seedPeople {
		require.True(t, auth.PasswordAccepted(firstPassword, p.username(), p.name), p.name)
	}
}
