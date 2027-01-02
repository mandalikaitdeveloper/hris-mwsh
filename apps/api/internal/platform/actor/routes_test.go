package actor_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

type testAPI struct {
	api    humatest.TestAPI
	routes actor.Routes
	seen   actor.Credentials
}

// newAPI makes the route groups over an Authenticator that ignores the audience, as one with a bug would.
func newAPI(t *testing.T, caller actor.Actor) *testAPI {
	t.Helper()
	apierror.Install()
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	a := &testAPI{api: api}
	a.routes = actor.NewRoutes(api, func(_ context.Context, c actor.Credentials) (actor.Actor, error) {
		a.seen = c
		if c.Token != "good" {
			return actor.Actor{}, apierror.Unauthenticated()
		}
		return caller, nil
	})
	return a
}

func add(group huma.API, method, path string, extensions map[string]any) {
	huma.Register(group, huma.Operation{OperationID: method + path, Method: method, Path: path, Extensions: extensions},
		func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
}

func (a *testAPI) status(path, token string, headers ...any) int {
	args := append([]any{"Authorization: Bearer " + token}, headers...)
	return a.api.Get(path, args...).Code
}

func hrActor(keys ...permission.Key) actor.Actor {
	return actor.Actor{AccountID: uuid.NewV7(), Audience: actor.AudienceHR}.WithKeys(keys...)
}

func employeeActor() actor.Actor {
	employee := uuid.NewV7()
	return actor.Actor{AccountID: uuid.NewV7(), EmployeeID: &employee, Audience: actor.AudienceEmployee}
}

// The guard is closed by default: no declared access, a wrong audience, or a broken session never reaches a handler.
func TestRouteGroupsAreClosedByDefault(t *testing.T) {
	a := newAPI(t, hrActor(permission.AccountSetupAccess, "session"))
	add(a.routes.Group, http.MethodGet, "/key", map[string]any{"x-permission": permission.AccountSetupAccess})
	add(a.routes.Group, http.MethodGet, "/other-key", map[string]any{"x-permission": permission.AccountSetupResetFactor})
	add(a.routes.Group, http.MethodGet, "/reference", map[string]any{"x-reference": permission.Reference("nothing")})
	add(a.routes.Group, http.MethodGet, "/nothing", nil)
	add(a.routes.Me, http.MethodGet, "/own", nil)

	require.Equal(t, http.StatusNoContent, a.status("/hr/group/key", "good"))
	require.Equal(t, http.StatusUnauthorized, a.status("/hr/group/key", "bad"))
	require.Equal(t, http.StatusUnauthorized, a.api.Get("/hr/group/key").Code)
	require.Equal(t, http.StatusForbidden, a.status("/hr/group/other-key", "good"))
	require.Equal(t, http.StatusForbidden, a.status("/hr/group/reference", "good"))
	require.Equal(t, http.StatusForbidden, a.status("/hr/group/nothing", "good"))
	require.Equal(t, http.StatusUnauthorized, a.status("/me/own", "good"))
}

func TestACompanyOperationNeedsACompanyAndTheKey(t *testing.T) {
	a := newAPI(t, hrActor(permission.AccountAccess))
	add(a.routes.HR, http.MethodGet, "/accounts", map[string]any{"x-permission": permission.AccountAccess})
	company := uuid.NewV7()

	require.Equal(t, http.StatusUnprocessableEntity, a.status("/hr/accounts", "good"))
	require.Equal(t, http.StatusNoContent, a.status("/hr/accounts", "good", "X-Company-Id: "+company.String()))
	require.Equal(t, &company, a.seen.CompanyID)
	require.Equal(t, actor.AudienceHR, a.seen.Audience)
}

// Two roles do the same task with another scope, so one of the listed keys is enough (S01).
func TestAnOperationWithSeveralKeysOpensWithOneOfThem(t *testing.T) {
	list := map[string]any{"x-permission": []permission.Key{permission.AccountSetupRead, permission.AccountSetupWrite}}
	for _, c := range []struct {
		name string
		held []permission.Key
		want int
	}{
		{"the first key", []permission.Key{permission.AccountSetupRead}, http.StatusNoContent},
		{"the second key", []permission.Key{permission.AccountSetupWrite}, http.StatusNoContent},
		{"both keys", []permission.Key{permission.AccountSetupRead, permission.AccountSetupWrite}, http.StatusNoContent},
		{"another key", []permission.Key{permission.AccountSetupAccess}, http.StatusForbidden},
		{"no key", nil, http.StatusForbidden},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newAPI(t, hrActor(c.held...))
			add(a.routes.Group, http.MethodGet, "/list", list)

			require.Equal(t, c.want, a.status("/hr/group/list", "good"))
			require.Equal(t, http.StatusUnauthorized, a.status("/hr/group/list", "bad"))
		})
	}
}

