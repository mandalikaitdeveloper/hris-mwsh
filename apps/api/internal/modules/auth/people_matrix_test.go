package auth_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// peopleRows is the part of the matrix (T02) for the people of the HR app.
func peopleRows() map[string]row {
	const company, group = permission.Company, permission.Group
	return map[string]row{
		"GET " + setupSummaryPath:                                    onlyKeyRow(http.MethodGet, setupSummaryPath, group, permission.CompanySetupRead),
		"POST /hr/accounts/search":                                   onlyKeyRow(http.MethodPost, "/hr/accounts/search", company, permission.AccountRead),
		"POST /hr/accounts/export":                                   onlyKeyRow(http.MethodPost, "/hr/accounts/export", company, permission.AccountExport),
		"POST /hr/accounts/print":                                    onlyKeyRow(http.MethodPost, "/hr/accounts/print", company, permission.AccountExport),
		"POST /hr/group/accounts/export":                             onlyKeyRow(http.MethodPost, "/hr/group/accounts/export", group, permission.AccountSetupExport),
		"POST /hr/group/accounts/print":                              onlyKeyRow(http.MethodPost, "/hr/group/accounts/print", group, permission.AccountSetupExport),
		"POST /hr/accounts":                                          onlyKeyRow(http.MethodPost, "/hr/accounts", company, permission.AccountWrite),
		"GET /hr/accounts/{id}":                                      onlyKeyRow(http.MethodGet, "/hr/accounts/{id}", company, permission.AccountRead),
		"PATCH /hr/accounts/{id}":                                    onlyKeyRow(http.MethodPatch, "/hr/accounts/{id}", company, permission.AccountWrite),
		"PUT /hr/accounts/{id}/role":                                 onlyKeyRow(http.MethodPut, "/hr/accounts/{id}/role", company, permission.AccountWrite),
		"DELETE /hr/accounts/{id}/role":                              onlyKeyRow(http.MethodDelete, "/hr/accounts/{id}/role?version=1", company, permission.AccountWrite),
		"POST /hr/group/accounts/search":                             onlyKeyRow(http.MethodPost, "/hr/group/accounts/search", group, permission.AccountSetupRead),
		"POST /hr/group/accounts":                                    onlyKeyRow(http.MethodPost, "/hr/group/accounts", group, permission.AccountSetupWrite),
		"GET /hr/group/accounts/{id}":                                onlyKeyRow(http.MethodGet, "/hr/group/accounts/{id}", group, permission.AccountSetupRead),
		"PATCH /hr/group/accounts/{id}":                              onlyKeyRow(http.MethodPatch, "/hr/group/accounts/{id}", group, permission.AccountSetupWrite),
		"PUT /hr/group/accounts/{id}/companies/{company_id}/role":    onlyKeyRow(http.MethodPut, "/hr/group/accounts/{id}/companies/{company_id}/role", group, permission.AccountSetupWrite),
		"DELETE /hr/group/accounts/{id}/companies/{company_id}/role": onlyKeyRow(http.MethodDelete, "/hr/group/accounts/{id}/companies/{company_id}/role?version=1", group, permission.AccountSetupWrite),
		"PUT /hr/group/accounts/{id}/group-role":                     onlyKeyRow(http.MethodPut, "/hr/group/accounts/{id}/group-role", group, permission.AccountSetupWrite),
		"DELETE /hr/group/accounts/{id}/group-role":                  onlyKeyRow(http.MethodDelete, "/hr/group/accounts/{id}/group-role?version=1", group, permission.AccountSetupWrite),
	}
}

// onlyKeyRow covers the access of an operation: 401 without a session, 401 with the other audience, 403 with every key of
// the scope except the right one, and with that key alone an answer past the access. The other tests of each operation
// prove its success. The path names an existing Company and no other existing record, and the request has no body.
func onlyKeyRow(method, path string, scope permission.Scope, key permission.Key) row {
	return func(t *testing.T) {
		a := testkit.NewApp(t)
		companyID := a.NewCompany(t)
		ids := strings.NewReplacer("{id}", uuid.NewV7().String(), "{company_id}", companyID.String())
		request := testkit.Request{Method: method, Path: ids.Replace(path)}
		signIn := func(keys ...permission.Key) string {
			if scope == permission.Group {
				return a.Group(t, keys...).Token
			}
			request.CompanyID = companyID
			return a.HR(t, companyID, keys...).Token
		}
		others := slices.DeleteFunc(permission.All(scope), func(one permission.Key) bool { return one == key })

		without := signIn(others...)
		testkit.RequireError(t, a.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		request.Token = a.Employee(t, companyID, a.NewEmployee(t, companyID)).Token
		testkit.RequireError(t, a.Do(t, request), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		// 403 and not 422 shows that the key is checked before the input.
		request.Token = without
		testkit.RequireError(t, a.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)
		request.Token = signIn(key)
		require.NotContains(t, []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError}, a.Do(t, request).Status)
		if scope == permission.Group {
			// A Company key opens no Group operation (ADR 0008).
			request.Token = a.HR(t, companyID, permission.All(permission.Company)...).Token
			testkit.RequireError(t, a.Do(t, request), http.StatusForbidden, apierror.CodePermissionDenied)
			return
		}
		// A right in PT A opens nothing in another Company.
		request.CompanyID = a.NewCompany(t)
		testkit.RequireError(t, a.Do(t, request), http.StatusNotFound, apierror.CodeNotFound)
	}
}
