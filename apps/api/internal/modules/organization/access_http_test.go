package organization_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// access is one operation of the module with its key, or its reference (T02).
type access struct {
	method, path string
	key          permission.Key
	reference    permission.Reference
	body         any
}

const anID = "019f0000-0000-7000-8000-000000000001"

// structureAccess are the operations with an address in each mode. The body passes the validation, so only the access
// can refuse the request.
func structureAccess(m mode) []access {
	return []access{
		{method: http.MethodGet, path: "", key: m.read},
		{method: http.MethodPost, path: "/divisions", key: m.write, body: body{"name": "HR"}},
		{method: http.MethodPatch, path: "/divisions/" + anID, key: m.write, body: body{"name": "HR", "version": 1}},
		{method: http.MethodDelete, path: "/divisions/" + anID, key: m.delete},
		{method: http.MethodPost, path: "/roles", key: m.write, body: body{"division_id": anID, "position_id": anID}},
		{method: http.MethodDelete, path: "/roles/" + anID, key: m.delete},
		{method: http.MethodGet, path: "/roles/" + anID, key: m.read},
		{method: http.MethodPut, path: "/roles/" + anID + "/keys", key: m.grant, body: rights(1, "other")},
		{method: http.MethodGet, path: "/roles/options", reference: permission.RefCompanyRole},
	}
}

func groupAccess() []access {
	pair := body{"source_company_id": anID, "target_company_id": uuid.Max()}
	return []access{
		{method: http.MethodPost, path: copyPath + "/preview", key: groupMode.write, body: pair},
		{method: http.MethodPost, path: copyPath, key: groupMode.write, body: body{
			"source_company_id": anID, "target_company_id": uuid.Max(), "fingerprint": strings.Repeat("a", 64), "include_keys": false,
		}},
		{method: http.MethodGet, path: positionsPath, key: groupMode.read},
		{method: http.MethodPost, path: positionsPath, key: groupMode.write, body: body{"name": "Manager"}},
		{method: http.MethodPatch, path: positionsPath + "/" + anID, key: groupMode.write, body: body{"name": "Manager", "version": 1}},
		{method: http.MethodPut, path: positionsPath + "/order", key: groupMode.write, body: body{"positions": []body{{"id": anID, "version": 1}}}},
		{method: http.MethodDelete, path: positionsPath + "/" + anID, key: groupMode.delete},
		{method: http.MethodGet, path: groupRolesPath, key: permission.GroupRoleRead},
		{method: http.MethodPost, path: groupRolesPath, key: permission.GroupRoleWrite, body: body{"name": "HR Pusat"}},
		{method: http.MethodGet, path: groupRolesPath + "/" + anID, key: permission.GroupRoleRead},
		{method: http.MethodPatch, path: groupRolesPath + "/" + anID, key: permission.GroupRoleWrite, body: body{"name": "HR", "version": 1}},
		{method: http.MethodPut, path: groupRolesPath + "/" + anID + "/keys", key: permission.GroupRoleGrant, body: rights(1, "other")},
		{method: http.MethodDelete, path: groupRolesPath + "/" + anID, key: permission.GroupRoleDelete},
		{method: http.MethodGet, path: groupRolesPath + "/options", reference: permission.RefGroupRole},
	}
}

func allAccess(companyID uuid.UUID) (company, group []access) {
	company, group = structureAccess(companyMode), slices.Concat(structureAccess(groupMode), groupAccess())
	for i := range company {
		company[i].path = companyMode.base(companyID) + company[i].path
	}
	for i := range structureAccess(groupMode) {
		group[i].path = groupMode.base(companyID) + group[i].path
	}
	return company, group
}

// opened reports whether the key alone opens the operation.
func (a access) opened(key permission.Key) bool {
	return key == a.key || a.reference != "" && permission.Opens([]permission.Key{key}, a.reference)
}

