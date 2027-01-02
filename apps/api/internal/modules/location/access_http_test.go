package location_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// access is one operation of the module with its key (T02).
type access struct {
	method, path string
	key          permission.Key
	body         any
}

const (
	anID = "019f0000-0000-7000-8000-000000000001"
	// anImportID differs from anID: an import has no Company in its address, so the Company tests leave it out.
	anImportID = "019f0000-0000-7000-8000-000000000002"
)

// moduleAccess are the operations with an address in each mode. The input passes the validation, so only the access can
// refuse the request.
func moduleAccess(m mode) []access {
	return []access{
		{method: http.MethodGet, path: "", key: m.read},
		{method: http.MethodPost, path: "", key: m.write, body: newBody("A-1")},
		{method: http.MethodGet, path: "/" + anID, key: m.read},
		{method: http.MethodPut, path: "/" + anID, key: m.write, body: with(newBody("A-1"), body{"version": 1})},
		{method: http.MethodPost, path: "/" + anID + "/deactivate", key: m.write, body: body{"version": 1}},
		{method: http.MethodPost, path: "/" + anID + "/activate", key: m.write, body: body{"version": 1}},
		{method: http.MethodDelete, path: "/" + anID + "?version=1", key: m.delete},
		{method: http.MethodGet, path: "/places?q=Jalan", key: m.write},
		{method: http.MethodGet, path: "/places/at?latitude=-6.2&longitude=106.8", key: m.write},
		{method: http.MethodGet, path: "/regions?q=Gambir", key: m.write},
	}
}

// importAccess are the operations of the CSV import, below the import address of a mode. An upload needs a multipart
// body, so the table sends none: the access is refused or passed before the body.
func importAccess(m mode) []access {
	return []access{
		{method: http.MethodGet, path: "/template", key: m.imports},
		{method: http.MethodGet, path: "/columns", key: m.imports},
		{method: http.MethodPost, path: "", key: m.imports},
		{method: http.MethodGet, path: "/" + anImportID, key: m.imports},
		{method: http.MethodPost, path: "/" + anImportID + "/start", key: m.imports, body: body{"existing": "skip"}},
		{method: http.MethodGet, path: "/" + anImportID + "/rows", key: m.imports},
	}
}

func allAccess(companyID uuid.UUID) (company, group []access) {
	company, group = moduleAccess(companyMode), moduleAccess(groupMode)
	for i := range company {
		company[i].path = companyMode.base(companyID) + company[i].path
	}
	for i := range group {
		group[i].path = groupMode.base(companyID) + group[i].path
	}
	for _, one := range importAccess(companyMode) {
		one.path = companyMode.importBase + one.path
		company = append(company, one)
	}
	for _, one := range importAccess(groupMode) {
		one.path = groupMode.importBase + one.path
		group = append(group, one)
	}
	return company, group
}

// S01, S20, AC12: each key alone, against each operation. A refusal is 403; any other answer means that the access passed.
func TestEachOperationOpensWithItsKeyOnly(t *testing.T) {
	kit := testkit.NewApp(t)
	ptA := kit.NewCompany(t)
	company, group := allAccess(ptA)
	employee := kit.Employee(t, ptA, kit.NewEmployee(t, ptA)).Token
	check := func(operations []access, scope permission.Scope, signIn func(key permission.Key) string) {
		for _, key := range permission.All(scope) {
			token := signIn(key)
			for _, one := range operations {
				request := testkit.Request{Method: one.method, Path: one.path, Token: token, CompanyID: ptA}
				// Without the key there is no body: 403 and not 422 shows that the key is checked before the input.
				if key == one.key {
					request.Body = one.body
				}
				res := kit.Do(t, request)
				if key == one.key {
					require.NotContains(t, []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError}, res.Status,
						"%s %s with %s: %s", one.method, one.path, key, res.Body)
					continue
				}
				testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
			}
		}
	}
	check(company, permission.Company, func(key permission.Key) string { return kit.HR(t, ptA, key).Token })
	check(group, permission.Group, func(key permission.Key) string { return kit.Group(t, key).Token })
	// A Company key opens no Group operation, and a Group key opens no Company (ADR 0008).
	ofCompany, ofGroup := kit.HR(t, ptA, permission.All(permission.Company)...).Token, kit.Group(t, permission.All(permission.Group)...).Token
	for _, one := range group {
		res := kit.Do(t, testkit.Request{Method: one.method, Path: one.path, Token: ofCompany})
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
		path, _, _ := strings.Cut(strings.ReplaceAll(one.path, anID, "{location_id}"), "?")
		path = strings.ReplaceAll(path, anImportID, "{import_id}")
		tested = append(tested, one.method+" "+strings.ReplaceAll(path, uuid.Nil().String(), "{company_id}"))
	}
	wired, err := app.New(app.Deps{})
	require.NoError(t, err)
	var declared []string
	for path, item := range wired.API.OpenAPI().Paths {
		for method, operation := range map[string]*huma.Operation{
			"GET": item.Get, "POST": item.Post, "PUT": item.Put, "PATCH": item.Patch, "DELETE": item.Delete,
		} {
			if operation != nil && slices.Contains(operation.Tags, "location") {
				declared = append(declared, method+" "+path)
			}
		}
	}
	require.ElementsMatch(t, declared, tested)
}

