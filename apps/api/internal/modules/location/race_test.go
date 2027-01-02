package location_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// AB2, T07: a change that waits for another change of the district sees a Location with an old version, not a missing one.
func TestAChangeThatWaitsForANewDistrictIsStale(t *testing.T) {
	kit := testkit.NewDB(t)
	companyID := kit.NewCompany(t)
	svc, caller := newService(t, kit), companyActor(t, kit, companyID, permission.LocationWrite)
	input := location.LocationInput{
		Code: "JKT-01", Name: "Toko Contoh", Kind: "store", Address: "Jalan Contoh 1", DistrictCode: "31.71.01",
	}
	added, err := svc.Add(t.Context(), caller, companyID, input)
	require.NoError(t, err)

	waiter := make(chan error, 1)
	err = db.InCompany(t.Context(), kit.Owner, companyID, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE locations SET district_code = '31.71.02', version = version + 1 WHERE id = $1`, added.ID)
		require.NoError(t, err)
		require.Equal(t, int64(1), tag.RowsAffected())
		go func() {
			_, err := svc.Change(t.Context(), caller, companyID, added.ID,
				location.LocationChange{LocationInput: input, Version: added.Version})
			waiter <- err
		}()
		kit.WaitForLockWaiters(t, 1)
		return nil
	})

	require.NoError(t, err)
	require.ErrorIs(t, <-waiter, location.ErrStaleVersion)
}
