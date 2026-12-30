package employee_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func newCompany(t *testing.T, kit *testkit.DB, code string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO companies (id, code, name) VALUES ($1, $2, $2)`, id, code)
	require.NoError(t, err)
	return id
}

func newEmployee(t *testing.T, kit *testkit.DB, companyID uuid.UUID, name, status string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := kit.Owner.Exec(t.Context(),
		`INSERT INTO employees (id, company_id, number, name, status) VALUES ($1, $2, $3, $4, $5)`,
		id, companyID, id.String()[24:], name, status)
	require.NoError(t, err)
	return id
}

// get reads in a transaction of the Company scope. asked is the Company of the filter.
func get(t *testing.T, kit *testkit.DB, scope, asked, id uuid.UUID) (employee.Employee, error) {
	t.Helper()
	var found employee.Employee
	err := db.InCompany(t.Context(), kit.App, scope, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = employee.New().Get(ctx, tx, asked, id)
		return err
	})
	return found, err
}

func TestGetReturnsTheNameAndWhetherTheEmployeeIsActive(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := newCompany(t, kit, "A")
	active := newEmployee(t, kit, companyID, "Contoh Satu", "active")
	inactive := newEmployee(t, kit, companyID, "Contoh Dua", "inactive")

	one, err := get(t, kit, companyID, companyID, active)
	require.NoError(t, err)
	two, err := get(t, kit, companyID, companyID, inactive)
	require.NoError(t, err)

	require.Equal(t, employee.Employee{ID: active, Name: "Contoh Satu", Active: true}, one)
	require.Equal(t, employee.Employee{ID: inactive, Name: "Contoh Dua", Active: false}, two)
}

func TestGetOfAnUnknownEmployeeIsNotFound(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := newCompany(t, kit, "A")

	_, err := get(t, kit, companyID, companyID, uuid.NewV7())

	require.ErrorIs(t, err, employee.ErrNotFound)
}

func TestTheFilterHidesTheEmployeeOfAnotherCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	mine, other := newCompany(t, kit, "A"), newCompany(t, kit, "B")
	theirs := newEmployee(t, kit, other, "Contoh Tiga", "active")

	// The policy lets this row through, so only the filter can hide it (T10).
	_, err := get(t, kit, other, mine, theirs)

	require.ErrorIs(t, err, employee.ErrNotFound)
}

func TestThePolicyHidesTheEmployeeOfAnotherCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	mine, other := newCompany(t, kit, "A"), newCompany(t, kit, "B")
	theirs := newEmployee(t, kit, other, "Contoh Tiga", "active")

	// The filter lets this row through, so only the policy can hide it (T10).
	_, err := get(t, kit, mine, other, theirs)

	require.ErrorIs(t, err, employee.ErrNotFound)
}

func TestPhoneReturnsTheNumberOfTheEmployeeOfTheCompanyOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID, other := newCompany(t, kit, "A"), newCompany(t, kit, "B")
	with := newEmployee(t, kit, companyID, "Contoh Satu", "active")
	without := newEmployee(t, kit, companyID, "Contoh Dua", "active")
	_, err := kit.Owner.Exec(t.Context(), `UPDATE employees SET phone = '6281234567890' WHERE id = $1`, with)
	require.NoError(t, err)
	phone := func(scope, id uuid.UUID) (found *string, err error) {
		err = db.InCompany(t.Context(), kit.App, scope, func(ctx context.Context, tx pgx.Tx) (err error) {
			found, err = employee.New().Phone(ctx, tx, scope, id)
			return err
		})
		return found, err
	}

	number, err := phone(companyID, with)
	require.NoError(t, err)
	require.NotNil(t, number)
	require.Equal(t, "6281234567890", *number)
	none, err := phone(companyID, without)
	require.NoError(t, err)
	require.Nil(t, none)
	_, err = phone(other, with)
	require.ErrorIs(t, err, employee.ErrNotFound)
}
