package organization_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const groupRolesPath = "/hr/group/roles"

func groupRoleDesk(t *testing.T, app *testkit.App, more ...permission.Key) (caller, testkit.Session) {
	t.Helper()
	session := app.Group(t, append([]permission.Key{
		permission.GroupRoleRead, permission.GroupRoleWrite, permission.GroupRoleDelete, permission.GroupRoleGrant,
	}, more...)...)
	return caller{app: app, token: session.Token}, session
}

func (c caller) groupRoles(t *testing.T) []organization.GroupRoleDTO {
	t.Helper()
	return answer[organization.GroupRoleList](t, c.do(t, http.MethodGet, groupRolesPath, nil), http.StatusOK).Items
}

func (c caller) groupRole(t *testing.T, id uuid.UUID) organization.GroupRoleRightsDTO {
	t.Helper()
	return answer[organization.GroupRoleRightsDTO](t, c.do(t, http.MethodGet, groupRolesPath+"/"+id.String(), nil), http.StatusOK)
}

func systemRoleID(t *testing.T, kit *testkit.DB) (id uuid.UUID) {
	t.Helper()
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM group_roles WHERE is_system`).Scan(&id))
	return id
}

func holdGroup(t *testing.T, kit *testkit.DB, roleID uuid.UUID) uuid.UUID {
	t.Helper()
	accountID := kit.NewAccount(t)
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, accountID, roleID)
	require.NoError(t, err)
	return accountID
}

// BR11
func TestAGroupRoleIsAddedRenamedGivenRightsAndDeleted(t *testing.T) {
	app := testkit.NewApp(t)
	c, session := groupRoleDesk(t, app, permission.AccountSetupRead)

	res := c.do(t, http.MethodPost, groupRolesPath, body{"name": " HR Pusat "})
	role := answer[organization.GroupRoleDTO](t, res, http.StatusCreated)
	require.Equal(t, organization.GroupRoleDTO{ID: role.ID, Name: "HR Pusat", Version: 1}, role)
	path := groupRolesPath + "/" + role.ID.String()
	renamed := answer[organization.GroupRoleDTO](t, c.do(t, http.MethodPatch, path, body{"name": "Pusat", "version": 1}), http.StatusOK)
	require.Equal(t, organization.GroupRoleDTO{ID: role.ID, Name: "Pusat", Version: 2}, renamed)
	testkit.RequireError(t, c.do(t, http.MethodPatch, path, body{"name": "Lain", "version": 1}), http.StatusConflict, apierror.CodeStaleVersion)

	saved := answer[organization.GroupRoleRightsDTO](t,
		c.do(t, http.MethodPut, path+"/keys", rights(2, "first_setup", permission.AccountSetupRead)), http.StatusOK)
	require.Equal(t, []string{"account_setup:read"}, saved.Keys)
	require.Equal(t, int32(3), saved.Version)
	require.Equal(t, saved, c.groupRole(t, role.ID))
	person := holdGroup(t, app.DB, role.ID)
	require.Contains(t, c.groupRoles(t), organization.GroupRoleDTO{ID: role.ID, Name: "Pusat", PeopleCount: 1, ModuleCount: 1, Version: 3})

	testkit.RequireError(t, c.do(t, http.MethodDelete, path, nil), http.StatusConflict, apierror.CodeInUse)
	_, err := app.Owner.Exec(t.Context(), `DELETE FROM account_group_roles WHERE account_id = $1`, person)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, c.do(t, http.MethodDelete, path, nil).Status)
	testkit.RequireError(t, c.do(t, http.MethodGet, path, nil), http.StatusNotFound, apierror.CodeNotFound)

	require.Equal(t, []string{
		"organization.group_role_added", "organization.group_role_changed", "organization.group_role_keys_changed",
		"organization.group_role_deleted",
	}, app.AuditActions(t, role.ID))
	require.Equal(t, 4, app.Count(t, `SELECT count(*) FROM audit_logs WHERE company_id IS NULL AND account_id = $1`, session.AccountID))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.group_role_keys_changed'
		AND details = '{"reason": "first_setup", "added_keys": ["account_setup:read"], "removed_keys": []}'`))
}

