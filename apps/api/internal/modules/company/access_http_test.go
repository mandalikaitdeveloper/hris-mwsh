package company_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// Each operation refuses a caller without a session, with a session of the other audience, and with every key of its
// scope except the right one.
func TestEachOperationChecksSessionAudienceAndKey(t *testing.T) {
	app := testkit.NewApp(t)
	companyID := app.NewCompany(t)
	employee := app.Employee(t, companyID, app.NewEmployee(t, companyID)).Token
	upload := uuid.NewV7().String()
	operations := []struct {
		method, path string
		key          permission.Key
		scope        permission.Scope
	}{
		{http.MethodGet, groupProfile, permission.CompanySetupRead, permission.Group},
		{http.MethodPut, groupProfile, permission.CompanySetupWrite, permission.Group},
		{http.MethodGet, companies, permission.CompanySetupRead, permission.Group},
		{http.MethodPost, companies, permission.CompanySetupWrite, permission.Group},
		{http.MethodPost, companies + "/export", permission.CompanySetupExport, permission.Group},
		{http.MethodPost, companies + "/print", permission.CompanySetupExport, permission.Group},
		{http.MethodGet, detail(companyID), permission.CompanySetupRead, permission.Group},
		{http.MethodPatch, detail(companyID), permission.CompanySetupWrite, permission.Group},
		{http.MethodPost, detail(companyID) + "/deactivate", permission.CompanySetupChangeStatus, permission.Group},
		{http.MethodPost, detail(companyID) + "/activate", permission.CompanySetupChangeStatus, permission.Group},
		{http.MethodGet, ownProfile, permission.CompanyRead, permission.Company},
		{http.MethodPatch, ownProfile, permission.CompanyWrite, permission.Company},
		{http.MethodPost, logoOf(companyID) + "/uploads", permission.CompanySetupWrite, permission.Group},
		{http.MethodPost, logoOf(companyID) + "/uploads/" + upload + "/complete", permission.CompanySetupWrite, permission.Group},
		{http.MethodDelete, logoOf(companyID), permission.CompanySetupWrite, permission.Group},
		{http.MethodPost, ownLogo + "/uploads", permission.CompanyWrite, permission.Company},
		{http.MethodPost, ownLogo + "/uploads/" + upload + "/complete", permission.CompanyWrite, permission.Company},
		{http.MethodDelete, ownLogo, permission.CompanyWrite, permission.Company},
	}
	for _, op := range operations {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			var others []permission.Key
			for _, key := range permission.All(op.scope) {
				if key != op.key {
					others = append(others, key)
				}
			}
			request := testkit.Request{Method: op.method, Path: op.path}
			wrongKeys := app.Group(t, others...).Token
			if op.scope == permission.Company {
				request.CompanyID, wrongKeys = companyID, app.HR(t, companyID, others...).Token
			}

			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
			request.Token = employee
			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
			// No body: 403 and not 422 shows that the key is checked before the input.
			request.Token = wrongKeys
			testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)
		})
	}
}

func TestTheOptionsOpenForEachTaskThatChoosesACompany(t *testing.T) {
	app := testkit.NewApp(t)
	companyID := app.NewCompany(t)
	request := testkit.Request{Method: http.MethodGet, Path: options}

	testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
	request.Token = app.Employee(t, companyID, app.NewEmployee(t, companyID)).Token
	testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
	request.Token = app.Group(t, permission.GroupRoleRead, permission.CompanySetupWrite).Token
	testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)
	request.Token = app.HR(t, companyID, permission.All(permission.Company)...).Token
	testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)

	for _, key := range []permission.Key{
		permission.CompanySetupRead, permission.OrganizationSetupRead, permission.OrganizationSetupWrite,
		permission.AccountSetupRead, permission.AccountSetupWrite,
		permission.LocationSetupRead, permission.LocationSetupWrite,
	} {
		request.Token = app.Group(t, key).Token
		require.Equal(t, http.StatusOK, app.Do(t, request).Status, key)
	}
	// The choice opens nothing else (S27).
	request.Token = app.Group(t, permission.OrganizationSetupRead, permission.AccountSetupRead).Token
	for _, path := range []string{companies, detail(companyID)} {
		request.Path = path
		testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)
	}
}

// AC3: every right of a Company opens no Group operation (BR3).
func TestACompanyAdminCannotAddOrDeactivateACompany(t *testing.T) {
	app := testkit.NewApp(t)
	companyID := app.NewCompany(t)
	sari := client{app: app, token: app.HR(t, companyID, permission.All(permission.Company)...).Token}

	for path, in := range map[string]body{
		companies:                         {"code": "PTX", "name": "PT X"},
		detail(companyID) + "/deactivate": {"reason": "other", "version": 1},
	} {
		testkit.RequireError(t, sari.do(t, http.MethodPost, path, in), http.StatusForbidden, apierror.CodePermissionDenied)
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE status = 'active'`))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies`))
}

// AC4: the own Company only (BR4, S09).
func TestACompanyAdminChangesTheOwnCompanyOnly(t *testing.T) {
	app := testkit.NewApp(t)
	mine, other := app.NewCompany(t), app.NewCompany(t)
	sari := companyAdmin(t, app, mine)
	in := body{"address": "Jalan Contoh 1", "version": 1}

	changed := decode[company.CompanyDTO](t, sari.do(t, http.MethodPatch, ownProfile, in), http.StatusOK)
	require.Equal(t, mine, changed.ID)
	require.Equal(t, "Jalan Contoh 1", *changed.Address)
	require.Equal(t, changed, decode[company.CompanyDTO](t, sari.get(t, ownProfile), http.StatusOK))

	sari.company = other
	testkit.RequireError(t, sari.get(t, ownProfile), http.StatusNotFound, apierror.CodeNotFound)
	testkit.RequireError(t, sari.do(t, http.MethodPatch, ownProfile, in), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM companies WHERE address IS NOT NULL`))
	require.Equal(t, 0, app.Count(t, `SELECT count(*) FROM audit_logs WHERE company_id = $1`, other))
}

// BR3: the code has no field in the Company mode, so even the own admin cannot send it.
func TestACompanyAdminCannotSendTheCodeOrTheStatus(t *testing.T) {
	app := testkit.NewApp(t)
	sari := companyAdmin(t, app, app.NewCompany(t))

	for _, field := range []string{"code", "status", "logo_key", "id"} {
		res := sari.do(t, http.MethodPatch, ownProfile, body{field: "active", "version": 1})
		found := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Equal(t, field, found.Details[0].Path)
		require.Equal(t, "unknown_field", found.Details[0].Code)
	}
}
