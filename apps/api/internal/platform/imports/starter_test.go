package imports_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/imports"
)

func (f fixture) starter(t *testing.T, ref imports.Ref) (found uuid.UUID, err error) {
	t.Helper()
	err = f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = imports.Starter(ctx, tx, ref.CompanyID, ref.Module, ref.ID)
		return err
	})
	return found, err
}

// The starter is the person who started the run, who can be another one than the uploader.
func TestTheStarterIsThePersonWhoStartedTheRun(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA)
	other := actor.Actor{AccountID: f.kit.NewAccount(t), SessionID: uuid.NewV7()}

	_, err := f.starter(t, ref)
	require.ErrorIs(t, err, imports.ErrNotFound, "a preview has no starter")

	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.Start(ctx, tx, other, ref, imports.Skip)
		return err
	}))

	found, err := f.starter(t, ref)
	require.NoError(t, err)
	require.Equal(t, other.AccountID, found)

	ref.CompanyID = f.ptB
	_, err = f.starter(t, ref)
	require.ErrorIs(t, err, imports.ErrNotFound, "another Company")
}
