package organization_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type body = map[string]any

// mode is one of the two addresses of a structure operation. The same rules hold in both, so most tests run in both.
type mode struct {
	name                       string
	read, write, delete, grant permission.Key
	base                       func(companyID uuid.UUID) string
	// signIn opens a session that holds the keys of this mode and can work in the Company.
	signIn func(t *testing.T, app *testkit.App, companyID uuid.UUID, keys ...permission.Key) testkit.Session
}

var companyMode = mode{
	name: "Company mode",
	read: permission.OrganizationRead, write: permission.OrganizationWrite,
	delete: permission.OrganizationDelete, grant: permission.OrganizationGrant,
	base: func(uuid.UUID) string { return "/hr/organization" },
	signIn: func(t *testing.T, app *testkit.App, companyID uuid.UUID, keys ...permission.Key) testkit.Session {
		t.Helper()
		return app.HR(t, companyID, keys...)
	},
}

var groupMode = mode{
	name: "Group mode",
	read: permission.OrganizationSetupRead, write: permission.OrganizationSetupWrite,
	delete: permission.OrganizationSetupDelete, grant: permission.OrganizationSetupGrant,
	base: func(companyID uuid.UUID) string { return "/hr/group/companies/" + companyID.String() + "/organization" },
	signIn: func(t *testing.T, app *testkit.App, _ uuid.UUID, keys ...permission.Key) testkit.Session {
		t.Helper()
		return app.Group(t, keys...)
	},
}

func inBothModes(t *testing.T, test func(t *testing.T, m mode)) {
	t.Helper()
	for _, m := range []mode{companyMode, groupMode} {
		t.Run(m.name, func(t *testing.T) { test(t, m) })
	}
}

// desk calls the operations of one Company as one person.
type desk struct {
	app       *testkit.App
	mode      mode
	companyID uuid.UUID
	session   testkit.Session
}

func (m mode) desk(t *testing.T, app *testkit.App, companyID uuid.UUID, keys ...permission.Key) desk {
	t.Helper()
	return desk{app: app, mode: m, companyID: companyID, session: m.signIn(t, app, companyID, keys...)}
}

func (d desk) do(t *testing.T, method, path string, in any) testkit.Response {
	t.Helper()
	return d.app.Do(t, testkit.Request{
		Method: method, Path: d.mode.base(d.companyID) + path, Token: d.session.Token, CompanyID: d.companyID, Body: in,
	})
}

func (d desk) structure(t *testing.T) organization.OrganizationDTO {
	t.Helper()
	return answer[organization.OrganizationDTO](t, d.do(t, http.MethodGet, "", nil), http.StatusOK)
}

// divisions returns the Divisions that the test made through the API. The kit calls its own ones "Divisi …".
func (d desk) divisions(t *testing.T) []organization.DivisionDTO {
	t.Helper()
	return slices.DeleteFunc(d.structure(t).Divisions, func(one organization.DivisionDTO) bool {
		return strings.HasPrefix(one.Name, "Divisi ")
	})
}

func (d desk) addRole(t *testing.T, divisionID, positionID uuid.UUID) organization.CompanyRoleDTO {
	t.Helper()
	res := d.do(t, http.MethodPost, "/roles", body{"division_id": divisionID, "position_id": positionID})
	return answer[organization.CompanyRoleDTO](t, res, http.StatusCreated)
}

func (d desk) addDivision(t *testing.T, name string, parent *uuid.UUID) organization.DivisionDTO {
	t.Helper()
	res := d.do(t, http.MethodPost, "/divisions", body{"name": name, "parent_id": parent})
	return answer[organization.DivisionDTO](t, res, http.StatusCreated)
}

func answer[T any](t *testing.T, res testkit.Response, status int) T {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	return testkit.JSON[T](t, res)
}

func newService(kit *testkit.DB) *organization.Service {
	return newServiceWithNames(kit, noNames)
}

// noNames knows no Account, as the wiring before the operations for people.
func noNames(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]organization.Holder, error) {
	return map[uuid.UUID]organization.Holder{}, nil
}

func newServiceWithNames(kit *testkit.DB, names organization.HolderNames) *organization.Service {
	return organization.New(organization.Deps{
		Pool: kit.App, Companies: companies.New(companies.Deps{Pool: kit.App}), HolderNames: names,
	})
}

// companyActor is a person who holds a Jabatan with the keys in the Company, for a service test.
func companyActor(t *testing.T, kit *testkit.DB, companyID uuid.UUID, keys ...permission.Key) actor.Actor {
	t.Helper()
	accountID := kit.NewAccount(t)
	kit.GiveCompanyRole(t, accountID, companyID, keys...)
	return actor.Actor{AccountID: accountID, CompanyID: companyID, Audience: actor.AudienceHR}.WithKeys(keys...)
}

func groupActor(t *testing.T, kit *testkit.DB, keys ...permission.Key) actor.Actor {
	t.Helper()
	accountID := kit.NewAccount(t)
	kit.GiveGroupRole(t, accountID, keys...)
	return actor.Actor{AccountID: accountID, Audience: actor.AudienceHR}.WithKeys(keys...)
}

func deactivate(t *testing.T, kit *testkit.DB, companyID uuid.UUID) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, companyID)
	require.NoError(t, err)
}
