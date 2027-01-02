package organization_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// BR21, AC23
func TestTheSuperiorComesFromTheStructure(t *testing.T) {
	c := newCompany(t)
	direksi, gudang, rak := c.kit.NewDivision(t, c.id), c.kit.NewDivision(t, c.id), c.kit.NewDivision(t, c.id)
	for child, parent := range map[uuid.UUID]uuid.UUID{gudang: direksi, rak: gudang} {
		c.owner(`UPDATE divisions SET parent_id = $2 WHERE id = $1`, child, parent)
	}
	// The ranks count down from the top.
	director, manager, supervisor, staff := c.kit.NewPosition(t), c.kit.NewPosition(t), c.kit.NewPosition(t), c.kit.NewPosition(t)
	put := func(division, position uuid.UUID) uuid.UUID {
		role := uuid.NewV7()
		c.owner(`INSERT INTO company_roles (id, company_id, division_id, position_id) VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, division_id, position_id) DO NOTHING`, role, c.id, division, position)
		require.NoError(t, c.kit.Owner.QueryRow(t.Context(), `SELECT id FROM company_roles WHERE division_id = $1 AND position_id = $2`,
			division, position).Scan(&role))
		person := c.kit.NewEmployee(t, c.id)
		c.kit.NewEmployeeRole(t, c.id, person, role)
		return person
	}
	budi, colleague := put(rak, staff), put(rak, staff)
	require.Empty(t, c.superiorsOf(budi), "nobody is above")

	boss := put(direksi, director)
	require.Equal(t, []uuid.UUID{boss}, c.superiorsOf(budi), "two Divisions up")
	lower := put(direksi, manager)
	require.Equal(t, []uuid.UUID{lower}, c.superiorsOf(budi), "the lowest one above, in the Division above")
	sari := put(gudang, manager)
	require.Equal(t, []uuid.UUID{sari}, c.superiorsOf(budi), "the nearest Division")
	put(gudang, staff)
	require.Equal(t, []uuid.UUID{sari}, c.superiorsOf(budi), "an equal Position is no superior")

	first, second := put(rak, supervisor), put(rak, supervisor)
	put(rak, manager)
	require.ElementsMatch(t, []uuid.UUID{first, second}, c.superiorsOf(budi), "each holder of the nearest Position")
	require.ElementsMatch(t, []uuid.UUID{first, second}, c.superiorsOf(colleague))
	require.Empty(t, c.superiorsOf(boss))

	// Somebody who holds the Jabatan later, or held it before, is no superior of today.
	c.owner(`UPDATE employee_roles SET starts_at = now() + interval '1 day' WHERE employee_id = $1`, first)
	require.Equal(t, []uuid.UUID{second}, c.superiorsOf(budi))
	c.owner(`UPDATE employee_roles SET valid_to = '2021-01-01', ends_at = now() - interval '1 minute' WHERE employee_id = $1`, budi)
	require.Empty(t, c.superiorsOf(budi), "without a Jabatan today")
}

// D09: the number of people and Divisions does not change the number of statements.
func TestTheSuperiorsTakeTheSameStatementsInABigStructure(t *testing.T) {
	c := newCompany(t)
	budi := c.kit.NewEmployee(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, budi, c.kit.NewCompanyRole(t, c.id))
	count := func() int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			require.NoError(t, db.InCompany(ctx, c.kit.App, c.id, func(ctx context.Context, tx pgx.Tx) error {
				_, err := c.svc.Superiors(ctx, tx, c.id, budi)
				return err
			}))
		})
	}
	small := count()
	for range 20 {
		c.kit.NewEmployeeRole(t, c.id, c.kit.NewEmployee(t, c.id), c.kit.NewCompanyRole(t, c.id))
	}
	require.Equal(t, small, count())
}

func (c company) owner(sql string, args ...any) {
	c.t.Helper()
	_, err := c.kit.Owner.Exec(c.t.Context(), sql, args...)
	require.NoError(c.t, err)
}

func (c company) superiorsOf(employeeID uuid.UUID) (ids []uuid.UUID) {
	c.t.Helper()
	require.NoError(c.t, db.InCompany(c.t.Context(), c.kit.App, c.id, func(ctx context.Context, tx pgx.Tx) (err error) {
		ids, err = c.svc.Superiors(ctx, tx, c.id, employeeID)
		return err
	}))
	return ids
}
