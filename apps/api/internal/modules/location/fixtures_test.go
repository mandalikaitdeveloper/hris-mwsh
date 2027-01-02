package location_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type body = map[string]any

// mode is one of the two addresses of an operation. The same rules hold in both, so most tests run in both.
type mode struct {
	name                string
	read, write, delete permission.Key
	imports             permission.Key
	base                func(companyID uuid.UUID) string
	// importBase is the address of the imports, which names no Company in either mode.
	importBase string
	// signIn opens a session that holds the keys of this mode and can work in the Company.
	signIn func(t *testing.T, app *testkit.App, companyID uuid.UUID, keys ...permission.Key) testkit.Session
}

var companyMode = mode{
	name: "Company mode",
	read: permission.LocationRead, write: permission.LocationWrite, delete: permission.LocationDelete,
	base:    func(uuid.UUID) string { return "/hr/locations" },
	imports: permission.LocationImport, importBase: "/hr/locations/imports",
	signIn: func(t *testing.T, app *testkit.App, companyID uuid.UUID, keys ...permission.Key) testkit.Session {
		t.Helper()
		return app.HR(t, companyID, keys...)
	},
}

var groupMode = mode{
	name: "Group mode",
	read: permission.LocationSetupRead, write: permission.LocationSetupWrite, delete: permission.LocationSetupDelete,
	base:    func(companyID uuid.UUID) string { return "/hr/group/companies/" + companyID.String() + "/locations" },
	imports: permission.LocationSetupImport, importBase: "/hr/group/locations/imports",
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

// admin holds every key of the mode.
func (m mode) admin(t *testing.T, app *testkit.App, companyID uuid.UUID) desk {
	t.Helper()
	return m.desk(t, app, companyID, m.read, m.write, m.delete)
}

func (d desk) do(t *testing.T, method, path string, in any) testkit.Response {
	t.Helper()
	return d.app.Do(t, testkit.Request{
		Method: method, Path: d.mode.base(d.companyID) + path, Token: d.session.Token, CompanyID: d.companyID, Body: in,
	})
}

func (d desk) add(t *testing.T, in body) location.LocationDTO {
	t.Helper()
	return answer[location.LocationDTO](t, d.do(t, http.MethodPost, "", in), http.StatusCreated)
}

func (d desk) get(t *testing.T, id uuid.UUID) location.LocationDTO {
	t.Helper()
	return answer[location.LocationDTO](t, d.do(t, http.MethodGet, "/"+id.String(), nil), http.StatusOK)
}

func (d desk) replace(t *testing.T, id uuid.UUID, in body) location.LocationDTO {
	t.Helper()
	return answer[location.LocationDTO](t, d.do(t, http.MethodPut, "/"+id.String(), in), http.StatusOK)
}

func (d desk) list(t *testing.T, query string) pagination.CursorPage[location.LocationDTO] {
	t.Helper()
	return answer[pagination.CursorPage[location.LocationDTO]](t, d.do(t, http.MethodGet, query, nil), http.StatusOK)
}

// newBody is a Location in the district Gambir, without a village, a point, and a phone.
func newBody(code string) body {
	return body{"code": code, "name": "Lokasi " + code, "kind": "office", "address": "Jalan Contoh 1", "district_code": "31.71.01"}
}

// with returns a copy of in with other values. A nil value stays and is sent as null.
func with(in body, changes body) body {
	out := body{}
	for key, value := range in {
		out[key] = value
	}
	for key, value := range changes {
		out[key] = value
	}
	return out
}

func without(in body, field string) body {
	out := with(in, nil)
	delete(out, field)
	return out
}

func answer[T any](t *testing.T, res testkit.Response, status int) T {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	return testkit.JSON[T](t, res)
}

func newService(t *testing.T, kit *testkit.DB) *location.Service {
	t.Helper()
	zones, err := geozone.NewFinder()
	require.NoError(t, err)
	return location.New(location.Deps{Pool: kit.Owner, Companies: companies.New(companies.Deps{Pool: kit.Owner}), Zones: zones})
}

// companyActor is a person who holds a Jabatan with the keys in the Company, for a service test.
func companyActor(t *testing.T, kit *testkit.DB, companyID uuid.UUID, keys ...permission.Key) actor.Actor {
	t.Helper()
	accountID := kit.NewAccount(t)
	kit.GiveCompanyRole(t, accountID, companyID, keys...)
	return actor.Actor{AccountID: accountID, CompanyID: companyID, Audience: actor.AudienceHR}.WithKeys(keys...)
}
