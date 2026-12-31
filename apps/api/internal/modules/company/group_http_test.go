package company_test

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func TestTheGroupHasNoNameUntilTheFirstSave(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	require.Equal(t, company.GroupProfileDTO{}, decode[company.GroupProfileDTO](t, rina.get(t, groupProfile), http.StatusOK))

	first := decode[company.GroupProfileDTO](t, rina.do(t, http.MethodPut, groupProfile, body{"name": " Grup Contoh ", "version": 0}), http.StatusOK)
	require.Equal(t, "Grup Contoh", *first.Name)
	require.Equal(t, int32(1), first.Version)
	second := decode[company.GroupProfileDTO](t, rina.do(t, http.MethodPut, groupProfile, body{"name": "Grup Baru", "version": 1}), http.StatusOK)
	require.Equal(t, second, decode[company.GroupProfileDTO](t, rina.get(t, groupProfile), http.StatusOK))

	for _, version := range []int{0, 1, 3} {
		res := rina.do(t, http.MethodPut, groupProfile, body{"name": "Grup Lama", "version": version})
		testkit.RequireError(t, res, http.StatusConflict, apierror.CodeStaleVersion)
	}
	require.Equal(t, second, decode[company.GroupProfileDTO](t, rina.get(t, groupProfile), http.StatusOK))
	// A Group change has no Company, and no value enters the log.
	require.Equal(t, 2, app.Count(t, `
		SELECT count(*) FROM audit_logs
		WHERE action = 'company.group_renamed' AND company_id IS NULL AND entity_id = $1
		  AND account_id IS NOT NULL AND changed = '{name}' AND details = '{}'`, uuid.Nil()))
}

// AC2: a difference of capitals makes no new code (BR2).
func TestATakenCodeIsRefusedAtItsField(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	rina.add(t, "PTA", "PT A")
	other := rina.add(t, "PTB", "PT B")

	for _, res := range []testkit.Response{
		rina.do(t, http.MethodPost, companies, body{"code": "pta", "name": "PT Lain"}),
		rina.do(t, http.MethodPatch, detail(other.ID), body{"code": "Pta", "version": 1}),
	} {
		found := testkit.RequireError(t, res, http.StatusConflict, apierror.CodeCodeTaken)
		require.Equal(t, "code", found.Details[0].Path)
		require.Equal(t, "taken", found.Details[0].Code)
	}
	require.Equal(t, 2, app.Count(t, `SELECT count(*) FROM companies`))
	require.Equal(t, other, decode[company.CompanyDTO](t, rina.get(t, detail(other.ID)), http.StatusOK))
	require.Equal(t, 2, app.Count(t, `SELECT count(*) FROM audit_logs`), "a refused change leaves no entry")
}

// The session and the setup read every Company, so their number has a limit (S22). An inactive one counts too.
func TestTheGroupHoldsAtMost100Companies(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	addCompanies(t, app.DB, 98)
	newCompany(t, app.DB, "OFF", "PT Tutup", "inactive")
	rina.add(t, "PTZ", "PT Z")

	res := rina.do(t, http.MethodPost, companies, body{"code": "PTX", "name": "PT X"})

	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeLimitReached)
	require.Equal(t, 100, app.Count(t, `SELECT count(*) FROM companies`))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs`))
}

func TestANewCompanyIsActiveAndHoldsItsTrimmedProfile(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)

	added := decode[company.CompanyDTO](t, rina.do(t, http.MethodPost, companies, body{
		"code": " PTA ", "name": " PT A ", "address": " Jalan Contoh 1\nJakarta ", "phone": " 021 555 ", "email": " info@contoh.test ",
	}), http.StatusCreated)

	require.Equal(t, "PTA", added.Code)
	require.Equal(t, "PT A", added.Name)
	require.Equal(t, "Jalan Contoh 1\nJakarta", *added.Address)
	require.Equal(t, "021 555", *added.Phone)
	require.Equal(t, "info@contoh.test", *added.Email)
	require.Equal(t, "active", added.Status)
	require.Equal(t, int32(1), added.Version)
	require.Equal(t, added, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))
	bare := rina.add(t, "PTB", "PT B")
	require.Nil(t, bare.Address)
	require.Nil(t, bare.Phone)
	require.Nil(t, bare.Email)
	require.Equal(t, 1, app.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'company.added' AND company_id = $1 AND entity_id = $1`, added.ID))
}

