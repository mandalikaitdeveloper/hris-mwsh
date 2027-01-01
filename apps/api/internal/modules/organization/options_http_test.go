package organization_test

import (
	"net/http"
	"net/url"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func namedRole(t *testing.T, kit *testkit.DB, companyID uuid.UUID, division, position string, keys ...permission.Key) uuid.UUID {
	t.Helper()
	id := kit.NewCompanyRole(t, companyID, keys...)
	_, err := kit.Owner.Exec(t.Context(),
		`UPDATE divisions SET name = $2 WHERE id = (SELECT division_id FROM company_roles WHERE id = $1)`, id, division)
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(),
		`UPDATE positions SET name = $2 WHERE id = (SELECT position_id FROM company_roles WHERE id = $1)`, id, position)
	require.NoError(t, err)
	return id
}

func (d desk) options(t *testing.T, query string) []organization.RoleOption {
	t.Helper()
	res := d.do(t, http.MethodGet, "/roles/options"+query, nil)
	return answer[organization.RoleOptionList](t, res, http.StatusOK).Items
}

// AC7, BR9: a person with only the right for people gets each Jabatan whose rights that person may give, and the page
// of the structure stays closed.
func TestTheOptionsOfferOnlyAJabatanThatTheActorMayGive(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	empty := namedRole(t, app.DB, ptA, "Gudang", "Staff", unknownKey)
	weak := namedRole(t, app.DB, ptA, "HR", "Manager", permission.AccountRead)
	strong := namedRole(t, app.DB, ptA, "Keuangan", "Direktur", permission.CompanyWrite)
	namedRole(t, app.DB, app.NewCompany(t), "Asing", "Lain")
	option := func(id uuid.UUID, label string) organization.RoleOption {
		return organization.RoleOption{ID: id, Label: label}
	}

	sari := companyMode.desk(t, app, ptA, permission.AccountRead, permission.AccountWrite)
	require.Equal(t, []organization.RoleOption{option(empty, "Gudang · Staff"), option(weak, "HR · Manager")},
		sari.options(t, "?ids="+empty.String()+","+weak.String()+","+strong.String()))
	require.Equal(t, []organization.RoleOption{option(weak, "HR · Manager")}, sari.options(t, "?q="+url.QueryEscape("hr · MAN")))
	require.JSONEq(t, `{"items": []}`, string(sari.do(t, http.MethodGet, "/roles/options?q=keuangan", nil).Body))
	testkit.RequireError(t, sari.do(t, http.MethodGet, "", nil), http.StatusForbidden, apierror.CodePermissionDenied)

	helper := groupMode.desk(t, app, ptA, permission.AccountSetupWrite)
	require.Equal(t, []organization.RoleOption{option(empty, "Gudang · Staff")}, helper.options(t, ""))
	rina := groupMode.desk(t, app, ptA, permission.AccountSetupWrite, permission.OrganizationSetupGrant)
	require.Equal(t, []organization.RoleOption{option(strong, "Keuangan · Direktur")}, rina.options(t, "?q=keu"))
	testkit.RequireError(t, helper.do(t, http.MethodGet, "", nil), http.StatusForbidden, apierror.CodePermissionDenied)
	require.JSONEq(t, `{"items": [{"id": "`+strong.String()+`", "label": "Keuangan · Direktur", "hint": ""}]}`,
		string(rina.do(t, http.MethodGet, "/roles/options?q=keu", nil).Body), "exactly three fields")
}

func TestTheOptionsHoldAtMostTwentyRows(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	for range 21 {
		app.NewCompanyRole(t, ptA)
	}
	require.Len(t, companyMode.desk(t, app, ptA, permission.AccountRead).options(t, ""), 20)
	res := groupMode.desk(t, app, app.NewCompany(t), permission.AccountSetupRead).do(t, http.MethodGet, "/roles/options?q="+url.QueryEscape(string(make([]rune, 65))), nil)
	testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}

func TestTheGroupRoleOptionsLeaveOutTheSystemRoleAndStrongerRoles(t *testing.T) {
	app := testkit.NewApp(t)
	empty := app.NewGroupRole(t)
	weak := app.NewGroupRole(t, permission.AccountSetupRead)
	app.NewGroupRole(t, permission.GroupRoleGrant)
	c := caller{app: app, token: app.Group(t, permission.AccountSetupRead, permission.AccountSetupWrite).Token}
	found := map[uuid.UUID]bool{}
	list := answer[organization.RoleOptionList](t, c.do(t, http.MethodGet, groupRolesPath+"/options", nil), http.StatusOK)
	for _, one := range list.Items {
		found[one.ID] = true
	}
	require.True(t, found[empty] && found[weak])
	require.Len(t, found, 3, "and the role of the actor, which somebody else may get")

	named := answer[organization.RoleOptionList](t, c.do(t, http.MethodGet, groupRolesPath+"/options?q="+weak.String(), nil), http.StatusOK)
	require.Equal(t, []organization.RoleOption{{ID: weak, Label: "Role " + weak.String()}}, named.Items)
}

// S15
func TestTheOptionsAreLimitedPerAccountAndPerAddress(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	refused := func(d desk) {
		testkit.RequireError(t, d.do(t, http.MethodGet, "/roles/options", nil), http.StatusTooManyRequests, apierror.CodeRateLimited)
	}
	// Five people at one address use its 600 places. Each one has 120.
	for range 5 {
		d := companyMode.desk(t, app, ptA, permission.AccountRead)
		for range 120 {
			require.Equal(t, http.StatusOK, d.do(t, http.MethodGet, "/roles/options", nil).Status)
		}
		refused(d)
	}
	refused(companyMode.desk(t, app, ptA, permission.AccountRead))

	down := testkit.NewApp(t, testkit.WithRedisDown())
	res := companyMode.desk(t, down, down.NewCompany(t), permission.AccountRead).do(t, http.MethodGet, "/roles/options", nil)
	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
}
