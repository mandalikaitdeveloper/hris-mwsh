package organization_test

import (
	"context"
	"net/http"
	"slices"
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

func rights(version int, reason string, keys ...permission.Key) body {
	if keys == nil {
		keys = []permission.Key{}
	}
	return body{"keys": keys, "reason": reason, "version": version}
}

func (d desk) setKeys(t *testing.T, role uuid.UUID, in body) testkit.Response {
	t.Helper()
	return d.do(t, http.MethodPut, "/roles/"+role.String()+"/keys", in)
}

func (d desk) role(t *testing.T, role uuid.UUID) organization.CompanyRoleRightsDTO {
	t.Helper()
	return answer[organization.CompanyRoleRightsDTO](t, d.do(t, http.MethodGet, "/roles/"+role.String(), nil), http.StatusOK)
}

// ownRole returns the Jabatan that the session holds.
func ownRole(t *testing.T, kit *testkit.DB, accountID uuid.UUID) (role uuid.UUID) {
	t.Helper()
	require.NoError(t, kit.Owner.QueryRow(t.Context(),
		`SELECT role_id FROM account_company_roles WHERE account_id = $1`, accountID).Scan(&role))
	return role
}

func storedKeys(t *testing.T, kit *testkit.DB, role uuid.UUID) []string {
	t.Helper()
	var keys []string
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `
		SELECT coalesce(array_agg(key ORDER BY key), '{}') FROM (
			SELECT key FROM company_role_keys WHERE role_id = $1 UNION ALL SELECT key FROM group_role_keys WHERE role_id = $1) k`,
		role).Scan(&keys))
	return keys
}

// grantor is a person who may change the rights of a Jabatan: with the rights themselves in the Company mode, and with
// the one right of the Group in the Group mode.
func (m mode) grantor(t *testing.T, app *testkit.App, companyID uuid.UUID, held ...permission.Key) desk {
	t.Helper()
	keys := []permission.Key{m.read, m.grant}
	if m.name == companyMode.name {
		keys = append(keys, held...)
	}
	return m.desk(t, app, companyID, keys...)
}

func TestTheRightsOfAJabatanAreReplacedAndAudited(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.grantor(t, app, ptA, permission.AccountRead, permission.AccountWrite, permission.CompanyRead)
		role := app.NewCompanyRole(t, ptA, permission.CompanyRead, unknownKey)
		require.Equal(t, []string{"company:read"}, d.role(t, role).Keys, "an unknown stored key gives nothing")

		// The order and a repeated key do not matter.
		res := d.setKeys(t, role, rights(1, "duty_added", permission.AccountWrite, permission.AccountRead, permission.AccountRead))
		saved := answer[organization.CompanyRoleRightsDTO](t, res, http.StatusOK)

		require.Equal(t, []string{"account:read", "account:write"}, saved.Keys)
		require.Equal(t, int32(2), saved.Version)
		require.Equal(t, saved, d.role(t, role))
		require.Equal(t, []string{"account:read", "account:write"}, storedKeys(t, app.DB, role))
		require.Equal(t, 1, app.Count(t, `
			SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND company_id = $2 AND account_id = $3
			AND action = 'organization.role_keys_changed'
			AND details = '{"reason": "duty_added", "added_keys": ["account:read", "account:write"],
			                "removed_keys": ["company:read", "removed:write"]}'`, role, ptA, d.session.AccountID))

		same := answer[organization.CompanyRoleRightsDTO](t,
			d.setKeys(t, role, rights(2, "other", permission.AccountRead, permission.AccountWrite)), http.StatusOK)
		require.Equal(t, saved, same, "no difference writes nothing")
		require.Len(t, app.AuditActions(t, role), 1)
		testkit.RequireError(t, d.setKeys(t, role, rights(1, "other")), http.StatusConflict, apierror.CodeStaleVersion)
	})
}

func TestTheRightsPageShowsTheCatalogAndWhatTheActorMayGive(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	role := app.NewCompanyRole(t, ptA)
	grantable := func(d desk) (found []string) {
		for _, module := range d.role(t, role).Modules {
			for _, right := range slices.Concat(module.Levels, module.Actions) {
				if right.Grantable {
					found = append(found, right.Key)
				}
			}
		}
		return found
	}

	sari := companyMode.desk(t, app, ptA, permission.OrganizationRead, permission.OrganizationGrant)
	require.Equal(t, []string{"organization:read", "organization:grant"}, grantable(sari))
	require.Empty(t, grantable(groupMode.desk(t, app, ptA, groupMode.read)))
	require.Len(t, grantable(groupMode.desk(t, app, ptA, groupMode.read, groupMode.grant)), len(permission.All(permission.Company)))

	page := sari.role(t, role)
	require.Len(t, page.Modules, len(permission.Catalog(permission.Company)))
	structure := page.Modules[1]
	require.Equal(t, "Struktur Organisasi", structure.Label)
	require.Equal(t, []string{"organization:read", "organization:write"},
		[]string{structure.Levels[0].Key, structure.Levels[1].Key})
	require.Equal(t, []string{"organization:read"}, structure.Levels[1].Requires)
	require.Len(t, structure.Actions, 2)
	require.False(t, page.IsOwn)

	own := sari.role(t, ownRole(t, app.DB, sari.session.AccountID))
	require.True(t, own.IsOwn)
	require.Equal(t, 1, own.PeopleCount)
	require.False(t, own.Modules[1].Levels[0].Grantable, "nobody changes the own rights")
}

