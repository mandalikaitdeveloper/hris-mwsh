package migrations_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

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
	const insert = `INSERT INTO accounts (id, username, display_name) VALUES ($1, $2, 'Contoh')`

	// AC3, AC27
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "bds"), "accounts_username_uq")
	for _, name := range []string{"BDS", "bd1", "bdss", "b s", "bd", ""} {
		requireViolation(t, run(t, kit, insert, uuid.NewV7(), name), "accounts_username_ck")
	}
}

func TestAnEmailIsUniqueAndStoredInSmallLetters(t *testing.T) {
	kit := testkit.NewDB(t)
	const insert = `INSERT INTO accounts (id, username, email, display_name) VALUES ($1, $2, $3, 'Contoh')`
	must(t, kit, insert, uuid.NewV7(), "sri", "sari@contoh.id")
	must(t, kit, insert, uuid.NewV7(), "aaa", nil)
	must(t, kit, insert, uuid.NewV7(), "bbb", nil) // the email is optional

	// AC36
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "ccc", "sari@contoh.id"), "accounts_email_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "ccc", "SARI@contoh.id"), "accounts_email_ck")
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

// D01: a link of the time before the snapshot gets the empty one, so it ends when its person holds a right.
func TestALinkOfTheOldFormGetsAnEmptySnapshotOfRights(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	const beforeTheSnapshot = 20261231050005
	latest := catalog(t, kit)
	_, err := provider.DownTo(context.WithoutCancel(t.Context()), beforeTheSnapshot)
	require.NoError(t, err)
	require.NotEqual(t, latest, catalog(t, kit))
	link := uuid.NewV7()
	must(t, kit, `INSERT INTO access_links (id, account_id, token_hash, purpose, expires_at)
		VALUES ($1, $2, $3, 'activate', now() + interval '1 day')`, link, newAccount(t, kit, "sri"), hash32())

	_, err = provider.Up(t.Context())
	require.NoError(t, err)

	require.Equal(t, latest, catalog(t, kit))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM access_links WHERE id = $1 AND rights = '{}' AND voided_at IS NULL`, link))
	for _, wrong := range []string{`[]`, `"x"`, `null`} {
		requireViolation(t, run(t, kit, `UPDATE access_links SET rights = $2::jsonb WHERE id = $1`, link, wrong), "access_links_rights_ck")
	}
	// The application never changes a snapshot.
	_, err = kit.App.Exec(t.Context(), `UPDATE access_links SET rights = '{}' WHERE id = $1`, link)
	requireCode(t, err, codeDenied)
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
}

func TestAnAuditEntryNamesACompanyThatExists(t *testing.T) {
	kit := testkit.NewDB(t)

	err := run(t, kit, `INSERT INTO audit_logs (id, company_id, action, entity_id, changed, details, request_id)
		VALUES ($1, $2, 'auth.sign_in', $1, '{}', '{}', 'r')`, uuid.NewV7(), uuid.NewV7())

	requireViolation(t, err, "audit_logs_company_id_fk")
}
