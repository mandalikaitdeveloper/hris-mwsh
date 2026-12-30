package migrations_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

func TestAnAccountBelongsToOneEmployeeAndAnEmployeeToOneAccount(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	sari, budi := newEmployee(t, kit, ptA, "0007"), newEmployee(t, kit, ptA, "0008")
	other := newEmployee(t, kit, ptB, "0001")
	first, second := newAccount(t, kit, "sri"), newAccount(t, kit, "bds")
	const bind = `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`
	must(t, kit, bind, first, ptA, sari)

	// AC2
	requireViolation(t, run(t, kit, bind, first, ptA, budi), "account_employees_pk")
	requireViolation(t, run(t, kit, bind, second, ptA, sari), "account_employees_company_id_employee_id_uq")
	// The pair of Company and Employee must be true.
	requireViolation(t, run(t, kit, bind, second, ptA, other), "account_employees_company_id_employee_id_fk")
}

func TestAUsernameIsThreeSmallLettersAndUnique(t *testing.T) {
	kit := testkit.NewDB(t)
	newAccount(t, kit, "bds")
	const insert = `INSERT INTO accounts (id, username) VALUES ($1, $2)`

	// AC3, AC27
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "bds"), "accounts_username_uq")
	for _, name := range []string{"BDS", "bd1", "bdss", "b s", "bd", ""} {
		requireViolation(t, run(t, kit, insert, uuid.NewV7(), name), "accounts_username_ck")
	}
}

func TestAnEmailIsUniqueAndStoredInSmallLetters(t *testing.T) {
	kit := testkit.NewDB(t)
	const insert = `INSERT INTO accounts (id, username, email) VALUES ($1, $2, $3)`
	must(t, kit, insert, uuid.NewV7(), "sri", "sari@contoh.id")
	must(t, kit, insert, uuid.NewV7(), "aaa", nil)
	must(t, kit, insert, uuid.NewV7(), "bbb", nil) // the email is optional

	// AC36
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "ccc", "sari@contoh.id"), "accounts_email_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "ccc", "SARI@contoh.id"), "accounts_email_ck")
}

func TestAnAccountHasOneRolePerCompanyAndOneGroupRole(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	account := newAccount(t, kit, "sri")
	staff, lead := newRole(t, kit, "company", "Staf HR"), newRole(t, kit, "company", "Kepala HR")
	setup, audit := newRole(t, kit, "group", "Pengaturan"), newRole(t, kit, "group", "Audit")
	const company = `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`
	const group = `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`
	must(t, kit, company, ptA, account, staff)
	must(t, kit, company, ptB, account, staff) // one role in each Company
	must(t, kit, group, account, setup)

	// BR11
	requireViolation(t, run(t, kit, company, ptA, account, lead), "account_company_roles_pk")
	requireViolation(t, run(t, kit, group, account, audit), "account_group_roles_pk")

	// A role of the other scope.
	second := newAccount(t, kit, "bds")
	requireViolation(t, run(t, kit, company, ptA, second, setup), "account_company_roles_role_id_scope_fk")
	requireViolation(t, run(t, kit, group, second, staff), "account_group_roles_role_id_scope_fk")
	requireViolation(t, run(t, kit, `INSERT INTO account_company_roles (company_id, account_id, role_id, scope)
		VALUES ($1, $2, $3, 'group')`, ptA, second, setup), "account_company_roles_scope_ck")
	requireViolation(t, run(t, kit, `INSERT INTO account_group_roles (account_id, role_id, scope)
		VALUES ($1, $2, 'company')`, second, staff), "account_group_roles_scope_ck")
}

func TestARoleNameIsUniquePerScopeAndOnlyOneRoleIsTheSystemRole(t *testing.T) {
	kit := testkit.NewDB(t)
	newRole(t, kit, "company", "Staf HR")
	newRole(t, kit, "group", "Staf HR")
	const insert = `INSERT INTO roles (id, scope, name, is_system) VALUES ($1, $2, $3, $4)`

	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "company", "Staf HR", false), "roles_scope_name_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "group", "Kedua", true), "roles_is_system_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "company", "Kedua", true), "roles_is_system_scope_ck")

	var name, scope string
	var heldAt *string
	require.NoError(t, kit.Owner.QueryRow(t.Context(),
		`SELECT name, scope, first_held_at::text FROM roles WHERE is_system`).Scan(&name, &scope, &heldAt))
	assert.Equal(t, "Administrator Sistem", name)
	assert.Equal(t, "group", scope)
	assert.Nil(t, heldAt)
}