// Who may give which right, Company mode: AC8 (own Jabatan) and AC9 (a right that the actor does not hold).
func TestACompanyAdminMovesOnlyOwnRightsAndNeverInTheOwnJabatan(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	sari := companyMode.grantor(t, app, ptA, permission.OrganizationWrite)
	other := app.NewCompanyRole(t, ptA, permission.OrganizationRead)
	stronger := app.NewCompanyRole(t, ptA, permission.OrganizationRead, permission.OrganizationDelete)
	refused := func(role uuid.UUID, keys ...permission.Key) {
		before := storedKeys(t, app.DB, role)
		testkit.RequireError(t, sari.setKeys(t, role, rights(1, "other", keys...)), http.StatusForbidden, apierror.CodePermissionDenied)
		require.Equal(t, before, storedKeys(t, app.DB, role))
		require.Empty(t, app.AuditActions(t, role))
	}

	own := ownRole(t, app.DB, sari.session.AccountID)
	refused(own, permission.OrganizationRead, permission.OrganizationGrant)
	refused(own, permission.OrganizationRead, permission.OrganizationWrite, permission.OrganizationGrant) // also without a difference
	refused(other, permission.OrganizationRead, permission.OrganizationDelete)
	refused(stronger, permission.OrganizationRead) // to take is as strong as to give
	// A right that she does not hold and does not touch stays.
	res := sari.setKeys(t, stronger, rights(1, "other", permission.OrganizationRead, permission.OrganizationWrite, permission.OrganizationDelete))
	require.Equal(t, http.StatusOK, res.Status, "%s", res.Body)
}

// Who may give which right, Group mode: AC18.
func TestAGroupAdminGivesEachCompanyRightWithTheOneRightAndAReason(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	role := app.NewCompanyRole(t, ptA)
	in := rights(1, "first_setup", permission.All(permission.Company)...)

	without := groupMode.desk(t, app, ptA, groupMode.read, groupMode.write, groupMode.delete)
	testkit.RequireError(t, without.setKeys(t, role, in), http.StatusForbidden, apierror.CodePermissionDenied)

	rina := groupMode.desk(t, app, ptA, groupMode.read, groupMode.grant)
	for _, reason := range []any{nil, "", "karena"} {
		bad := body{"keys": []string{}, "version": 1, "reason": reason}
		if reason == nil {
			delete(bad, "reason")
		}
		body := testkit.RequireError(t, rina.setKeys(t, role, bad), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, "reason", body.Details[0].Path)
	}
	require.Empty(t, storedKeys(t, app.DB, role))
	require.Equal(t, http.StatusOK, rina.setKeys(t, role, in).Status)
	require.Len(t, storedKeys(t, app.DB, role), len(permission.All(permission.Company)))

	// BR8 holds in the Group mode too: the Jabatan that Rina holds in PT A.
	_, err := app.Owner.Exec(t.Context(),
		`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, ptA, rina.session.AccountID, role)
	require.NoError(t, err)
	testkit.RequireError(t, rina.setKeys(t, role, rights(2, "other")), http.StatusForbidden, apierror.CodePermissionDenied)
	require.True(t, rina.role(t, role).IsOwn)
}

func TestTheSystemRoleGivesEachRightInBothModesButNotToItself(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	system := app.System(t)
	for _, m := range []mode{companyMode, groupMode} {
		d := desk{app: app, mode: m, companyID: ptA, session: system}
		role := app.NewCompanyRole(t, ptA)
		res := d.setKeys(t, role, rights(1, "first_setup", permission.All(permission.Company)...))
		require.Equal(t, http.StatusOK, res.Status, "%s: %s", m.name, res.Body)
	}
	own := app.NewCompanyRole(t, ptA)
	_, err := app.Owner.Exec(t.Context(),
		`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, ptA, system.AccountID, own)
	require.NoError(t, err)
	d := desk{app: app, mode: companyMode, companyID: ptA, session: system}
	testkit.RequireError(t, d.setKeys(t, own, rights(1, "other", permission.AccountRead)), http.StatusForbidden, apierror.CodePermissionDenied)
}

func TestAWrongSetOfRightsIsRefusedAtItsField(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d, role := m.grantor(t, app, ptA, permission.All(permission.Company)[:3]...), app.NewCompanyRole(t, ptA)
		for name, keys := range map[string][]permission.Key{
			"unknown":                    {unknownKey},
			"of the Group":               {permission.AccountSetupRead},
			"a level without the lower":  {permission.AccountWrite},
			"an action without the read": {permission.AccountAccess},
		} {
			t.Run(name, func(t *testing.T) {
				refused := testkit.RequireError(t, d.setKeys(t, role, rights(1, "other", keys...)),
					http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
				require.Equal(t, "keys", refused.Details[0].Path)
			})
		}
		require.Empty(t, storedKeys(t, app.DB, role))
	})
}

