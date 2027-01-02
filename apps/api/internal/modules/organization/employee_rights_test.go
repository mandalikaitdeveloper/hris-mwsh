package organization_test

import (
	"context"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// BR18, AC20: one minute before and after the start of the day, in two zones. The clock is the one of the database, so the
// test moves the stored instants next to it.
func TestRightsChangeAtTheStartOfTheDayInItsZone(t *testing.T) {
	app := testkit.NewApp(t)
	c := company{t: t, kit: app.DB, svc: newService(app.DB), id: app.NewCompany(t)}
	sari := companyActor(t, c.kit, c.id, permission.OrganizationRead, permission.AccountRead)
	for _, name := range []string{"Asia/Jakarta", "Asia/Jayapura"} {
		t.Run(name, func(t *testing.T) {
			zone := zoneOf(t, name)
			account, budi := c.kit.NewAccount(t), c.kit.NewEmployee(t, c.id)
			c.kit.BindEmployee(t, account, c.id, budi)
			old, next := c.kit.NewCompanyRole(t, c.id, permission.AccountRead), c.kit.NewCompanyRole(t, c.id, permission.OrganizationRead)
			c.kit.NewEmployeeRole(t, c.id, budi, old)
			require.NoError(t, c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error {
				return c.svc.GiveEmployeeRole(ctx, tx, sari, organization.EmployeeRoleGrant{
					CompanyID: c.id, EmployeeID: budi, RoleID: next, From: day(t, "2040-02-01"), Zone: zone,
				})
			}))
			require.True(t, c.rolesOf(budi)[1].StartsAt.Equal(time.Date(2040, 2, 1, 0, 0, 0, 0, zone)))
			session := app.HRAs(t, account)

			for _, edge := range []struct {
				distance string
				status   int
			}{{"1 minute", http.StatusForbidden}, {"-1 minute", http.StatusOK}} {
				c.owner(`UPDATE employee_roles SET
					starts_at = CASE WHEN role_id = $2 THEN clock_timestamp() + $3::text::interval ELSE starts_at END,
					ends_at = CASE WHEN role_id = $2 THEN NULL ELSE clock_timestamp() + $3::text::interval END WHERE employee_id = $1`,
					budi, next, edge.distance)
				res := app.Do(t, testkit.Request{Method: http.MethodGet, Path: "/hr/organization", Token: session.Token, CompanyID: c.id})
				require.Equal(t, edge.status, res.Status, edge.distance)
			}
			c.owner(`UPDATE employee_roles SET valid_to = '2041-01-01', ends_at = clock_timestamp() - interval '1 minute' WHERE role_id = $1`, next)
			res := app.Do(t, testkit.Request{Method: http.MethodGet, Path: "/hr/organization", Token: session.Token, CompanyID: c.id})
			testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
		})
	}
}

// N6: the states of the policies, for each read that decides about rights.
func TestTheRightsOfBothKindsOfJabatan(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := newService(kit)
	ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
	account, colleague := kit.NewAccount(t), kit.NewAccount(t)
	budi, ani := kit.NewEmployee(t, ptA), kit.NewEmployee(t, ptA)
	kit.BindEmployee(t, account, ptA, budi)
	kit.BindEmployee(t, colleague, ptA, ani)
	role := kit.NewCompanyRole(t, ptA, permission.AccountAccess)
	kit.NewEmployeeRole(t, ptA, budi, role)
	kit.GiveCompanyRole(t, account, ptB, permission.AccountRead)
	want := map[uuid.UUID][]permission.Key{ptA: {permission.AccountAccess}, ptB: {permission.AccountRead}}

	asAccount(t, kit, account, func(ctx context.Context, tx pgx.Tx) error {
		keys, err := svc.KeysPerCompany(ctx, tx, account)
		require.NoError(t, err)
		require.Equal(t, want, keys)
		with, err := svc.CompaniesWithRole(ctx, tx, account)
		require.NoError(t, err)
		require.ElementsMatch(t, []uuid.UUID{ptA, ptB}, with)
		right, err := svc.CompaniesWithRight(ctx, tx, account)
		require.NoError(t, err)
		require.ElementsMatch(t, []uuid.UUID{ptA, ptB}, right)
		opens, err := svc.HasAnyRight(ctx, tx, account)
		require.True(t, opens)
		return err
	})
	asAccount(t, kit, colleague, func(ctx context.Context, tx pgx.Tx) error {
		keys, err := svc.KeysPerCompany(ctx, tx, account)
		require.Empty(t, keys, "only the policy hides this row")
		return err
	})
	require.NoError(t, db.InCompany(t.Context(), kit.App, ptA, func(ctx context.Context, tx pgx.Tx) error {
		held, err := svc.CompanyRights(ctx, tx, ptA, account)
		require.NoError(t, err)
		require.Equal(t, organization.CompanyRights{Held: true, Keys: want[ptA]}, held)
		other, err := svc.CompanyRights(ctx, tx, ptA, colleague)
		require.NoError(t, err)
		require.False(t, other.Held, "only the filter leaves this row out")
		roles, err := svc.CompanyRolesOf(ctx, tx, ptA, []uuid.UUID{account, colleague})
		require.NoError(t, err)
		require.Len(t, roles, 1)
		require.Equal(t, role, roles[account].ID)
		ids, err := svc.AccountsWithRole(ctx, tx, ptA)
		require.NoError(t, err)
		require.Equal(t, []uuid.UUID{account}, ids)
		state, err := svc.SetupState(ctx, tx, ptA)
		require.Equal(t, []uuid.UUID{account}, state.AccountsWithRight)
		return err
	}))
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		held, err := svc.CompanyRights(ctx, tx, ptA, account)
		require.False(t, held.Held)
		return err
	}))
}

// A later Jabatan gives nothing today. But the check of a target counts it: a link that is issued today would still open
// the Account on the day on which the rights start.
func TestALaterJabatanGivesNoRightTodayAndCountsForATarget(t *testing.T) {
	c := newCompany(t)
	account, budi := c.kit.NewAccount(t), c.kit.NewEmployee(t, c.id)
	c.kit.BindEmployee(t, account, c.id, budi)
	role := c.kit.NewCompanyRole(t, c.id, permission.AccountAccess)
	require.NoError(t, c.giveFrom(groupActor(t, c.kit, permission.OrganizationSetupGrant), budi, role, "2040-01-01"))

	asAccount(t, c.kit, account, func(ctx context.Context, tx pgx.Tx) error {
		opens, err := c.svc.HasAnyRight(ctx, tx, account)
		require.NoError(t, err)
		require.False(t, opens)
		_, held, err := c.svc.KeysInCompany(ctx, tx, c.id, account)
		require.NoError(t, err)
		require.False(t, held)
		keys, err := c.svc.KeysPerCompany(ctx, tx, account)
		require.Equal(t, map[uuid.UUID][]permission.Key{c.id: {permission.AccountAccess}}, keys)
		return err
	})
	require.NoError(t, db.InCompany(t.Context(), c.kit.App, c.id, func(ctx context.Context, tx pgx.Tx) error {
		ids, err := c.svc.AccountsWithRole(ctx, tx, c.id)
		require.Empty(t, ids)
		return err
	}))
	require.Equal(t, 1, c.peopleWith(role))
}