// AC38: the database refuses every change of the system role but the one that cmd/bootstrap makes.
func TestTheSystemRoleCannotBeChangedDeletedOrGivenKeys(t *testing.T) {
	kit := testkit.NewDB(t)
	system, normal := systemRole(t, kit), newRole(t, kit, "group", "Audit")
	must(t, kit, `INSERT INTO role_keys (role_id, key) VALUES ($1, 'account:access')`, normal)

	refused := map[string]string{
		"rename":                  `UPDATE roles SET name = 'Lain' WHERE id = $1`,
		"scope":                   `UPDATE roles SET scope = 'company', is_system = false WHERE id = $1`,
		"not system":              `UPDATE roles SET is_system = false WHERE id = $1`,
		"only updated_at":         `UPDATE roles SET updated_at = now() WHERE id = $1`,
		"held with another field": `UPDATE roles SET first_held_at = now(), name = 'Lain' WHERE id = $1`,
		"delete":                  `DELETE FROM roles WHERE id = $1`,
	}
	for name, statement := range refused {
		t.Run(name, func(t *testing.T) {
			requireViolation(t, run(t, kit, statement, system), "roles_system_protected")
		})
	}
	requireViolation(t, run(t, kit, `INSERT INTO role_keys (role_id, key) VALUES ($1, 'account:access')`, system),
		"role_keys_system_protected")
	requireViolation(t, run(t, kit, `UPDATE role_keys SET role_id = $1 WHERE role_id = $2`, system, normal),
		"role_keys_system_protected")

	// The one allowed change.
	must(t, kit, `UPDATE roles SET first_held_at = now(), updated_at = now() WHERE id = $1`, system)
	for _, statement := range []string{
		`UPDATE roles SET first_held_at = NULL WHERE id = $1`,
		`UPDATE roles SET first_held_at = now() + interval '1 day' WHERE id = $1`,
	} {
		requireViolation(t, run(t, kit, statement, system), "roles_system_protected")
	}

	// Another role stays free.
	must(t, kit, `UPDATE roles SET name = 'Audit Dua' WHERE id = $1`, normal)
	must(t, kit, `DELETE FROM role_keys WHERE role_id = $1`, normal)
	must(t, kit, `DELETE FROM roles WHERE id = $1`, normal)
}

func TestAnAccountHasOneOpenLink(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	const insert = `INSERT INTO access_links (id, account_id, token_hash, purpose, expires_at)
		VALUES ($1, $2, $3, 'activate', now() - interval '1 day')`
	first := uuid.NewV7()
	must(t, kit, insert, first, account, hash32())

	// An expired link is still open: it has to be voided first.
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), account, hash32()), "access_links_account_id_open_uq")
	requireViolation(t, run(t, kit, `UPDATE access_links SET used_at = now(), voided_at = now() WHERE id = $1`, first),
		"access_links_used_at_voided_at_ck")

	must(t, kit, `UPDATE access_links SET voided_at = now() WHERE id = $1`, first)
	second := uuid.NewV7()
	must(t, kit, insert, second, account, hash32())
	must(t, kit, `UPDATE access_links SET used_at = now() WHERE id = $1`, second)
	must(t, kit, insert, uuid.NewV7(), account, hash32())
}

func TestOnlyAnEmployeeSessionHasNoFixedEnd(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	const insert = `INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
		VALUES ($1, $2, $3, $4, now(), now() + $5::interval)`
	open := func(audience string, lifetime any) error {
		return run(t, kit, insert, uuid.NewV7(), account, audience, hash32(), lifetime)
	}

	require.NoError(t, open("employee", nil))
	require.NoError(t, open("hr", "12 hours"))
	requireViolation(t, open("hr", nil), "sessions_audience_expires_at_ck")
	requireViolation(t, open("hr", "0 hours"), "sessions_expires_at_ck")
	requireViolation(t, open("employee", "-1 hour"), "sessions_expires_at_ck")
	requireViolation(t, open("admin", "1 hour"), "sessions_audience_ck")
}