// AC13, BR13
func TestARemovedRightIsClosedOnTheNextRequest(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	budi := companyMode.desk(t, app, ptA, permission.OrganizationRead, permission.OrganizationWrite)
	sari := companyMode.grantor(t, app, ptA, permission.OrganizationWrite)
	budi.addDivision(t, "HR", nil)

	res := sari.setKeys(t, ownRole(t, app.DB, budi.session.AccountID), rights(1, "duty_removed", permission.OrganizationRead))
	require.Equal(t, http.StatusOK, res.Status)

	testkit.RequireError(t, budi.do(t, http.MethodPost, "/divisions", body{"name": "Pajak"}), http.StatusForbidden, apierror.CodePermissionDenied)
	require.Equal(t, http.StatusOK, budi.do(t, http.MethodGet, "", nil).Status)
}

// The rights page shows 20 holders and counts all. The names come from the function of the wiring (N5).
func TestTheRightsPageShowsTheFirstTwentyHolders(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA := kit.NewCompany(t)
	role := kit.NewCompanyRole(t, ptA)
	var asked []uuid.UUID
	svc := newServiceWithNames(kit, func(_ context.Context, _ pgx.Tx, ids []uuid.UUID) (map[uuid.UUID]organization.Holder, error) {
		asked = ids
		names := map[uuid.UUID]organization.Holder{}
		for _, id := range ids[1:] { // the first one is unknown, so it is left out
			names[id] = organization.Holder{Name: "Contoh", Username: "abc"}
		}
		return names, nil
	})
	who := companyActor(t, kit, ptA)
	hold(t, kit, ptA, role)
	read := func(ctx context.Context) organization.CompanyRoleRightsDTO {
		page, err := svc.CompanyRole(ctx, who, ptA, role)
		require.NoError(t, err)
		return page
	}
	one := testkit.CountStatements(t.Context(), func(ctx context.Context) { read(ctx) })
	for range 21 {
		hold(t, kit, ptA, role)
	}

	var page organization.CompanyRoleRightsDTO
	many := testkit.CountStatements(t.Context(), func(ctx context.Context) { page = read(ctx) })

	require.Positive(t, one)
	require.Equal(t, one, many, "T09")
	require.Equal(t, 22, page.PeopleCount)
	require.Len(t, asked, 20)
	require.Len(t, page.Holders, 19)
	require.Equal(t, organization.RoleHolderDTO{AccountID: asked[1], Name: "Contoh", Username: "abc"}, page.Holders[0])
}

func setKeysAsync(t *testing.T, svc *organization.Service, who actor.Actor, companyID, role uuid.UUID, keys ...string) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := svc.SetCompanyRoleKeys(t.Context(), who, companyID, role, organization.RoleKeysInput{
			Keys: keys, Reason: organization.ReasonOther, Version: 1,
		})
		done <- err
	}()
	return done
}

func TestTenParallelChangesOfTheRightsSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	who, role := companyActor(t, kit, ptA, permission.AccountRead), kit.NewCompanyRole(t, ptA)

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = svc.SetCompanyRoleKeys(t.Context(), who, ptA, role, organization.RoleKeysInput{
				Keys: []string{"account:read"}, Reason: organization.ReasonOther, Version: 1,
			})
		})
	}
	wg.Wait()

	requireOneSuccess(t, errs, organization.ErrStaleVersion)
	require.Len(t, kit.AuditActions(t, role), 1)
}

// L001, S14: a holder transaction changes the state that the rule reads while the change waits for the Jabatan.
func TestAChangeOfRightsThatWaitedChecksTheActorAgain(t *testing.T) {
	for name, meanwhile := range map[string]string{
		"the actor lost the right":      `DELETE FROM company_role_keys WHERE role_id = (SELECT role_id FROM account_company_roles WHERE account_id = $1) AND $2::uuid IS NOT NULL`,
		"the actor left the Company":    `DELETE FROM account_company_roles WHERE account_id = $1 AND $2::uuid IS NOT NULL`,
		"the actor received the target": `UPDATE account_company_roles SET role_id = $2 WHERE account_id = $1`,
	} {
		t.Run(name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			svc, ptA := newService(kit), kit.NewCompany(t)
			who := companyActor(t, kit, ptA, permission.OrganizationGrant, permission.AccountRead)
			role := kit.NewCompanyRole(t, ptA)
			holder, err := kit.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer rollback(t, holder)
			// FOR SHARE is the lock of whoever gives the Jabatan.
			_, err = holder.Exec(t.Context(), `SELECT 1 FROM company_roles WHERE id = $1 FOR SHARE`, role)
			require.NoError(t, err)
			_, err = holder.Exec(t.Context(), meanwhile, who.AccountID, role)
			require.NoError(t, err)

			done := setKeysAsync(t, svc, who, ptA, role, "account:read")
			kit.WaitForLockWaiters(t, 1)
			require.NoError(t, holder.Commit(t.Context()))

			requireDenied(t, <-done)
			require.Empty(t, storedKeys(t, kit, role))
		})
	}
}
