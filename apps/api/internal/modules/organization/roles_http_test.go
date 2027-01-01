package organization_test

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func hold(t *testing.T, kit *testkit.DB, companyID, roleID uuid.UUID) (accountID uuid.UUID) {
	t.Helper()
	accountID = kit.NewAccount(t)
	_, err := kit.Owner.Exec(t.Context(),
		`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, companyID, accountID, roleID)
	require.NoError(t, err)
	return accountID
}

func leave(t *testing.T, kit *testkit.DB, companyID, accountID uuid.UUID) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(),
		`DELETE FROM account_company_roles WHERE company_id = $1 AND account_id = $2`, companyID, accountID)
	require.NoError(t, err)
}

// AC4, AC15
func TestAJabatanIsAddedOnceAndDeletedWhenNobodyHoldsIt(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.desk(t, app, ptA, m.read, m.write, m.delete)
		division, position := d.addDivision(t, "HR", nil).ID, newPosition(t, app.DB, "Manager")

		role := d.addRole(t, division, position)
		require.Equal(t, organization.CompanyRoleDTO{
			ID: role.ID, DivisionID: division, PositionID: position, PositionName: "Manager", Version: 1,
		}, role)
		testkit.RequireError(t, d.do(t, http.MethodPost, "/roles", body{"division_id": division, "position_id": position}),
			http.StatusConflict, apierror.CodeRoleExists)

		person := hold(t, app.DB, ptA, role.ID)
		role.PeopleCount = 1
		require.Contains(t, d.structure(t).Roles, role)
		path := "/roles/" + role.ID.String()
		testkit.RequireError(t, d.do(t, http.MethodDelete, path, nil), http.StatusConflict, apierror.CodeInUse)
		leave(t, app.DB, ptA, person)
		require.Equal(t, http.StatusNoContent, d.do(t, http.MethodDelete, path, nil).Status)

		testkit.RequireError(t, d.do(t, http.MethodDelete, path, nil), http.StatusNotFound, apierror.CodeNotFound)
		require.Equal(t, []string{"organization.role_added", "organization.role_deleted"}, app.AuditActions(t, role.ID))
		require.Equal(t, 2, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND company_id = $2`, role.ID, ptA))
	})
}

func TestAJabatanNeedsADivisionOfTheCompanyAndAPosition(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.desk(t, app, app.NewCompany(t), m.read, m.write)
		division, position := d.addDivision(t, "HR", nil).ID, app.NewPosition(t)
		foreign := app.NewDivision(t, app.NewCompany(t))
		before := app.Count(t, `SELECT count(*) FROM company_roles`)

		for _, in := range []body{
			{"division_id": foreign, "position_id": position},
			{"division_id": uuid.NewV7(), "position_id": position},
			{"division_id": division, "position_id": uuid.NewV7()},
		} {
			testkit.RequireError(t, d.do(t, http.MethodPost, "/roles", in), http.StatusNotFound, apierror.CodeNotFound)
		}
		testkit.RequireError(t, d.do(t, http.MethodPost, "/roles", body{"division_id": division}),
			http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, before, app.Count(t, `SELECT count(*) FROM company_roles`))
	})
}

func TestACompanyHasAtMostTwoThousandJabatan(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller := companyActor(t, kit, ptA)
	for _, statement := range []string{
		`INSERT INTO divisions (id, company_id, name) SELECT gen_random_uuid(), $1, 'Isi ' || n FROM generate_series(1, 40) n`,
		`INSERT INTO positions (id, name, rank) SELECT gen_random_uuid(), 'Isi ' || n || left($1::uuid::text, 0), 100 + n FROM generate_series(1, 50) n`,
		`INSERT INTO company_roles (id, company_id, division_id, position_id)
			SELECT gen_random_uuid(), $1, d.id, p.id FROM divisions d CROSS JOIN positions p
			WHERE d.company_id = $1 AND d.name LIKE 'Isi %' AND p.name LIKE 'Isi %' LIMIT 1998`,
	} {
		_, err := kit.Owner.Exec(t.Context(), statement, ptA)
		require.NoError(t, err)
	}
	add := func() error {
		_, err := svc.AddCompanyRole(t.Context(), caller, ptA,
			organization.NewCompanyRole{DivisionID: kit.NewDivision(t, ptA), PositionID: kit.NewPosition(t)})
		return err
	}

	require.NoError(t, add()) // 1 998, the one of the actor, and this one
	require.ErrorIs(t, add(), organization.ErrTooManyRoles)
	require.Equal(t, 2000, kit.Count(t, `SELECT count(*) FROM company_roles WHERE company_id = $1`, ptA))
}