// AC19, BR8
func TestAGroupAdminMovesOnlyOwnGroupRightsAndNeverInTheOwnRole(t *testing.T) {
	app := testkit.NewApp(t)
	rina, session := groupRoleDesk(t, app, permission.AccountSetupRead)
	var own uuid.UUID
	require.NoError(t, app.Owner.QueryRow(t.Context(),
		`SELECT role_id FROM account_group_roles WHERE account_id = $1`, session.AccountID).Scan(&own))
	other := app.NewGroupRole(t, permission.AccountSetupRead)
	strong := app.NewGroupRole(t, permission.AccountSetupRead, permission.AccountSetupResetFactor)
	refused := func(method string, role uuid.UUID, suffix string, in any) {
		before := storedKeys(t, app.DB, role)
		testkit.RequireError(t, rina.do(t, method, groupRolesPath+"/"+role.String()+suffix, in),
			http.StatusForbidden, apierror.CodePermissionDenied)
		require.Equal(t, before, storedKeys(t, app.DB, role))
		require.Empty(t, app.AuditActions(t, role))
	}

	refused(http.MethodPut, other, "/keys", rights(1, "other", permission.AccountSetupRead, permission.AccountSetupResetFactor))
	refused(http.MethodPut, strong, "/keys", rights(1, "other", permission.AccountSetupRead))
	refused(http.MethodPut, own, "/keys", rights(1, "other", permission.GroupRoleRead))
	refused(http.MethodDelete, strong, "", nil) // AB4
	require.True(t, rina.groupRole(t, own).IsOwn)
	bad := testkit.RequireError(t, rina.do(t, http.MethodPut, groupRolesPath+"/"+other.String()+"/keys", rights(1, "other", permission.AccountRead)),
		http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, "keys", bad.Details[0].Path, "a Company right does not belong in a Group role")
}