// AC7, the part of this module: a Group right prepares the Company and opens no daily work (BR7).
func TestANewCompanyOpensForTheSystemRoleOnly(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	added := rina.add(t, "PTC", "PT C")
	system := client{app: app, token: app.System(t).Token, company: added.ID}

	require.Equal(t, http.StatusOK, rina.get(t, detail(added.ID)).Status)
	rina.company = added.ID
	testkit.RequireError(t, rina.get(t, ownProfile), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, http.StatusOK, system.get(t, ownProfile).Status)
}

func TestAChangeKeepsMissingFieldsAndAnEmptyTextRemovesOne(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	added := decode[company.CompanyDTO](t, rina.do(t, http.MethodPost, companies, body{
		"code": "PTA", "name": "PT A", "address": "Jalan Contoh 1", "phone": "021 555", "email": "info@contoh.test",
	}), http.StatusCreated)

	changed := decode[company.CompanyDTO](t, rina.do(t, http.MethodPatch, detail(added.ID), body{
		"code": "PTZ", "name": "PT A", "phone": "  ", "email": nil, "version": 1, // null is a missing field
	}), http.StatusOK)

	want := added
	want.Code, want.Phone, want.Version, want.UpdatedAt = "PTZ", nil, 2, changed.UpdatedAt
	require.Equal(t, want, changed)
	require.True(t, changed.UpdatedAt.After(added.UpdatedAt))
	// The name was sent without a change, so the entry does not name it.
	require.Equal(t, 1, app.Count(t, `
		SELECT count(*) FROM audit_logs
		WHERE action = 'company.changed' AND company_id = $1 AND entity_id = $1 AND changed = '{code,phone}' AND details = '{}'`, added.ID))
	testkit.RequireError(t, rina.do(t, http.MethodPatch, detail(added.ID), body{"name": "PT Lama", "version": 1}),
		http.StatusConflict, apierror.CodeStaleVersion)
	require.Equal(t, changed, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))
}

// A form that is saved without a change must not make another open form stale or fill the log.
func TestAChangeWithoutANewValueKeepsTheVersionAndWritesNoEntry(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	added := decode[company.CompanyDTO](t, rina.do(t, http.MethodPost, companies, body{
		"code": "PTA", "name": "PT A", "address": "Jalan Contoh 1",
	}), http.StatusCreated)
	sari := companyAdmin(t, app, added.ID)
	same := body{"name": " PT A ", "address": "Jalan Contoh 1", "phone": "", "version": 1}

	for _, res := range []testkit.Response{
		rina.do(t, http.MethodPatch, detail(added.ID), body{"code": "PTA", "version": 1}),
		rina.do(t, http.MethodPatch, detail(added.ID), same),
		rina.do(t, http.MethodPatch, detail(added.ID), body{"version": 1}),
		sari.do(t, http.MethodPatch, ownProfile, same),
	} {
		require.Equal(t, added, decode[company.CompanyDTO](t, res, http.StatusOK))
	}
	testkit.RequireError(t, rina.do(t, http.MethodPatch, detail(added.ID), body{"name": "PT A", "version": 2}),
		http.StatusConflict, apierror.CodeStaleVersion)
	require.Equal(t, added, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))
	require.Equal(t, []string{"company.added"}, app.AuditActions(t, added.ID))

	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(added.ID)+"/deactivate", body{"reason": "other", "version": 1}).Status)
	testkit.RequireError(t, rina.do(t, http.MethodPatch, detail(added.ID), body{"name": "PT A", "version": 2}),
		http.StatusConflict, apierror.CodeInvalidState)
}