// Every table that keeps a secret stores a hash of 32 bytes, and no two rows share one.
func TestTokenTablesStoreAUniqueHashOf32Bytes(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	session := uuid.NewV7()
	must(t, kit, `INSERT INTO sessions (id, account_id, audience, token_hash, password_at) VALUES ($1, $2, 'employee', $3, now())`,
		session, account, hash32())
	inserts := map[string]func(hash []byte) error{
		"sessions": func(hash []byte) error {
			return run(t, kit, `INSERT INTO sessions (id, account_id, audience, token_hash, password_at)
				VALUES ($1, $2, 'employee', $3, now())`, uuid.NewV7(), account, hash)
		},
		"sign_in_challenges": func(hash []byte) error {
			return run(t, kit, `INSERT INTO sign_in_challenges (id, account_id, token_hash, kind, password_at, expires_at)
				VALUES ($1, $2, $3, 'code', now(), now())`, uuid.NewV7(), account, hash)
		},
		"trusted_devices": func(hash []byte) error {
			return run(t, kit, `INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
				VALUES ($1, $2, $3, 'Laptop', now() + interval '30 days')`, uuid.NewV7(), account, hash)
		},
		"access_links": func(hash []byte) error {
			// Voided, so the open-link rule does not answer first.
			return run(t, kit, `INSERT INTO access_links (id, account_id, token_hash, purpose, expires_at, voided_at)
				VALUES ($1, $2, $3, 'reset', now(), now())`, uuid.NewV7(), account, hash)
		},
		"handoff_keys": func(hash []byte) error {
			return run(t, kit, `INSERT INTO handoff_keys (id, session_id, token_hash, audience, expires_at)
				VALUES ($1, $2, $3, 'hr', now())`, uuid.NewV7(), session, hash)
		},
	}
	for table, insert := range inserts {
		t.Run(table, func(t *testing.T) {
			hash := hash32()
			require.NoError(t, insert(hash))
			requireViolation(t, insert(hash), table+"_token_hash_uq")
			requireViolation(t, insert(hash[:31]), table+"_token_hash_ck")
		})
	}
}

func TestTheSmallLimitsOfTheSignInTables(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	challenge := func(kind string, attempts int) error {
		return run(t, kit, `INSERT INTO sign_in_challenges (id, account_id, token_hash, kind, attempts, password_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, now(), now())`, uuid.NewV7(), account, hash32(), kind, attempts)
	}

	require.NoError(t, challenge("setup", 5))
	requireViolation(t, challenge("code", 6), "sign_in_challenges_attempts_ck")
	requireViolation(t, challenge("code", -1), "sign_in_challenges_attempts_ck")
	requireViolation(t, challenge("sms", 0), "sign_in_challenges_kind_ck")
	requireViolation(t, run(t, kit, `INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
		VALUES ($1, $2, $3, 'Laptop', now())`, uuid.NewV7(), account, hash32()), "trusted_devices_expires_at_ck")
	requireViolation(t, run(t, kit, `INSERT INTO recovery_codes (account_id, code_hash) VALUES ($1, $2)`, account, []byte("short")),
		"recovery_codes_code_hash_ck")
}

func TestStatusesAndEmployeeData(t *testing.T) {
	kit := testkit.NewDB(t)
	company := newCompany(t, kit, "PTA")
	newEmployee(t, kit, company, "0007")
	phone := func(number string, value any) error {
		return run(t, kit, `INSERT INTO employees (id, company_id, number, name, phone) VALUES ($1, $2, $3, 'Contoh', $4)`,
			uuid.NewV7(), company, number, value)
	}

	require.NoError(t, phone("p1", nil))
	require.NoError(t, phone("p2", "6281234567890"))
	require.NoError(t, phone("p3", "12345678"))
	require.NoError(t, phone("p4", "1"+strings.Repeat("2", 14)))
	for _, bad := range []string{"081234567890", "+6281234567890", "62 812 345", "1234567", strings.Repeat("1", 16)} {
		requireViolation(t, phone("bad", bad), "employees_phone_ck")
	}
	requireViolation(t, phone("0007", nil), "employees_company_id_number_uq")
	requireViolation(t, run(t, kit, `UPDATE employees SET status = 'gone'`), "employees_status_ck")
	requireViolation(t, run(t, kit, `UPDATE companies SET status = 'gone'`), "companies_status_ck")
	newAccount(t, kit, "sri")
	requireViolation(t, run(t, kit, `UPDATE accounts SET status = 'gone'`), "accounts_status_ck")
	requireViolation(t, run(t, kit, `INSERT INTO companies (id, code, name) VALUES ($1, 'PTA', 'Lain')`, uuid.NewV7()),
		"companies_code_uq")
}

func TestAnAuditEntryNamesACompanyThatExists(t *testing.T) {
	kit := testkit.NewDB(t)

	err := run(t, kit, `INSERT INTO audit_logs (id, company_id, action, entity_id, changed, details, request_id)
		VALUES ($1, $2, 'auth.sign_in', $1, '{}', '{}', 'r')`, uuid.NewV7(), uuid.NewV7())

	requireViolation(t, err, "audit_logs_company_id_fk")
}