func TestTheTreeShowsPeopleAndModulesOfEachJabatan(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.desk(t, app, ptA, m.read)
		// Two modules. The unknown key and the Group key give nothing, so they do not count.
		role := app.NewCompanyRole(t, ptA, permission.AccountRead, permission.AccountWrite, permission.OrganizationRead,
			unknownKey, permission.GroupRoleRead)
		hold(t, app.DB, ptA, role)
		hold(t, app.DB, ptA, role)
		foreign := app.NewCompanyRole(t, app.NewCompany(t))

		structure := d.structure(t)
		at := slices.IndexFunc(structure.Roles, func(one organization.CompanyRoleDTO) bool { return one.ID == role })
		require.GreaterOrEqual(t, at, 0)
		require.Equal(t, 2, structure.Roles[at].PeopleCount)
		require.Equal(t, 2, structure.Roles[at].ModuleCount)
		require.False(t, slices.ContainsFunc(structure.Roles, func(one organization.CompanyRoleDTO) bool { return one.ID == foreign }))
		require.Len(t, structure.Positions, app.Count(t, `SELECT count(*) FROM positions`), "the choices of a new Jabatan")
	})
}

func TestAnEmptyStructureHasListsAndNoNull(t *testing.T) {
	app := testkit.NewApp(t)
	res := groupMode.desk(t, app, app.NewCompany(t), groupMode.read).do(t, http.MethodGet, "", nil)
	require.JSONEq(t, `{"divisions": [], "roles": [], "positions": []}`, string(res.Body))
}

// T09
func TestTheTreeRunsTheSameStatementsForOneAndTwentyJabatan(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller := groupActor(t, kit)
	count := func(want int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			structure, err := svc.Structure(ctx, caller, ptA)
			require.NoError(t, err)
			require.Len(t, structure.Roles, want)
		})
	}
	kit.NewCompanyRole(t, ptA, permission.AccountRead)
	one := count(1)
	for range 19 {
		hold(t, kit, ptA, kit.NewCompanyRole(t, ptA, permission.AccountRead))
	}

	require.Positive(t, one)
	require.Equal(t, one, count(20))
}

func TestTenParallelAddsOfOneJabatanAddOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller := companyActor(t, kit, ptA)
	in := organization.NewCompanyRole{DivisionID: kit.NewDivision(t, ptA), PositionID: kit.NewPosition(t)}

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.AddCompanyRole(t.Context(), caller, ptA, in) })
	}
	wg.Wait()

	requireOneSuccess(t, errs, organization.ErrRoleExists)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM company_roles WHERE division_id = $1`, in.DivisionID))
}

// AB4: a delete takes the rights away, so it needs the same right as a change of them. Nothing of the refused call stays.
func TestADeletedJabatanNeedsTheRightToTakeItsRights(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	role := app.NewCompanyRole(t, ptA, permission.AccountRead, permission.AccountWrite)
	remove := func(d desk) testkit.Response { return d.do(t, http.MethodDelete, "/roles/"+role.String(), nil) }
	keys := func() int { return app.Count(t, `SELECT count(*) FROM company_role_keys WHERE role_id = $1`, role) }

	sari := companyMode.desk(t, app, ptA, companyMode.read, companyMode.delete, permission.AccountRead)
	testkit.RequireError(t, remove(sari), http.StatusForbidden, apierror.CodePermissionDenied)
	rina := groupMode.desk(t, app, ptA, groupMode.read, groupMode.delete)
	testkit.RequireError(t, remove(rina), http.StatusForbidden, apierror.CodePermissionDenied)
	require.Equal(t, 2, keys())
	require.Empty(t, app.AuditActions(t, role))

	other := app.NewCompanyRole(t, ptA, permission.AccountRead)
	require.Equal(t, http.StatusNoContent, sari.do(t, http.MethodDelete, "/roles/"+other.String(), nil).Status)
	giver := groupMode.desk(t, app, ptA, groupMode.read, groupMode.delete, groupMode.grant)
	require.Equal(t, http.StatusNoContent, remove(giver).Status)
	require.Zero(t, keys())
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1
		AND details->'removed_keys' = '["account:read", "account:write"]'`, role))
}

func TestTheOwnJabatanIsNotDeleted(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller := companyActor(t, kit, ptA, permission.OrganizationDelete)
	var own uuid.UUID
	require.NoError(t, kit.Owner.QueryRow(t.Context(),
		`SELECT role_id FROM account_company_roles WHERE account_id = $1`, caller.AccountID).Scan(&own))

	err := svc.DeleteCompanyRole(t.Context(), caller, ptA, own)

	requireDenied(t, err)
}

// L001: the request still holds the right. The Jabatan of the actor lost it while the delete waited.
func TestADeleteThatWaitedReadsTheRightsOfTheActorAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller := companyActor(t, kit, ptA, permission.OrganizationDelete, permission.AccountRead)
	role := kit.NewCompanyRole(t, ptA, permission.AccountRead)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM company_roles WHERE id = $1 FOR UPDATE`, role)
	require.NoError(t, err)

	deleted := make(chan error, 1)
	go func() { deleted <- svc.DeleteCompanyRole(t.Context(), caller, ptA, role) }()
	kit.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `DELETE FROM company_role_keys WHERE key = 'account:read' AND role_id <> $1`, role)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	requireDenied(t, <-deleted)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM company_roles WHERE id = $1`, role))
}
