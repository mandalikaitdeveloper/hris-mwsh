package auth_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// N5 of the location import: an open Account is active; a closed and an unknown one are not.
func TestOnlyAnOpenAccountIsActive(t *testing.T) {
	kit := testkit.NewDB(t)
	open, closed := kit.NewAccount(t), kit.NewAccount(t)
	_, err := kit.Owner.Exec(t.Context(), `UPDATE accounts SET status = 'closed' WHERE id = $1`, closed)
	require.NoError(t, err)

	for name, one := range map[string]struct {
		id   uuid.UUID
		want bool
	}{"open": {open, true}, "closed": {closed, false}, "unknown": {uuid.NewV7(), false}} {
		t.Run(name, func(t *testing.T) {
			var got bool
			require.NoError(t, db.InCompany(t.Context(), kit.App, kit.NewCompany(t), func(ctx context.Context, tx pgx.Tx) (err error) {
				got, err = auth.AccountActive(ctx, tx, one.id)
				return err
			}))
			require.Equal(t, one.want, got)
		})
	}
}
