package company_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func newCompany(t *testing.T, kit *testkit.DB, code, name, status string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := kit.Owner.Exec(t.Context(),
		`INSERT INTO companies (id, code, name, status) VALUES ($1, $2, $3, $4)`, id, code, name, status)
	require.NoError(t, err)
	return id
}

func addCompanies(t *testing.T, kit *testkit.DB, n int) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), `
		INSERT INTO companies (id, code, name) SELECT gen_random_uuid(), 'N' || i, 'PT Banyak' FROM generate_series(1, $1) i`, n)
	require.NoError(t, err)
}

func get(t *testing.T, kit *testkit.DB, id uuid.UUID) (company.Company, error) {
	t.Helper()
	var found company.Company
	err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = company.New(company.Deps{}).Get(ctx, tx, id)
		return err
	})
	return found, err
}

func TestGetReturnsTheNameAndWhetherTheCompanyIsActive(t *testing.T) {
	kit := testkit.NewDB(t)
	active := newCompany(t, kit, "A", "PT Contoh Satu", "active")
	inactive := newCompany(t, kit, "B", "PT Contoh Dua", "inactive")

	one, err := get(t, kit, active)
	require.NoError(t, err)
	two, err := get(t, kit, inactive)
	require.NoError(t, err)

	require.Equal(t, company.Company{ID: active, Name: "PT Contoh Satu", Active: true}, one)
	require.Equal(t, company.Company{ID: inactive, Name: "PT Contoh Dua", Active: false}, two)
}

func TestGetOfAnUnknownCompanyIsNotFound(t *testing.T) {
	kit := testkit.NewDB(t)
	newCompany(t, kit, "A", "PT Contoh Satu", "active")

	_, err := get(t, kit, uuid.NewV7())

	require.ErrorIs(t, err, company.ErrNotFound)
}

func listActive(t *testing.T, kit *testkit.DB, ids ...uuid.UUID) []company.Company {
	t.Helper()
	var found []company.Company
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) (err error) {
		if ids == nil {
			found, err = company.New(company.Deps{}).ListActive(ctx, tx)
			return err
		}
		found, err = company.New(company.Deps{}).ListActiveOf(ctx, tx, ids)
		return err
	}))
	return found
}

func TestListActiveLeavesOutInactiveCompaniesAndSortsByName(t *testing.T) {
	kit := testkit.NewDB(t)
	// The names sort the other way than the ids, so the order cannot come from the ids.
	second := newCompany(t, kit, "A", "PT Contoh Zeta", "active")
	first := newCompany(t, kit, "B", "PT Contoh Alfa", "active")
	newCompany(t, kit, "C", "PT Contoh Beta", "inactive")

	found := listActive(t, kit)

	require.Equal(t, []company.Company{
		{ID: first, Name: "PT Contoh Alfa", Active: true}, {ID: second, Name: "PT Contoh Zeta", Active: true},
	}, found)
}

func TestListActiveOfKeepsTheNamedActiveCompaniesOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	named := newCompany(t, kit, "A", "PT Contoh Satu", "active")
	newCompany(t, kit, "B", "PT Contoh Dua", "active")
	inactive := newCompany(t, kit, "C", "PT Contoh Tiga", "inactive")

	require.Equal(t, []company.Company{{ID: named, Name: "PT Contoh Satu", Active: true}},
		listActive(t, kit, named, inactive, uuid.NewV7()))
	require.Empty(t, listActive(t, kit, []uuid.UUID{}...), "no id names no Company")
}
