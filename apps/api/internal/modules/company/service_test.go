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

func get(t *testing.T, kit *testkit.DB, id uuid.UUID) (company.Company, error) {
	t.Helper()
	var found company.Company
	err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = company.New().Get(ctx, tx, id)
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