func TestAnUnknownCompanyIsNotFound(t *testing.T) {
	app := testkit.NewApp(t)
	rina, id := groupAdmin(t, app), uuid.NewV7()

	for _, res := range []testkit.Response{
		rina.get(t, detail(id)),
		rina.do(t, http.MethodPatch, detail(id), body{"name": "PT X", "version": 1}),
		rina.do(t, http.MethodPost, detail(id)+"/deactivate", body{"reason": "other", "version": 1}),
		rina.do(t, http.MethodPost, detail(id)+"/activate", body{"reason": "other", "version": 1}),
	} {
		testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
	require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs`))
}

// AC5: the status closes both apps at the next request, and the data stays (BR5).
func TestAnInactiveCompanyIsClosedToEverybodyUntilItsActivation(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	added := rina.add(t, "PTB", "PT B")
	hr := companyAdmin(t, app, added.ID)
	employee := client{app: app, token: app.Employee(t, added.ID, app.NewEmployee(t, added.ID)).Token}
	system := client{app: app, token: app.System(t).Token, company: added.ID}
	requireStatus := func(hrStatus, employeeStatus int) {
		t.Helper()
		require.Equal(t, hrStatus, hr.get(t, ownProfile).Status)
		require.Equal(t, hrStatus, system.get(t, ownProfile).Status)
		require.Equal(t, employeeStatus, employee.get(t, "/me/session").Status)
	}
	requireStatus(http.StatusOK, http.StatusOK)

	inactive := decode[company.CompanyDTO](t, rina.do(t, http.MethodPost, detail(added.ID)+"/deactivate",
		body{"reason": "operations_paused", "version": 1}), http.StatusOK)
	require.Equal(t, "inactive", inactive.Status)
	require.Equal(t, int32(2), inactive.Version)
	requireStatus(http.StatusNotFound, http.StatusUnauthorized)
	require.Equal(t, inactive, decode[company.CompanyDTO](t, rina.get(t, detail(added.ID)), http.StatusOK))

	active := decode[company.CompanyDTO](t, rina.do(t, http.MethodPost, detail(added.ID)+"/activate",
		body{"reason": "operations_resumed", "version": 2}), http.StatusOK)
	require.Equal(t, "active", active.Status)
	requireStatus(http.StatusOK, http.StatusOK)

	require.Equal(t, []string{"company.added", "company.deactivated", "company.activated"}, app.AuditActions(t, added.ID))
	require.Equal(t, 1, app.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'company.deactivated' AND company_id = $1 AND changed = '{status}'
		  AND details = '{"before": "active", "after": "inactive", "reason": "operations_paused"}'`, added.ID))
}

func TestAStatusChangeNeedsTheOtherStatusTheVersionAndAReason(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	path := detail(rina.add(t, "PTB", "PT B").ID)

	testkit.RequireError(t, rina.do(t, http.MethodPost, path+"/activate", body{"reason": "other", "version": 1}),
		http.StatusConflict, apierror.CodeInvalidState)
	testkit.RequireError(t, rina.do(t, http.MethodPost, path+"/deactivate", body{"reason": "other", "version": 2}),
		http.StatusConflict, apierror.CodeStaleVersion)
	for _, in := range []body{{"version": 1}, {"reason": "operations_resumed", "version": 1}, {"reason": "", "version": 1}} {
		found := testkit.RequireError(t, rina.do(t, http.MethodPost, path+"/deactivate", in),
			http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, "reason", found.Details[0].Path)
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE status = 'active' AND version = 1`))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs`))
}

