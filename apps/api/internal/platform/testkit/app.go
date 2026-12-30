package testkit

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
)

// WebServerSecret is the secret that the test app expects with a client address.
const WebServerSecret = "rahasia-server-web-untuk-test-saja-000"

// App is the real router on a fresh database.
type App struct {
	*DB
	// Routes lets a test of the platform register an operation of its own.
	Routes actor.Routes

	handler http.Handler
}

// NewApp wires the app as cmd/api does. No sign-in exists yet, so every guarded group answers 401.
func NewApp(t *testing.T) *App {
	t.Helper()
	options, err := redis.ParseURL(env(t, "REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })

	kit := NewDB(t)
	wired, err := app.New(app.Deps{Pool: kit.App, Redis: cache, WebServerSecret: WebServerSecret})
	require.NoError(t, err)
	return &App{DB: kit, Routes: wired.Routes, handler: wired.Handler}
}

// Request describes one call. An empty Token sends no Authorization header.
type Request struct {
	Method, Path   string
	Token          string
	CompanyID      uuid.UUID
	IdempotencyKey uuid.UUID
	Header         http.Header
	Body           any
}

// Response holds the status and the raw body.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Do sends the request through every middleware.
func (a *App) Do(t *testing.T, in Request) Response {
	t.Helper()
	var body io.Reader
	if in.Body != nil {
		raw, err := json.Marshal(in.Body)
		require.NoError(t, err)
		body = bytes.NewReader(raw)
	}
	r := httptest.NewRequestWithContext(t.Context(), in.Method, in.Path, body)
	maps.Copy(r.Header, in.Header)
	if in.Body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if in.Token != "" {
		r.Header.Set("Authorization", "Bearer "+in.Token)
	}
	if in.CompanyID != uuid.Nil() {
		r.Header.Set("X-Company-Id", in.CompanyID.String())
	}
	if in.IdempotencyKey != uuid.Nil() {
		r.Header.Set("Idempotency-Key", in.IdempotencyKey.String())
	}
	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)
	return Response{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
}

// JSON decodes the body into T. An unknown field fails, so a leaked field is found (H04).
func JSON[T any](t *testing.T, res Response) T {
	t.Helper()
	var out T
	decoder := json.NewDecoder(bytes.NewReader(res.Body))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&out), "body: %s", res.Body)
	return out
}

// RequireError checks the status and the code of an error answer, and that it carries a request id.
func RequireError(t *testing.T, res Response, status int, code apierror.Code) apierror.ErrorBody {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	body := JSON[apierror.ErrorBody](t, res)
	require.Equal(t, code, body.Code)
	require.NotEmpty(t, body.RequestID)
	return body
}
