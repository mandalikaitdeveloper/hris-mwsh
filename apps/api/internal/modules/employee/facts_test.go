package employee_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// facts reads in a transaction of the Company scope. asked is the Company of the filter.
func facts(t *testing.T, kit *testkit.DB, scope, asked, id uuid.UUID) (found auth.EmployeeFacts, err error) {
	t.Helper()
	err = db.InCompany(t.Context(), kit.App, scope, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = employee.FactsOf(ctx, tx, asked, id)
		return err
	})
	return found, err
}

func change(t *testing.T, kit *testkit.DB, sql string, args ...any) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

func TestTheFactsHoldTheNameThePhoneAndWhetherTheEmployeeWorksNow(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := kit.NewCompany(t)
	with, without := kit.NewEmployee(t, companyID), kit.NewEmployee(t, companyID)
	change(t, kit, `UPDATE employees SET name = 'Contoh Dua', phone = '6281234567890' WHERE id = $1`, with)
	phone := "6281234567890"

	one, err := facts(t, kit, companyID, companyID, with)
	require.NoError(t, err)
	require.Equal(t, auth.EmployeeFacts{Name: "Contoh Dua", Phone: &phone, WorksNow: true}, one)
	two, err := facts(t, kit, companyID, companyID, without)
	require.NoError(t, err)
	require.Equal(t, auth.EmployeeFacts{Name: "Contoh Satu", WorksNow: true}, two)
}

// BR24: one of the periods must hold now. A person between two of them does not work.
func TestAnEmployeeWorksOnlyInsideAPeriod(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := kit.NewCompany(t)
	id := kit.NewEmployee(t, companyID)
	works := func() bool {
		found, err := facts(t, kit, companyID, companyID, id)
		require.NoError(t, err)
		return found.WorksNow
	}

	kit.EndEmployment(t, id)
	require.False(t, works())
	change(t, kit, `INSERT INTO employee_periods (id, company_id, employee_id, start_date, starts_at)
		VALUES ($1, $2, $3, '2040-01-01', now() + interval '1 minute')`, uuid.NewV7(), companyID, id)
	require.False(t, works(), "the second one has not started")
	change(t, kit, `UPDATE employee_periods SET starts_at = now() - interval '1 minute' WHERE employee_id = $1 AND last_day IS NULL`, id)
	require.True(t, works())
}

// T10: the filter and the policy each hide the Employee of another Company.
func TestTheFactsOfAnotherCompanyAreHidden(t *testing.T) {
	kit := testkit.NewDB(t)
	mine, other := kit.NewCompany(t), kit.NewCompany(t)
	theirs := kit.NewEmployee(t, other)

	for _, pair := range [][2]uuid.UUID{{other, mine}, {mine, other}, {mine, mine}} {
		_, err := facts(t, kit, pair[0], pair[1], theirs)
		require.ErrorIs(t, err, employee.ErrNotFound)
	}
}