func TestAnInactiveCompanyRefusesAChangeOfItsProfile(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	id := rina.add(t, "PTB", "PT B").ID
	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(id)+"/deactivate", body{"reason": "wrong_data", "version": 1}).Status)

	res := rina.do(t, http.MethodPatch, detail(id), body{"name": "PT Baru", "version": 2})

	testkit.RequireError(t, res, http.StatusConflict, apierror.CodeInvalidState)
	require.Equal(t, "PT B", decode[company.CompanyDTO](t, rina.get(t, detail(id)), http.StatusOK).Name)
	require.Equal(t, []string{"company.added", "company.deactivated"}, app.AuditActions(t, id))
}

// AC6 (BR6): no operation exists, and the runtime role has no grant.
func TestNothingDeletesACompany(t *testing.T) {
	app := testkit.NewApp(t)
	id := app.NewCompany(t)
	system := client{app: app, token: app.System(t).Token, company: id}

	for _, path := range []string{companies, detail(id), ownProfile} {
		testkit.RequireError(t, system.do(t, http.MethodDelete, path, nil), http.StatusMethodNotAllowed, apierror.CodeMethodNotAllowed)
	}
	_, err := app.App.Exec(t.Context(), `DELETE FROM companies`)
	require.ErrorContains(t, err, "permission denied")
}

// sentValue returns the value that a request holds in the field, or "" for a missing or a blank one.
func sentValue(t *testing.T, target string, in any, field string) string {
	t.Helper()
	if values, ok := in.(body); ok {
		if values[field] == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint(values[field]))
	}
	address, err := url.Parse(target)
	require.NoError(t, err)
	if name, ok := strings.CutPrefix(field, "query."); ok {
		return address.Query().Get(name)
	}
	return path.Base(address.Path)
}

