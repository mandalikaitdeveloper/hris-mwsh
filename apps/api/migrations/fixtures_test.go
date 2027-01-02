package migrations_test

import (
	"crypto/rand"
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// Codes of PostgreSQL for the refusals that have no constraint name.
const (
	codeDenied  = "42501" // no grant, or a row that the policy refuses
	codeNotNull = "23502"
)

// must writes a fixture as the owner, which passes the policies.
func must(t *testing.T, kit *testkit.DB, sql string, args ...any) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

// run returns the error of one statement as the owner.
func run(t *testing.T, kit *testkit.DB, sql string, args ...any) error {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), sql, args...)
	return err
}

func requireViolation(t *testing.T, err error, constraint string) {
	t.Helper()
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok, "want the violation of %s, got %v", constraint, err)
	require.Equal(t, constraint, pgErr.ConstraintName, pgErr.Message)
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok, "want the code %s, got %v", code, err)
	require.Equal(t, code, pgErr.Code, pgErr.Message)
}

func hash32() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails
	return b
}

func newCompany(t *testing.T, kit *testkit.DB, code string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	must(t, kit, `INSERT INTO companies (id, code, name) VALUES ($1, $2, $2)`, id, code)
	return id
}

func newEmployee(t *testing.T, kit *testkit.DB, company uuid.UUID, number string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	must(t, kit, `INSERT INTO employees (id, company_id, number, name) VALUES ($1, $2, $3, 'Contoh')`, id, company, number)
	return id
}

func newAccount(t *testing.T, kit *testkit.DB, username string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	must(t, kit, `INSERT INTO accounts (id, username, display_name) VALUES ($1, $2, 'Contoh')`, id, username)
	return id
}

func newGroupRole(t *testing.T, kit *testkit.DB, name string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	must(t, kit, `INSERT INTO group_roles (id, name) VALUES ($1, $2)`, id, name)
	return id
}

func systemRole(t *testing.T, kit *testkit.DB) (id uuid.UUID) {
	t.Helper()
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM group_roles WHERE is_system`).Scan(&id))
	return id
}
