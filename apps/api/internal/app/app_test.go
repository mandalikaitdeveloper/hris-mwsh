package app_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func TestTheAppIsReadyWithItsDatabaseAndRedis(t *testing.T) {
	a := testkit.NewApp(t)

	require.Equal(t, http.StatusNoContent, a.Do(t, testkit.Request{Method: http.MethodGet, Path: "/health/ready"}).Status)
	require.Equal(t, http.StatusNoContent, a.Do(t, testkit.Request{Method: http.MethodGet, Path: "/health"}).Status)
}

func TestAClosedDatabaseMakesTheAppNotReady(t *testing.T) {
	a := testkit.NewApp(t)
	a.App.Close()

	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: "/health/ready"})

	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
}

func TestNoDocumentationOrSchemaRouteIsServed(t *testing.T) {
	a := testkit.NewApp(t)

	for _, path := range []string{"/openapi.json", "/openapi.yaml", "/docs", "/schemas/ErrorBody.json", "/nothing"} {
		res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: path})
		testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
}

type answerBody struct {
	Address string `json:"address"`
}

type answer struct{ Body answerBody }

func address(ctx context.Context, _ *struct{}) (*answer, error) {
	return &answer{Body: answerBody{Address: httpserver.ClientAddr(ctx).String()}}, nil
}

// The wired Authenticator knows no such token, so each guarded group is closed.
func TestEveryGuardedGroupAnswers401ForAnUnknownToken(t *testing.T) {
	a := testkit.NewApp(t)
	probes := map[string]struct {
		api huma.API
		op  huma.Operation
	}{
		"/hr/probe":         {a.Routes.HR, huma.Operation{Extensions: map[string]any{actor.KeyExtension: permission.AccountAccess}}},
		"/hr/group/probe":   {a.Routes.Group, huma.Operation{Extensions: map[string]any{actor.KeyExtension: permission.AccountSetupAccess}}},
		"/me/probe":         {a.Routes.Me, huma.Operation{}},
		"/hr/account/probe": {a.Routes.Account, huma.Operation{}},
	}
	prefixes := map[string]string{"/hr/probe": "/probe", "/hr/group/probe": "/probe", "/me/probe": "/probe", "/hr/account/probe": "/account/probe"}
	for path, probe := range probes {
		op := probe.op
		op.OperationID, op.Method, op.Path = "probe-"+uuid.New().String(), http.MethodGet, prefixes[path]
		huma.Register(probe.api, op, address)
	}

	for path := range probes {
		res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: path, Token: "token-contoh", CompanyID: uuid.NewV7()})
		testkit.RequireError(t, res, http.StatusUnauthorized, apierror.CodeUnauthenticated)
	}
}

// Not parallel: it replaces the default logger.
func TestAHandlerGetsTheClientAddressAndTheLogDoesNot(t *testing.T) {
	a := testkit.NewApp(t)
	huma.Register(a.Routes.Public, huma.Operation{
		OperationID: "probe", Method: http.MethodGet, Path: "/probe", Extensions: map[string]any{actor.KeyExtension: "public"},
	}, address)
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: "/probe", Header: http.Header{
		"X-Client-Ip": {"203.0.113.7"}, "X-Web-Server-Secret": {testkit.WebServerSecret},
	}})

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "203.0.113.7", testkit.JSON[answerBody](t, res).Address)
	require.Contains(t, log.String(), "request finished")
	require.NotContains(t, log.String(), "203.0.113.7")
	require.NotContains(t, log.String(), testkit.WebServerSecret)
}