func TestWrongInputNamesItsFieldAndHidesTheValue(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	id := rina.add(t, "PTB", "PT B").ID
	long := func(n int) string { return strings.Repeat("r", n) }

	for name, c := range map[string]struct {
		method, path string
		in           any
		field        string
	}{
		"blank code":          {http.MethodPost, companies, body{"code": "  ", "name": "PT X"}, "code"},
		"long code":           {http.MethodPost, companies, body{"code": long(21), "name": "PT X"}, "code"},
		"missing name":        {http.MethodPost, companies, body{"code": "X"}, "name"},
		"long name":           {http.MethodPost, companies, body{"code": "X", "name": long(201)}, "name"},
		"long address":        {http.MethodPost, companies, body{"code": "X", "name": "X", "address": long(501)}, "address"},
		"long phone":          {http.MethodPost, companies, body{"code": "X", "name": "X", "phone": long(31)}, "phone"},
		"no email":            {http.MethodPost, companies, body{"code": "X", "name": "X", "email": "rahasia"}, "email"},
		"email with a name":   {http.MethodPost, companies, body{"code": "X", "name": "X", "email": "rahasia <a@b.test>"}, "email"},
		"NUL in the name":     {http.MethodPost, companies, body{"code": "X", "name": "rahasia\x00"}, "name"},
		"NUL in the address":  {http.MethodPost, companies, body{"code": "X", "name": "X", "address": "rahasia\x00"}, "address"},
		"status of a new one": {http.MethodPost, companies, body{"code": "X", "name": "X", "status": "rahasia"}, "status"},
		"blank change":        {http.MethodPatch, detail(id), body{"name": " ", "version": 1}, "name"},
		"no version":          {http.MethodPatch, detail(id), body{"name": "X"}, "version"},
		"blank Group name":    {http.MethodPut, groupProfile, body{"name": " ", "version": 0}, "name"},
		"negative version":    {http.MethodPut, groupProfile, body{"name": "X", "version": -1}, "version"},
		"bad id":              {http.MethodGet, companies + "/rahasia", nil, "path.company_id"},
		"long search":         {http.MethodGet, companies + "?q=" + long(65), nil, "query.q"},
		"NUL in the search":   {http.MethodGet, companies + "?q=rahasia%00", nil, "query.q"},
		"bytes in the search": {http.MethodGet, companies + "?q=rahasia%FF", nil, "query.q"},
		"bytes in an option":  {http.MethodGet, options + "?q=rahasia%FF", nil, "query.q"},
		"unknown sort":        {http.MethodGet, companies + "?sort=rahasia", nil, "query.sort"},
		"unknown status":      {http.MethodGet, companies + "?status=rahasia", nil, "query.status"},
		"large page":          {http.MethodGet, companies + "?limit=101", nil, "query.limit"},
		"bad cursor":          {http.MethodGet, companies + "?cursor=rahasia", nil, "query.cursor"},
	} {
		t.Run(name, func(t *testing.T) {
			res := rina.do(t, c.method, c.path, c.in)

			found := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.Len(t, found.Details, 1, "body: %s", res.Body)
			require.Equal(t, c.field, found.Details[0].Path)
			require.NotContains(t, string(res.Body), "rahasia")
			// The request id is random, so it could hold a short value by chance.
			if value := sentValue(t, c.path, c.in, c.field); value != "" {
				require.NotContains(t, found.Message+found.Details[0].Message, value)
			}
		})
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE version = 1`))
}

func TestTheOptionsHoldActiveCompaniesWithThreeFields(t *testing.T) {
	app := testkit.NewApp(t)
	rina := groupAdmin(t, app)
	zeta, alfa := rina.add(t, "Z", "PT Zeta"), rina.add(t, "A", "PT Alfa")
	closed := rina.add(t, "C", "PT Closed")
	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(closed.ID)+"/deactivate", body{"reason": "other", "version": 1}).Status)
	chooser := client{app: app, token: app.Group(t, permission.AccountSetupRead).Token}
	labels := func(query string) []string {
		t.Helper()
		found := []string{}
		for _, item := range decode[company.CompanyOptions](t, chooser.get(t, options+query), http.StatusOK).Items {
			found = append(found, item.Label)
		}
		return found
	}

	all := decode[map[string][]map[string]string](t, chooser.get(t, options), http.StatusOK)
	require.Equal(t, map[string][]map[string]string{"items": {
		{"id": alfa.ID.String(), "label": "PT Alfa", "hint": "A"},
		{"id": zeta.ID.String(), "label": "PT Zeta", "hint": "Z"},
	}}, all)
	require.Equal(t, []string{"PT Zeta"}, labels("?q=pt%20z"))
	require.Equal(t, []string{"PT Alfa"}, labels("?q=a"), "the start of the code")
	require.Equal(t, []string{"PT Zeta"}, labels("?ids="+zeta.ID.String()+","+closed.ID.String()+","+uuid.NewV7().String()))
	require.JSONEq(t, `{"items": []}`, string(chooser.get(t, options+"?q=nothing").Body))

	for i := range 20 {
		rina.add(t, "N"+string(rune('A'+i)), "PT Banyak")
	}
	require.Len(t, labels(""), 20)
}

func TestTheOptionsHaveALimitPerAccount(t *testing.T) {
	app := testkit.NewApp(t)
	first := client{app: app, token: app.Group(t, permission.AccountSetupRead).Token}
	second := client{app: app, token: app.Group(t, permission.AccountSetupRead).Token}

	for range 120 {
		require.Equal(t, http.StatusOK, first.get(t, options).Status)
	}

	testkit.RequireError(t, first.get(t, options), http.StatusTooManyRequests, apierror.CodeRateLimited)
	require.Equal(t, http.StatusOK, second.get(t, options).Status)
}

func TestTheOptionsAreClosedWithoutTheLimiter(t *testing.T) {
	app := testkit.NewApp(t, testkit.WithRedisDown())
	chooser := client{app: app, token: app.Group(t, permission.AccountSetupRead).Token}

	testkit.RequireError(t, chooser.get(t, options), http.StatusServiceUnavailable, apierror.CodeUnavailable)
}
