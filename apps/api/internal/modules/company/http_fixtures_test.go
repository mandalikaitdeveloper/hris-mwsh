package company_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const (
	groupProfile = "/hr/group/profile"
	companies    = "/hr/group/companies"
	options      = "/hr/group/companies/options"
	ownProfile   = "/hr/company"
)

type body = map[string]any

func detail(id uuid.UUID) string { return companies + "/" + id.String() }

// client sends requests as one signed-in person.
type client struct {
	app     *testkit.App
	token   string
	company uuid.UUID
}

// groupAdmin holds every key that prepares Companies.
func groupAdmin(t *testing.T, app *testkit.App) client {
	t.Helper()
	return client{app: app, token: app.Group(t,
		permission.CompanySetupRead, permission.CompanySetupWrite, permission.CompanySetupChangeStatus).Token}
}

func companyAdmin(t *testing.T, app *testkit.App, companyID uuid.UUID) client {
	t.Helper()
	return client{app: app, token: app.HR(t, companyID, permission.CompanyRead, permission.CompanyWrite).Token, company: companyID}
}

func (c client) do(t *testing.T, method, path string, in any) testkit.Response {
	t.Helper()
	return c.app.Do(t, testkit.Request{Method: method, Path: path, Token: c.token, CompanyID: c.company, Body: in})
}

func (c client) get(t *testing.T, path string) testkit.Response {
	t.Helper()
	return c.do(t, http.MethodGet, path, nil)
}

func decode[T any](t *testing.T, res testkit.Response, status int) T {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	return testkit.JSON[T](t, res)
}

func (c client) add(t *testing.T, code, name string) company.CompanyDTO {
	t.Helper()
	return decode[company.CompanyDTO](t, c.do(t, http.MethodPost, companies, body{"code": code, "name": name}), http.StatusCreated)
}