// S01, S20, AC3: each key alone, against each operation. A refusal is 403; any other answer means that the access passed.
func TestEachOperationOpensWithItsKeyOnly(t *testing.T) {
	kit := testkit.NewApp(t)
	ptA := kit.NewCompany(t)
	company, group := allAccess(ptA)
	employee := kit.Employee(t, ptA, kit.NewEmployee(t, ptA)).Token
	check := func(t *testing.T, operations []access, scope permission.Scope, signIn func(key permission.Key) string) {
		t.Helper()
		for _, key := range permission.All(scope) {
			token := signIn(key)
			for _, one := range operations {
				res := kit.Do(t, testkit.Request{Method: one.method, Path: one.path, Token: token, CompanyID: ptA, Body: one.body})
				if one.opened(key) {
					require.NotContains(t, []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError}, res.Status,
						"%s %s with %s: %s", one.method, one.path, key, res.Body)
					continue
				}
				require.Equal(t, http.StatusForbidden, res.Status, "%s %s with %s", one.method, one.path, key)
			}
		}
	}
	check(t, company, permission.Company, func(key permission.Key) string { return kit.HR(t, ptA, key).Token })
	check(t, group, permission.Group, func(key permission.Key) string { return kit.Group(t, key).Token })
	// A Company key opens no Group operation, and a Group key opens no Company (ADR 0008).
	ofCompany, ofGroup := kit.HR(t, ptA, permission.All(permission.Company)...).Token, kit.Group(t, permission.All(permission.Group)...).Token
	for _, one := range group {
		res := kit.Do(t, testkit.Request{Method: one.method, Path: one.path, Token: ofCompany, Body: one.body})
		testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
	}
	for _, one := range company {
		res := kit.Do(t, testkit.Request{Method: one.method, Path: one.path, Token: ofGroup, CompanyID: ptA, Body: one.body})
		testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
	for _, one := range slices.Concat(company, group) {
		for _, token := range []string{"", employee} {
			res := kit.Do(t, testkit.Request{Method: one.method, Path: one.path, Token: token, CompanyID: ptA, Body: one.body})
			testkit.RequireError(t, res, http.StatusUnauthorized, apierror.CodeUnauthenticated)
		}
	}
}

// The table above must name every operation, or a new one has no access test.
func TestEveryOperationOfTheModuleIsInTheAccessTable(t *testing.T) {
	company, group := allAccess(uuid.Nil())
	var tested []string
	for _, one := range slices.Concat(company, group) {
		path := strings.ReplaceAll(one.path, anID, "{id}")
		tested = append(tested, one.method+" "+strings.ReplaceAll(path, uuid.Nil().String(), "{company_id}"))
	}
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	var declared []string
	for path, item := range wired.API.OpenAPI().Paths {
		for method, operation := range map[string]*huma.Operation{
			"GET": item.Get, "POST": item.Post, "PUT": item.Put, "PATCH": item.Patch, "DELETE": item.Delete,
		} {
			if operation != nil && slices.Contains(operation.Tags, "organization") {
				declared = append(declared, method+" "+path)
			}
		}
	}
	require.ElementsMatch(t, declared, tested)
}

// AB1, S09: the rows of PT B through the address of PT A, and an inactive or unknown Company in the Group mode.
func TestARowOfAnotherCompanyIsNotFound(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
		d := m.desk(t, kit, ptA, m.read, m.write, m.delete, m.grant)
		division, role := kit.NewDivision(t, ptB), kit.NewCompanyRole(t, ptB)

		for _, one := range structureAccess(m) {
			if !strings.Contains(one.path, anID) {
				continue
			}
			id := division
			if strings.HasPrefix(one.path, "/roles/") {
				id = role
			}
			res := d.do(t, one.method, strings.ReplaceAll(one.path, anID, id.String()), one.body)
			testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
		}
		require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM divisions WHERE id = $1 AND version = 1`, division))
		require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM company_roles WHERE id = $1 AND version = 1`, role))
		require.Empty(t, kit.AuditActions(t, division))
	})
}

func TestTheGroupModeWorksInAnActiveCompanyOnly(t *testing.T) {
	kit := testkit.NewApp(t)
	inactive := kit.NewCompany(t)
	deactivate(t, kit.DB, inactive)
	for _, companyID := range []uuid.UUID{inactive, uuid.NewV7(), uuid.Nil()} {
		d := groupMode.desk(t, kit, companyID, groupMode.read, groupMode.write, groupMode.delete, groupMode.grant)
		for _, one := range structureAccess(groupMode) {
			testkit.RequireError(t, d.do(t, one.method, one.path, one.body), http.StatusNotFound, apierror.CodeNotFound)
		}
	}
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM divisions`))
}

// S09: the actor of a Company is bound to it, also when a handler would pass another Company.
func TestAnActorOfACompanyReachesNoOtherCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA, ptB := newService(kit), kit.NewCompany(t), kit.NewCompany(t)
	_, err := svc.Structure(t.Context(), companyActor(t, kit, ptA), ptB)
	require.ErrorIs(t, err, organization.ErrCompanyNotFound)
}