// A list that holds no real key is a mistake of the developer. It opens nothing, also for a stored key with that name.
func TestAListWithoutARealKeyIsClosed(t *testing.T) {
	a := newAPI(t, hrActor("session", permission.AccountSetupRead))
	add(a.routes.Group, http.MethodGet, "/empty", map[string]any{"x-permission": []permission.Key{}})
	add(a.routes.Group, http.MethodGet, "/session", map[string]any{"x-permission": []permission.Key{"session"}})
	add(a.routes.Group, http.MethodGet, "/text", map[string]any{"x-permission": []string{"account_setup:read"}})
	add(a.routes.Account, http.MethodGet, "/account/list", map[string]any{"x-permission": []permission.Key{"session"}})

	for _, path := range []string{"/hr/group/empty", "/hr/group/session", "/hr/group/text", "/hr/account/list"} {
		require.Equal(t, http.StatusForbidden, a.status(path, "good"), path)
	}
}

// The client build reads the document, so one key stays a text and several keys are a list of texts (H08).
func TestTheDocumentShowsOneKeyAsTextAndSeveralAsAList(t *testing.T) {
	a := newAPI(t, hrActor())
	add(a.routes.Group, http.MethodGet, "/one", map[string]any{"x-permission": permission.AccountSetupRead})
	add(a.routes.Group, http.MethodGet, "/list", map[string]any{
		"x-permission": []permission.Key{permission.AccountSetupRead, permission.AccountSetupWrite},
	})
	raw, err := json.Marshal(a.api.OpenAPI())
	require.NoError(t, err)
	var document struct {
		Paths map[string]map[string]map[string]any
	}
	require.NoError(t, json.Unmarshal(raw, &document))

	require.Equal(t, "account_setup:read", document.Paths["/hr/group/one"]["get"]["x-permission"])
	require.Equal(t, []any{"account_setup:read", "account_setup:write"}, document.Paths["/hr/group/list"]["get"]["x-permission"])
}

func TestRequireAnySaysWhichKeysTheActorHolds(t *testing.T) {
	read, write, access := permission.AccountRead, permission.AccountWrite, permission.AccountAccess

	held, err := hrActor(write, access).RequireAny(read, write)
	require.NoError(t, err)
	require.Equal(t, []permission.Key{write}, held, "a key that the operation does not ask for stays out")

	held, err = hrActor(write, read).RequireAny(read, write)
	require.NoError(t, err)
	require.Equal(t, []permission.Key{read, write}, held, "in the order of the operation")

	for _, asked := range [][]permission.Key{{read, write}, nil} {
		held, err = hrActor(access).RequireAny(asked...)
		require.Equal(t, apierror.PermissionDenied(), err)
		require.Empty(t, held)
	}

	_, err = actor.Actor{}.WithKeys(read).RequireAny(read, write)
	require.Equal(t, apierror.Unauthenticated(), err)
}

func TestAnEmployeeSessionNeverOpensHR(t *testing.T) {
	a := newAPI(t, employeeActor())
	add(a.routes.Group, http.MethodGet, "/key", map[string]any{"x-permission": permission.AccountSetupAccess})
	add(a.routes.Me, http.MethodGet, "/own", nil)

	require.Equal(t, http.StatusUnauthorized, a.status("/hr/group/key", "good"))
	require.Equal(t, http.StatusNoContent, a.status("/me/own", "good"))
}

func TestTheOwnAccountGroupNeedsAnHRSessionAndNoKey(t *testing.T) {
	company := uuid.NewV7()
	a := newAPI(t, hrActor())
	add(a.routes.Account, http.MethodGet, "/session", nil)

	require.Equal(t, http.StatusNoContent, a.status("/hr/session", "good"))
	require.Nil(t, a.seen.CompanyID)
	require.Equal(t, actor.AudienceHR, a.seen.Audience)
	require.Equal(t, http.StatusNoContent, a.status("/hr/session", "good", "X-Company-Id: "+company.String()))
	require.Equal(t, &company, a.seen.CompanyID)
	require.Equal(t, http.StatusUnprocessableEntity, a.status("/hr/session", "good", "X-Company-Id: zq"))
	require.Equal(t, http.StatusUnauthorized, a.status("/hr/session", "bad"))

	operation := a.api.OpenAPI().Paths["/hr/session"].Get
	require.Equal(t, "session", operation.Extensions["x-permission"])
	require.False(t, parameter(t, operation, "X-Company-Id").Required)
}