// AC1, AB1, S09: a Location of PT B through the address of PT A, in both modes.
func TestALocationOfAnotherCompanyIsNotFound(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
		foreign := m.admin(t, kit, ptB).add(t, newBody("B-1"))
		d := m.admin(t, kit, ptA)

		for _, one := range moduleAccess(m) {
			if !strings.Contains(one.path, anID) {
				continue
			}
			res := d.do(t, one.method, strings.ReplaceAll(one.path, anID, foreign.ID.String()), one.body)
			testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
		}
		require.Empty(t, d.list(t, "").Items)
		require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM locations WHERE id = $1 AND version = 1`, foreign.ID))
		require.Equal(t, []string{"location.added"}, kit.AuditActions(t, foreign.ID))
	})
}

func TestTheGroupModeWorksInAnActiveCompanyOnly(t *testing.T) {
	kit := testkit.NewApp(t)
	inactive := kit.NewCompany(t)
	_, err := kit.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, inactive)
	require.NoError(t, err)
	for _, companyID := range []uuid.UUID{inactive, uuid.NewV7(), uuid.Nil()} {
		d := groupMode.admin(t, kit, companyID)
		for _, one := range moduleAccess(groupMode) {
			testkit.RequireError(t, d.do(t, one.method, one.path, one.body), http.StatusNotFound, apierror.CodeNotFound)
		}
	}
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM locations`))
}

// T10: the owner of the tables passes every policy here, so only the filter of each query keeps the Companies apart (S09).
// The HTTP tests prove the same as hris_app, with the policies. S09 also binds the actor of a Company to it.
func TestTheQueriesKeepTheCompaniesApartWithoutThePolicies(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA, ptB := newService(t, kit), kit.NewCompany(t), kit.NewCompany(t)
	who := companyActor(t, kit, ptA, permission.All(permission.Company)...)
	in := location.LocationInput{Code: "A-1", Name: "Satu", Kind: "office", Address: "Jalan Contoh 1", DistrictCode: "31.71.01"}
	own, err := svc.Add(t.Context(), who, ptA, in)
	require.NoError(t, err)
	foreign, err := svc.Add(t.Context(), companyActor(t, kit, ptB), ptB, in) // the same code and name are free in PT B
	require.NoError(t, err)

	page, err := svc.List(t.Context(), who, ptA, location.ListInput{Limit: 20})
	require.NoError(t, err)
	require.Equal(t, []location.LocationDTO{own}, page.Items)

	_, err = svc.Get(t.Context(), who, ptA, foreign.ID)
	require.ErrorIs(t, err, location.ErrNotFound)
	_, err = svc.Change(t.Context(), who, ptA, foreign.ID, location.LocationChange{LocationInput: in, Version: 1})
	require.ErrorIs(t, err, location.ErrNotFound)
	_, err = svc.Deactivate(t.Context(), who, ptA, foreign.ID, 1)
	require.ErrorIs(t, err, location.ErrNotFound)
	_, err = svc.Activate(t.Context(), who, ptA, foreign.ID, 1)
	require.ErrorIs(t, err, location.ErrNotFound)
	require.ErrorIs(t, svc.Delete(t.Context(), who, ptA, foreign.ID, 1), location.ErrNotFound)

	_, err = svc.Get(t.Context(), who, ptB, foreign.ID)
	require.ErrorIs(t, err, location.ErrCompanyNotFound)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM locations WHERE id = $1 AND version = 1 AND status = 'active'`, foreign.ID))
}
