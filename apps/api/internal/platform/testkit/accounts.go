package testkit

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
)

// Session is a signed-in Account. The rows are real; only the sign-in itself is skipped.
type Session struct {
	Token     string
	AccountID uuid.UUID
	SessionID uuid.UUID
}

func (d *DB) insert(t *testing.T, sql string, args ...any) {
	t.Helper()
	_, err := d.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

// NewCompany makes an active Company.
func (d *DB) NewCompany(t *testing.T) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO companies (id, code, name) VALUES ($1, $2, $3)`, id, id.String()[24:], "PT Contoh")
	return id
}

// NewEmployee makes an Employee of the Company who works since a day long ago.
func (d *DB) NewEmployee(t *testing.T, companyID uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO employees (id, company_id, number, name) VALUES ($1, $2, $3, $4)`,
		id, companyID, id.String()[24:], "Contoh Satu")
	d.insert(t, `INSERT INTO employee_periods (id, company_id, employee_id, start_date, starts_at)
		VALUES ($1, $2, $3, '2020-01-01', '2019-12-31T17:00:00Z')`, uuid.NewV7(), companyID, id)
	return id
}

// EndEmployment ends the period of the Employee a minute ago. The Account stays as it is.
func (d *DB) EndEmployment(t *testing.T, employeeID uuid.UUID) {
	t.Helper()
	d.insert(t, `UPDATE employee_periods SET last_day = '2020-01-31', end_reason = 'resigned', ends_at = now() - interval '1 minute'
		WHERE employee_id = $1`, employeeID)
}

// NewAccount makes an active Account without a password. The username counts up, so it is unique in the database.
func (d *DB) NewAccount(t *testing.T) uuid.UUID {
	t.Helper()
	n := d.accounts.Add(1) - 1
	username := []byte{byte('a' + n/676%26), byte('a' + n/26%26), byte('a' + n%26)}
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO accounts (id, username, display_name) VALUES ($1, $2, $3)`, id, string(username), "Contoh "+string(username))
	return id
}

// NewDivision makes a Division of the Company without a parent. Its name is unique.
func (d *DB) NewDivision(t *testing.T, companyID uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO divisions (id, company_id, name) VALUES ($1, $2, $3)`, id, companyID, "Divisi "+id.String())
	return id
}

// NewPosition makes a Position at the end of the ranked list. Its name is unique.
func (d *DB) NewPosition(t *testing.T) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	// The table lock keeps two parallel tests from taking one rank.
	require.NoError(t, pgx.BeginFunc(t.Context(), d.Owner, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `LOCK TABLE positions IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(), `
			INSERT INTO positions (id, name, rank) SELECT $1, $2, coalesce(max(rank), 0) + 1 FROM positions`,
			id, "Posisi "+id.String())
		return err
	}))
	return id
}

// NewCompanyRole makes a Jabatan of the Company with the keys, which may be none, in a new Division.
func (d *DB) NewCompanyRole(t *testing.T, companyID uuid.UUID, keys ...permission.Key) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO company_roles (id, company_id, division_id, position_id) VALUES ($1, $2, $3, $4)`,
		id, companyID, d.NewDivision(t, companyID), d.NewPosition(t))
	for _, key := range keys {
		d.insert(t, `INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, $3)`, companyID, id, string(key))
	}
	return id
}

// NewGroupRole makes a Group role with the keys, which may be none.
func (d *DB) NewGroupRole(t *testing.T, keys ...permission.Key) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO group_roles (id, name) VALUES ($1, $2)`, id, "Role "+id.String())
	for _, key := range keys {
		d.insert(t, `INSERT INTO group_role_keys (role_id, key) VALUES ($1, $2)`, id, string(key))
	}
	return id
}

// GiveCompanyRole gives the Account a new Jabatan of the Company with the keys, which may be none.
func (d *DB) GiveCompanyRole(t *testing.T, accountID, companyID uuid.UUID, keys ...permission.Key) {
	t.Helper()
	d.insert(t, `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`,
		companyID, accountID, d.NewCompanyRole(t, companyID, keys...))
}

// BindEmployee makes the Account the one of the Employee.
func (d *DB) BindEmployee(t *testing.T, accountID, companyID, employeeID uuid.UUID) {
	t.Helper()
	d.insert(t, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`, accountID, companyID, employeeID)
}

// NewEmployeeRole stores a Jabatan of the Employee from a day long ago, without an end. Its rights hold now.
func (d *DB) NewEmployeeRole(t *testing.T, companyID, employeeID, roleID uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	d.insert(t, `INSERT INTO employee_roles (id, company_id, employee_id, role_id, valid_from, starts_at)
		VALUES ($1, $2, $3, $4, '2020-01-01', '2019-12-31T17:00:00Z')`, id, companyID, employeeID, roleID)
	return id
}

// GiveGroupRole gives the Account a new Group role with the keys.
func (d *DB) GiveGroupRole(t *testing.T, accountID uuid.UUID, keys ...permission.Key) {
	t.Helper()
	d.insert(t, `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, accountID, d.NewGroupRole(t, keys...))
}

// openSession stores a session of the audience. The HR app has a fixed end, the employee app none (BR7).
func (d *DB) openSession(t *testing.T, accountID uuid.UUID, audience string) Session {
	t.Helper()
	raw := make([]byte, 32)
	_, _ = rand.Read(raw) // never fails
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	id := uuid.NewV7()
	d.insert(t, `
		INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
		VALUES ($1, $2, $3, $4, now(), CASE WHEN $3 = 'hr' THEN now() + interval '12 hours' END)`,
		id, accountID, audience, hash[:])
	return Session{Token: token, AccountID: accountID, SessionID: id}
}

// HR opens a session of an Account that holds a Jabatan with the keys in the Company. Without keys the session is one
// that lost its rights: no sign-in opens it (BR12 of organization).
func (a *App) HR(t *testing.T, companyID uuid.UUID, keys ...permission.Key) Session {
	t.Helper()
	accountID := a.NewAccount(t)
	a.GiveCompanyRole(t, accountID, companyID, keys...)
	return a.openSession(t, accountID, "hr")
}

// HRAs opens a session of the HR app for an Account that the test made.
func (a *App) HRAs(t *testing.T, accountID uuid.UUID) Session {
	t.Helper()
	return a.openSession(t, accountID, "hr")
}

// Group signs in to the HR app an Account that holds only a Group role with the keys.
func (a *App) Group(t *testing.T, keys ...permission.Key) Session {
	t.Helper()
	accountID := a.NewAccount(t)
	a.GiveGroupRole(t, accountID, keys...)
	return a.openSession(t, accountID, "hr")
}

// System signs in to the HR app an Account that holds the system role (BR26).
func (a *App) System(t *testing.T) Session {
	t.Helper()
	accountID := a.NewAccount(t)
	a.insert(t, `INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM group_roles WHERE is_system`, accountID)
	return a.openSession(t, accountID, "hr")
}

// Employee signs in to the employee app an Account that is bound to the Employee of the Company.
func (a *App) Employee(t *testing.T, companyID, employeeID uuid.UUID) Session {
	t.Helper()
	accountID := a.NewAccount(t)
	a.BindEmployee(t, accountID, companyID, employeeID)
	return a.openSession(t, accountID, "employee")
}