func TestAnEmployeeSessionNeverOpensTheOwnAccountOfHR(t *testing.T) {
	a := newAPI(t, employeeActor())
	add(a.routes.Account, http.MethodGet, "/session", nil)

	require.Equal(t, http.StatusUnauthorized, a.status("/hr/session", "good"))
}

// The guard of the group checks no key, so an operation that declares one must not be open without it.
func TestAKeyInTheOwnAccountGroupIsClosed(t *testing.T) {
	a := newAPI(t, hrActor(permission.AccountAccess))
	add(a.routes.Account, http.MethodGet, "/account/key", map[string]any{"x-permission": permission.AccountAccess})
	add(a.routes.Account, http.MethodGet, "/account/reference", map[string]any{"x-reference": permission.Reference("nothing")})

	require.Equal(t, http.StatusForbidden, a.status("/hr/account/key", "good"))
	require.Equal(t, http.StatusForbidden, a.status("/hr/account/reference", "good"))
}

// "session" is no key of the registry. Outside the own groups it opens nothing, also for a stored key with that name.
func TestAnotherHRGroupRefusesSession(t *testing.T) {
	a := newAPI(t, hrActor("session"))
	session := map[string]any{"x-permission": "session"}
	add(a.routes.HR, http.MethodGet, "/company-list", session)
	add(a.routes.Group, http.MethodGet, "/group-list", session)

	require.Equal(t, http.StatusForbidden, a.status("/hr/company-list", "good", "X-Company-Id: "+uuid.NewV7().String()))
	require.Equal(t, http.StatusForbidden, a.status("/hr/group/group-list", "good"))
}

func TestOnlyAMarkedGetAndAStreamAreBackgroundReads(t *testing.T) {
	a := newAPI(t, employeeActor())
	add(a.routes.Me, http.MethodGet, "/own", nil)
	add(a.routes.Me, http.MethodGet, "/live/events", nil)
	add(a.routes.Me, http.MethodPost, "/clock-in", nil)
	const token, mark = "Authorization: Bearer good", "X-Background-Read: true"

	for _, c := range []struct {
		call func(string, ...any) *httptest.ResponseRecorder
		path string
		args []any
		want bool
	}{
		{a.api.Get, "/me/own", []any{token}, false},
		{a.api.Get, "/me/own", []any{token, mark}, true},
		{a.api.Get, "/me/live/events", []any{token}, true},
		{a.api.Post, "/me/clock-in", []any{token, mark}, false}, // a person did this, whatever the client says
	} {
		require.Equal(t, http.StatusNoContent, c.call(c.path, c.args...).Code)
		require.Equal(t, c.want, a.seen.Background, c.path)
	}
}

func TestTheDefaultAuthenticatorClosesEveryGroup(t *testing.T) {
	apierror.Install()
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	routes := actor.NewRoutes(api, nil)
	add(routes.Account, http.MethodGet, "/session", nil)
	add(routes.Me, http.MethodGet, "/own", nil)

	require.Equal(t, http.StatusUnauthorized, api.Get("/hr/session", "Authorization: Bearer good").Code)
	require.Equal(t, http.StatusUnauthorized, api.Get("/me/own", "Authorization: Bearer good").Code)
}

func TestTheZeroActorAndASystemActorPassNoCheck(t *testing.T) {
	for _, a := range []actor.Actor{actor.From(t.Context()), actor.System(uuid.NewV7())} {
		require.Error(t, a.Require(permission.AccountAccess))
		_, err := a.RequireAny(permission.AccountAccess, permission.AccountRead)
		require.Error(t, err)
		require.Error(t, a.RequireReference("nothing"))
		_, err = a.Self()
		require.Error(t, err)
	}
}

func parameter(t *testing.T, operation *huma.Operation, name string) *huma.Param {
	t.Helper()
	for _, p := range operation.Parameters {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no parameter %s", name)
	return nil
}