// AB5
func TestTheSystemRoleIsNeverChangedGivenOrTaken(t *testing.T) {
	app := testkit.NewApp(t)
	c := caller{app: app, token: app.System(t).Token}
	system := systemRoleID(t, app.DB)
	path := groupRolesPath + "/" + system.String()

	for _, res := range []testkit.Response{
		c.do(t, http.MethodPatch, path, body{"name": "Lain", "version": 1}),
		c.do(t, http.MethodPut, path+"/keys", rights(1, "other")),
		c.do(t, http.MethodDelete, path, nil),
	} {
		testkit.RequireError(t, res, http.StatusConflict, apierror.CodeSystemRole)
	}
	page := c.groupRole(t, system)
	require.True(t, page.IsSystem)
	require.Len(t, page.Keys, len(permission.All(permission.Group)))
	require.False(t, page.Modules[0].Levels[0].Grantable)

	svc, who := newService(app.DB), groupActor(t, app.DB, permission.All(permission.Group)...)
	holder := holdGroup(t, app.DB, system)
	other := app.NewGroupRole(t)
	require.ErrorIs(t, giveGroup(t, app.DB, svc, who, app.NewAccount(t), system, organization.ReasonOther), organization.ErrSystemRole)
	require.ErrorIs(t, giveGroup(t, app.DB, svc, who, holder, other, organization.ReasonOther), organization.ErrSystemRole)
	require.ErrorIs(t, takeGroup(t, app.DB, svc, who, holder, organization.ReasonOther), organization.ErrSystemRole)
	require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs`))
}

func giveGroup(t *testing.T, kit *testkit.DB, svc *organization.Service, who actor.Actor, accountID, roleID uuid.UUID, reason organization.Reason) error {
	t.Helper()
	return giving(t, kit, svc, uuid.Nil(), accountID, func(ctx context.Context, tx pgx.Tx) error {
		return svc.GiveGroupRole(ctx, tx, who, organization.GroupRoleGrant{AccountID: accountID, RoleID: roleID, Reason: reason})
	})
}

func takeGroup(t *testing.T, kit *testkit.DB, svc *organization.Service, who actor.Actor, accountID uuid.UUID, reason organization.Reason) error {
	t.Helper()
	return giving(t, kit, svc, uuid.Nil(), accountID, func(ctx context.Context, tx pgx.Tx) error {
		return svc.TakeGroupRole(ctx, tx, who, organization.GroupRoleRemoval{AccountID: accountID, Reason: reason})
	})
}

func TestAGroupRoleIsGivenReplacedAndTakenWithOwnRightsOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := newService(kit)
	rina := groupActor(t, kit, permission.AccountSetupRead)
	budi := kit.NewAccount(t)
	empty, weak, strong := kit.NewGroupRole(t), kit.NewGroupRole(t, permission.AccountSetupRead), kit.NewGroupRole(t, permission.AccountSetupWrite)
	boss := holdGroup(t, kit, strong)
	held := func(accountID uuid.UUID) int {
		return kit.Count(t, `SELECT count(*) FROM account_group_roles WHERE account_id = $1 AND role_id = $2`, accountID, weak)
	}

	require.NoError(t, giveGroup(t, kit, svc, rina, budi, empty, ""))
	require.ErrorIs(t, giveGroup(t, kit, svc, rina, budi, weak, ""), organization.ErrReasonRequired)
	require.NoError(t, giveGroup(t, kit, svc, rina, budi, weak, organization.ReasonDutyAdded))
	require.Equal(t, 1, held(budi))
	requireDenied(t, giveGroup(t, kit, svc, rina, budi, strong, organization.ReasonOther))
	requireDenied(t, giveGroup(t, kit, svc, rina, boss, weak, organization.ReasonOther))
	requireDenied(t, takeGroup(t, kit, svc, rina, boss, organization.ReasonOther))
	requireDenied(t, giveGroup(t, kit, svc, rina, rina.AccountID, empty, organization.ReasonOther))
	requireDenied(t, takeGroup(t, kit, svc, rina, rina.AccountID, organization.ReasonOther))
	require.ErrorIs(t, giveGroup(t, kit, svc, rina, budi, uuid.NewV7(), organization.ReasonOther), organization.ErrGroupRoleNotFound)
	require.NoError(t, takeGroup(t, kit, svc, rina, budi, organization.ReasonOther))
	require.ErrorIs(t, takeGroup(t, kit, svc, rina, budi, organization.ReasonOther), organization.ErrNoRole)
	require.Zero(t, held(budi))
	require.Equal(t, []string{"organization.group_role_given", "organization.group_role_taken"}, kit.AuditActions(t, weak))
	// A person of a Company never moves a Group role.
	requireDenied(t, giveGroup(t, kit, svc, companyActor(t, kit, kit.NewCompany(t)), budi, empty, ""))
}

func TestAGroupRoleNameIsUniqueAndTheListHasALimit(t *testing.T) {
	app := testkit.NewApp(t)
	c, _ := groupRoleDesk(t, app)
	add := func(name string) testkit.Response {
		return c.do(t, http.MethodPost, groupRolesPath, body{"name": name})
	}
	testkit.RequireError(t, add("administrator sistem"), http.StatusConflict, apierror.CodeNameTaken)
	testkit.RequireError(t, add(" "), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	role := app.NewGroupRole(t)
	testkit.RequireError(t, c.do(t, http.MethodPatch, groupRolesPath+"/"+role.String(), body{"name": "ADMINISTRATOR SISTEM", "version": 1}),
		http.StatusConflict, apierror.CodeNameTaken)

	// The system role, the role of the actor, and the one above are three.
	_, err := app.Owner.Exec(t.Context(), `INSERT INTO group_roles (id, name) SELECT gen_random_uuid(), 'Isi ' || n FROM generate_series(1, 96) n`)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, add("Terakhir").Status)
	testkit.RequireError(t, add("Lebih"), http.StatusConflict, apierror.CodeLimitReached)
}

func TestTenParallelChangesOfAGroupRoleSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, role := newService(kit), kit.NewGroupRole(t)
	who := groupActor(t, kit, permission.AccountSetupRead)
	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = svc.SetGroupRoleKeys(t.Context(), who, role, organization.RoleKeysInput{
				Keys: []string{"account_setup:read"}, Reason: organization.ReasonOther, Version: 1,
			})
		})
	}
	wg.Wait()
	requireOneSuccess(t, errs, organization.ErrStaleVersion)
}

// L001 for the Group: the actor loses the right while the change waits for the role.
func TestAChangeOfAGroupRoleThatWaitedChecksTheActorAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, role := newService(kit), kit.NewGroupRole(t)
	who := groupActor(t, kit, permission.AccountSetupRead)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM group_roles WHERE id = $1 FOR SHARE`, role)
	require.NoError(t, err)
	_, err = holder.Exec(t.Context(), `DELETE FROM account_group_roles WHERE account_id = $1`, who.AccountID)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() {
		_, err := svc.SetGroupRoleKeys(t.Context(), who, role, organization.RoleKeysInput{
			Keys: []string{"account_setup:read"}, Reason: organization.ReasonOther, Version: 1,
		})
		done <- err
	}()
	kit.WaitForLockWaiters(t, 1)
	require.NoError(t, holder.Commit(t.Context()))

	requireDenied(t, <-done)
	require.Empty(t, storedKeys(t, kit, role))
}

func TestTheGroupRoleListsRunTheSameStatementsForOneAndTwentyRows(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, who := newService(kit), groupActor(t, kit)
	count := func(want int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			roles, err := svc.GroupRoles(ctx)
			require.NoError(t, err)
			require.Len(t, roles.Items, want)
			_, err = svc.GroupRole(ctx, who, roles.Items[1].ID)
			require.NoError(t, err)
		})
	}
	few := count(2)
	for range 20 {
		holdGroup(t, kit, kit.NewGroupRole(t, permission.AccountSetupRead))
	}
	require.Positive(t, few)
	require.Equal(t, few, count(22))
}
