# Platform: Request Path

The packages `actor`, `apierror`, `httpserver`, and `ratelimit` (planned). They know no business module. The registry of keys,
`permission`, belongs to `rbac` → `references/backend.md`. The code was compiled and tested on 2026-12-31.

## `actor/actor.go`

```go
// Package actor holds the caller of a request and the route groups that check the caller.
package actor

import (
	"context"
	"slices"
	"uuid"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

// Audience says which client a session belongs to (S20).
type Audience string

const (
	AudienceHR       Audience = "hr"
	AudienceEmployee Audience = "employee"
)

// Actor is the caller of one request. Only an Authenticator and System make one.
type Actor struct {
	AccountID uuid.UUID
	// EmployeeID is set for a session of the employee audience.
	EmployeeID *uuid.UUID
	// CompanyID is the checked Company. It is the nil UUID in a Group operation.
	CompanyID uuid.UUID
	SessionID uuid.UUID
	Audience  Audience

	keys []permission.Key
}

// WithKeys returns the actor with the permission keys that it holds in this context.
func (a Actor) WithKeys(keys ...permission.Key) Actor {
	a.keys = slices.Clone(keys)
	return a
}

// System is the actor of a job. It holds no key, and the audit row shows no Account.
func System(companyID uuid.UUID) Actor { return Actor{CompanyID: companyID} }

// Require returns an error when the actor does not hold the key. The zero Actor is unauthenticated.
func (a Actor) Require(key permission.Key) error {
	if a.AccountID == uuid.Nil() {
		return apierror.Unauthenticated()
	}
	if !slices.Contains(a.keys, key) {
		return apierror.PermissionDenied()
	}
	return nil
}

// RequireReference returns an error when no key of the actor opens the choice (S27).
func (a Actor) RequireReference(ref permission.Reference) error {
	if a.AccountID == uuid.Nil() {
		return apierror.Unauthenticated()
	}
	if !permission.Opens(a.keys, ref) {
		return apierror.PermissionDenied()
	}
	return nil
}

// Self returns the Employee of a /me operation (S05).
func (a Actor) Self() (uuid.UUID, error) {
	if a.EmployeeID == nil {
		return uuid.Nil(), apierror.Unauthenticated()
	}
	return *a.EmployeeID, nil
}

type contextKey struct{}

// With stores the actor. Only the route group and a test call it.
func With(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, contextKey{}, a)
}

// From returns the caller, or the zero Actor, which passes no check.
func From(ctx context.Context) Actor {
	a, _ := ctx.Value(contextKey{}).(Actor)
	return a
}
```

- `From` returns the zero actor when no guard ran. The zero actor passes no check, so a mistake closes the door.
- `System` is for jobs. Its audit rows have no Account, so a person never looks like a job.

## `actor/routes.go`

```go
package actor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

const (
	// KeyExtension names the permission key of an operation in the contract (H08).
	KeyExtension = "x-permission"
	// ReferenceExtension names the reference of an options endpoint (S27).
	ReferenceExtension = "x-reference"

	companyHeader = "X-Company-Id"
	// backgroundHeader marks a read that no person asked for: a poll, a refetch, a stream (S31).
	backgroundHeader = "X-Background-Read"
)

// Credentials is what a request claims. The Authenticator proves it.
type Credentials struct {
	Token    string
	Audience Audience
	// CompanyID is the claimed Company of an /hr operation. It is nil for a Group operation and for /me.
	CompanyID *uuid.UUID
	// Background is true for a read that must not extend the idle time of the session.
	Background bool
}

// Authenticator loads the session, the Account, and its keys. It returns unauthenticated for a bad, ended, or
// foreign-audience session, and not_found for a Company that the Account may not work in.
type Authenticator func(ctx context.Context, c Credentials) (Actor, error)

// Routes holds the route groups. A module registers each operation in exactly one of them.
type Routes struct {
	Public huma.API // sign-in and nothing else; each operation says why it is public
	HR     huma.API // /hr/<feature>, one Company
	Group  huma.API // /hr/group/<feature>, setup work
	Me     huma.API // /me/<feature>, own rows; the Company comes from the Employee of the session
}

// NewRoutes makes the route groups.
func NewRoutes(api huma.API, authenticate Authenticator) Routes {
	hr := huma.NewGroup(api, "/hr")
	hr.UseSimpleModifier(documentBearer)
	hr.UseSimpleModifier(documentBackground)
	hr.UseSimpleModifier(documentCompany)
	hr.UseMiddleware(guard(api, authenticate, AudienceHR, claimedCompany))

	group := huma.NewGroup(api, "/hr/group")
	group.UseSimpleModifier(documentBearer)
	group.UseSimpleModifier(documentBackground)
	group.UseMiddleware(guard(api, authenticate, AudienceHR, noCompany))

	me := huma.NewGroup(api, "/me")
	me.UseSimpleModifier(documentBearer)
	me.UseSimpleModifier(documentBackground)
	me.UseSimpleModifier(documentSession)
	me.UseMiddleware(guard(api, authenticate, AudienceEmployee, noCompany))

	return Routes{Public: api, HR: hr, Group: group, Me: me}
}

// guard runs before Huma reads the body: a caller without the key learns nothing about the fields.
func guard(api huma.API, authenticate Authenticator, audience Audience, company companyOf) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if !ok || token == "" || authenticate == nil {
			reject(api, ctx, apierror.Unauthenticated())
			return
		}
		companyID, err := company(ctx)
		if err != nil {
			reject(api, ctx, err)
			return
		}
		a, err := authenticate(ctx.Context(), Credentials{
			Token: token, Audience: audience, CompanyID: companyID, Background: isBackground(ctx),
		})
		if err != nil {
			reject(api, ctx, err)
			return
		}
		httpserver.SetCaller(ctx.Context(), a.AccountID, a.CompanyID)
		if err := authorize(a, ctx.Operation(), audience); err != nil {
			reject(api, ctx, err)
			return
		}
		next(huma.WithContext(ctx, With(ctx.Context(), a)))
	}
}

// isBackground trusts the mark on a GET only. A false mark shortens the own session and nothing else.
func isBackground(ctx huma.Context) bool {
	if ctx.Method() != http.MethodGet {
		return false
	}
	return ctx.Header(backgroundHeader) == "true" || strings.HasSuffix(ctx.Operation().Path, "/events")
}

// companyOf reads the claimed Company of a request.
type companyOf func(ctx huma.Context) (*uuid.UUID, error)

func noCompany(huma.Context) (*uuid.UUID, error) { return nil, nil }

func claimedCompany(ctx huma.Context) (*uuid.UUID, error) {
	id, err := uuid.Parse(ctx.Header(companyHeader))
	if err != nil {
		return nil, apierror.ValidationFailed(apierror.Detail{
			Path: "header." + companyHeader, Code: "required", Message: "Pilih perusahaan terlebih dahulu.",
		})
	}
	return &id, nil
}

func authorize(a Actor, op *huma.Operation, audience Audience) error {
	if a.Audience != audience {
		return apierror.Unauthenticated()
	}
	if audience == AudienceEmployee {
		_, err := a.Self()
		return err
	}
	if key := declared(op, KeyExtension); key != "" {
		return a.Require(permission.Key(key))
	}
	if ref := declared(op, ReferenceExtension); ref != "" {
		return a.RequireReference(permission.Reference(ref))
	}
	// An /hr operation that declares nothing is closed. TestEveryOperationDeclaresItsAccess finds it.
	return apierror.PermissionDenied()
}

// declared reads an extension that holds a typed constant or a plain string.
func declared(op *huma.Operation, extension string) string {
	if value, ok := op.Extensions[extension]; ok {
		return fmt.Sprint(value)
	}
	return ""
}

func reject(api huma.API, ctx huma.Context, err error) {
	err = apierror.From(err)
	body, ok := errors.AsType[*apierror.ErrorBody](err)
	if !ok {
		body = apierror.New(500, apierror.CodeInternal, "Terjadi kesalahan pada sistem.")
		slog.ErrorContext(ctx.Context(), "authentication failed", "request_id", apierror.RequestID(ctx.Context()), "error", err)
	}
	if writeErr := huma.WriteErr(api, ctx, body.GetStatus(), body.Message, body); writeErr != nil {
		slog.WarnContext(ctx.Context(), "write error answer", "error", writeErr)
	}
}

func documentSession(op *huma.Operation) {
	extensions := map[string]any{KeyExtension: "session"}
	maps.Copy(extensions, op.Extensions)
	op.Extensions = extensions
}

func documentBearer(op *huma.Operation) {
	op.Security = []map[string][]string{{"bearer": {}}}
}

func documentBackground(op *huma.Operation) {
	if op.Method != http.MethodGet {
		return
	}
	op.Parameters = append(op.Parameters[:len(op.Parameters):len(op.Parameters)], &huma.Param{
		Name: backgroundHeader, In: "header",
		Description: "true for a read that no person asked for. It does not extend the idle time of the session.",
		Schema:      &huma.Schema{Type: huma.TypeString, Enum: []any{"true"}},
	})
}

func documentCompany(op *huma.Operation) {
	op.Parameters = append(op.Parameters[:len(op.Parameters):len(op.Parameters)], &huma.Param{
		Name: companyHeader, In: "header", Required: true,
		Description: "The active Company. The API checks it on each request.",
		Schema:      &huma.Schema{Type: huma.TypeString, Format: "uuid"},
	})
}
```

Order of the checks and their answers:

| Check | `/hr/*` | `/hr/group/*` | `/me/*` |
|---|---|---|---|
| Bearer token present | 401 | 401 | 401 |
| `X-Company-Id` is a UUID | 422 | not read | not read |
| Session valid, with this audience (S20) | 401 | 401 | 401 |
| Account may work in this Company | 404 | – | – |
| Declared key or reference | 403 | 403 | – |
| Employee in the session | – | – | 401 |

The Company of a `/me/*` call comes from the Employee of the session, in the `Authenticator`. The header is ignored, so a phone cannot
choose a Company.

**Background reads (S31).** The web server sends `X-Background-Read: true` with a poll, a refetch by a timer or by the return to
the tab, and the check of an open form. The guard
passes it as `Credentials.Background`, and the `Authenticator` leaves `last_seen_at` alone. A click, a navigation, and a save
never carry it. A stream is a
background read by its path. The API ignores the mark on every other method.

Facts of Huma 2.41 behind this shape:

- A group modifier runs twice (for the document and for the route), so it must not depend on being called once.
- `UseMiddleware` of a group runs before Huma reads the input. `ctx.Operation()` is the operation after the modifiers.
- A handler gets `ctx.Context()`. So the middleware passes the actor with `huma.WithContext`.

`actor/routes_test.go` proves that the groups are closed by default:

```go
package actor_test

import (
	"context"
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

// The guard is closed by default: no declared access, a wrong audience, or a broken session never reaches a handler.
func TestRouteGroupsAreClosedByDefault(t *testing.T) {
	apierror.Install()
	hr := actor.Actor{AccountID: uuid.NewV7(), Audience: actor.AudienceHR}.WithKeys(permission.EmployeeWrite)
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	routes := actor.NewRoutes(api, func(_ context.Context, c actor.Credentials) (actor.Actor, error) {
		if c.Token != "good" {
			return actor.Actor{}, apierror.Unauthenticated()
		}
		return hr, nil // an Authenticator with a bug: it ignores the audience
	})
	handler := func(context.Context, *struct{}) (*struct{}, error) { return nil, nil }
	add := func(group huma.API, path string, extensions map[string]any) {
		huma.Register(group, huma.Operation{OperationID: path, Method: http.MethodGet, Path: path, Extensions: extensions}, handler)
	}
	add(routes.Group, "/key", map[string]any{"x-permission": permission.EmployeeWrite})
	add(routes.Group, "/other-key", map[string]any{"x-permission": permission.DivisionWrite})
	add(routes.Group, "/reference", map[string]any{"x-reference": permission.RefDivision})
	add(routes.Group, "/nothing", nil)
	add(routes.Me, "/own", nil)

	status := func(path, token string) int { return api.Get(path, "Authorization: Bearer "+token).Code }

	require.Equal(t, http.StatusNoContent, status("/hr/group/key", "good"))
	require.Equal(t, http.StatusNoContent, status("/hr/group/reference", "good"))
	require.Equal(t, http.StatusUnauthorized, status("/hr/group/key", "bad"))
	require.Equal(t, http.StatusForbidden, status("/hr/group/other-key", "good"))
	require.Equal(t, http.StatusForbidden, status("/hr/group/nothing", "good"))
	require.Equal(t, http.StatusUnauthorized, status("/me/own", "good"))
}

func TestOnlyAMarkedGetAndAStreamAreBackgroundReads(t *testing.T) {
	apierror.Install()
	var background bool
	employee := uuid.NewV7()
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	routes := actor.NewRoutes(api, func(_ context.Context, c actor.Credentials) (actor.Actor, error) {
		background = c.Background
		return actor.Actor{AccountID: uuid.NewV7(), EmployeeID: &employee, Audience: actor.AudienceEmployee}, nil
	})
	handler := func(context.Context, *struct{}) (*struct{}, error) { return nil, nil }
	for id, method := range map[string]string{"/own": http.MethodGet, "/live/events": http.MethodGet, "/clock-in": http.MethodPost} {
		huma.Register(routes.Me, huma.Operation{OperationID: id, Method: method, Path: id}, handler)
	}
	const token, mark = "Authorization: Bearer good", "X-Background-Read: true"

	for _, c := range []struct {
		call func(string, ...any) *httptest.ResponseRecorder
		path string
		args []any
		want bool
	}{
		{api.Get, "/me/own", []any{token}, false},
		{api.Get, "/me/own", []any{token, mark}, true},
		{api.Get, "/me/live/events", []any{token}, true},
		{api.Post, "/me/clock-in", []any{token, mark}, false}, // a person did this, whatever the client says
	} {
		require.Equal(t, http.StatusNoContent, c.call(c.path, c.args...).Code)
		require.Equal(t, c.want, background, c.path)
	}
}
```

## `apierror/apierror.go`

```go
// Package apierror holds the one error body of the API and the only code that renders an error.
package apierror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorBody is the body of every error answer.
type ErrorBody struct {
	Code      Code     `json:"code"`
	Message   string   `json:"message" doc:"Text that is safe to show to the user"`
	Details   []Detail `json:"details,omitempty" doc:"One entry per wrong field"`
	RequestID string   `json:"request_id" doc:"Joins the answer with the log"`

	status int
}

// Detail names one wrong field. It never holds the submitted value.
type Detail struct {
	Path    string `json:"path" doc:"Field path, for example name or query.limit"`
	Code    string `json:"code" enum:"required,unknown_field,invalid,taken"`
	Message string `json:"message"`
}

func (e *ErrorBody) Error() string  { return string(e.Code) + ": " + e.Message }
func (e *ErrorBody) GetStatus() int { return e.status }

// New makes an error with a stable code. A new code is a contract change (H06).
func New(status int, code Code, message string, details ...Detail) *ErrorBody {
	return &ErrorBody{Code: code, Message: message, Details: details, status: status}
}

func Unauthenticated() *ErrorBody {
	return New(http.StatusUnauthorized, CodeUnauthenticated, "Silakan masuk kembali.")
}

func PermissionDenied() *ErrorBody {
	return New(http.StatusForbidden, CodePermissionDenied, "Anda tidak memiliki izin untuk tindakan ini.")
}

func NotFound(message string) *ErrorBody {
	return New(http.StatusNotFound, CodeNotFound, message)
}

func InvalidState(message string) *ErrorBody {
	return New(http.StatusConflict, CodeInvalidState, message)
}

func StaleVersion() *ErrorBody {
	return New(http.StatusConflict, CodeStaleVersion, "Data sudah berubah. Muat ulang sebelum menyimpan.")
}

// Conflict reports a value that another record already uses.
func Conflict(path, message string) *ErrorBody {
	return New(http.StatusConflict, CodeConflict, message, Detail{Path: path, Code: "taken", Message: message})
}

func ValidationFailed(details ...Detail) *ErrorBody {
	return New(http.StatusUnprocessableEntity, CodeValidationFailed, "Periksa kembali isian Anda.", details...)
}

func RateLimited() *ErrorBody {
	return New(http.StatusTooManyRequests, CodeRateLimited, "Terlalu banyak percobaan. Coba lagi nanti.")
}

// Overloaded says that nothing happened, so the client may try again later.
func Overloaded() *ErrorBody {
	return New(http.StatusServiceUnavailable, CodeUnavailable, "Sistem sedang sibuk. Coba lagi sebentar lagi.")
}

func Timeout() *ErrorBody {
	return New(http.StatusGatewayTimeout, CodeTimeout, "Permintaan terlalu lama. Hasilnya belum pasti.")
}

// From maps the technical errors that every module shares. It returns any other error unchanged:
// Huma then answers 500, and the boundary logs the cause once.
func From(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout()
	}
	// 57014: statement_timeout cancelled the query. 55P03: lock_timeout.
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && (pgErr.Code == "57014" || pgErr.Code == "55P03") {
		return Timeout()
	}
	return err
}

type requestIDKey struct{}

// WithRequestID stores the id that every error body and log line carries.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the id of the running request, or "" in a job.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// AddRequestID is a Huma transformer. An error that a handler returns has no request, so the id is added here.
func AddRequestID(ctx huma.Context, _ string, v any) (any, error) {
	body, ok := v.(*ErrorBody)
	if !ok {
		return v, nil
	}
	withID := *body
	withID.RequestID = RequestID(ctx.Context())
	return &withID, nil
}

// Install replaces the error model of Huma. Call it before the first operation is registered:
// Huma computes the validation messages and the error schema at registration.
var Install = sync.OnceFunc(func() {
	huma.NewError = func(status int, _ string, errs ...error) huma.StatusError {
		return fromHuma(status, errs)
	}
	huma.NewErrorWithContext = func(ctx huma.Context, status int, _ string, errs ...error) huma.StatusError {
		body := fromHuma(status, errs)
		if body.status >= http.StatusInternalServerError {
			slog.ErrorContext(ctx.Context(), "request failed",
				"request_id", RequestID(ctx.Context()),
				"operation", ctx.Operation().OperationID,
				"error", fmt.Sprint(errors.Join(errs...)))
		}
		return body
	}
	validation.MsgUnexpectedProperty = "kolom tidak dikenal"
	validation.MsgExpectedRequiredProperty = "%s" + requiredSuffix
	validation.MsgExpectedMinLength = "minimal %d karakter"
	validation.MsgExpectedMaxLength = "maksimal %d karakter"
	validation.MsgExpectedMinimumNumber = "minimal %v"
	validation.MsgExpectedMaximumNumber = "maksimal %v"
	validation.MsgExpectedMinItems = "minimal %d pilihan"
	validation.MsgExpectedMaxItems = "maksimal %d pilihan"
	validation.MsgExpectedBePattern = "harus berupa %s"
	validation.MsgExpectedOneOf = "harus salah satu dari \"%s\""
	validation.MsgExpectedRFC3339Date = "tanggal tidak valid"
	validation.MsgExpectedRFC4122UUID = "id tidak valid"
})

// fromHuma turns an error that Huma made before or around the handler into the error body.
func fromHuma(status int, errs []error) *ErrorBody {
	// A resolver can return its own error body, for example 409. The last one wins, as in Huma.
	details := make([]Detail, 0, len(errs))
	for _, err := range errs {
		if body, ok := errors.AsType[*ErrorBody](err); ok && body.status != http.StatusUnprocessableEntity {
			return body
		}
		if detail, ok := errors.AsType[*huma.ErrorDetail](err); ok {
			details = append(details, toDetail(detail))
		}
	}
	switch status {
	case http.StatusUnprocessableEntity:
		return ValidationFailed(details...)
	case http.StatusUnauthorized:
		return Unauthenticated()
	case http.StatusForbidden:
		return PermissionDenied()
	case http.StatusNotFound:
		return NotFound("Halaman tidak ditemukan.")
	case http.StatusRequestEntityTooLarge:
		return New(status, CodePayloadTooLarge, "Data yang dikirim terlalu besar.")
	}
	if status >= http.StatusInternalServerError {
		return New(status, CodeInternal, "Terjadi kesalahan pada sistem.")
	}
	// The text of a JSON error can quote the body, so the answer holds a fixed message (S03).
	return New(status, CodeBadRequest, "Permintaan tidak dapat dibaca.")
}

func toDetail(d *huma.ErrorDetail) Detail {
	path := strings.TrimPrefix(strings.TrimPrefix(d.Location, "body"), ".")
	// Huma reports a missing field on its parent and names the field in the text only.
	if field, ok := strings.CutSuffix(d.Message, requiredSuffix); ok {
		if path != "" && field != "" {
			path += "."
		}
		return Detail{Path: path + field, Code: "required", Message: "wajib diisi"}
	}
	code := "invalid"
	switch {
	case d.Message == validation.MsgUnexpectedProperty:
		code = "unknown_field"
	case strings.HasPrefix(d.Message, "required "): // a missing path, query, or header value
		return Detail{Path: path, Code: "required", Message: "wajib diisi"}
	}
	return Detail{Path: path, Code: code, Message: d.Message}
}

const requiredSuffix = " wajib diisi"

// Required is the detail of a field that is empty after a Resolve cleaned it.
func Required(path string) error {
	return &huma.ErrorDetail{Location: path, Message: requiredSuffix}
}
```

## `apierror/codes.go`

```go
package apierror

import "github.com/danielgtaylor/huma/v2"

// Code is the stable value that a client switches on. The contract lists every code as an enum, so the text map of the
// web apps fails its type check when a code is new (H05, FU12).
type Code string

const (
	CodeBadRequest            Code = "bad_request"
	CodeConflict              Code = "conflict"
	CodeIdempotencyInProgress Code = "idempotency_in_progress"
	CodeIdempotencyKeyReused  Code = "idempotency_key_reused"
	CodeInternal              Code = "internal"
	CodeInvalidCredentials    Code = "invalid_credentials" //nolint:gosec // the name of an error, not a secret
	CodeInvalidState          Code = "invalid_state"
	CodeMethodNotAllowed      Code = "method_not_allowed"
	CodeNotFound              Code = "not_found"
	CodePayloadTooLarge       Code = "payload_too_large"
	CodePermissionDenied      Code = "permission_denied"
	CodeRateLimited           Code = "rate_limited"
	CodeStaleVersion          Code = "stale_version"
	CodeTimeout               Code = "timeout"
	CodeUnauthenticated       Code = "unauthenticated"
	CodeUnavailable           Code = "unavailable"
	CodeValidationFailed      Code = "validation_failed"
)

// codes is the enum of the contract. A code of a module belongs here too: a client knows no modules.
var codes = []any{
	CodeBadRequest,
	CodeConflict,
	CodeIdempotencyInProgress,
	CodeIdempotencyKeyReused,
	CodeInternal,
	CodeInvalidCredentials,
	CodeInvalidState,
	CodeMethodNotAllowed,
	CodeNotFound,
	CodePayloadTooLarge,
	CodePermissionDenied,
	CodeRateLimited,
	CodeStaleVersion,
	CodeTimeout,
	CodeUnauthenticated,
	CodeUnavailable,
	CodeValidationFailed,
}

// Schema documents the type as an enum.
func (Code) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: codes, Description: "Stable value for the client"}
}
```

`TestContractListsEveryErrorCode` (`app-and-state.md`) compares the constants with the `enum` in the document.

How Huma makes errors, checked in its source:

- `huma.NewError(status, msg, errs...)` makes every error of Huma, and its type gives the error schema of the document.
- `huma.NewErrorWithContext` is called for errors during a request. Its default ignores the context and calls `NewError`. We replace
  both: the second one can log with the request id.
- A handler error that has `GetStatus() int` is written as it is. Any other error becomes `NewErrorWithContext(ctx, 500, …)`, so the
  cause is logged there, once (E05).
- An error from a handler has no request, so a transformer adds the request id.
- Huma's own detail holds the submitted value. `toDetail` drops it (S03).

## `httpserver/middleware.go`

```go
// Package httpserver holds the global middleware and the start and stop of the server (ADR 0004).
package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
	"uuid"

	"hris/api/internal/platform/apierror"
)

const (
	requestTimeout = 30 * time.Second
	// writeTimeout ends an answer that the client reads too slowly.
	writeTimeout = requestTimeout + 10*time.Second
	// maxBodyBytes is the ceiling for every route. Huma limits a JSON body to 1 MiB; a multipart operation sets
	// its own MaxBodyBytes, because Huma gives it no default (S06).
	maxBodyBytes = 25 << 20
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// Wrap adds the global middleware. The first line of the body is the outermost layer.
func Wrap(mux *http.ServeMux) http.Handler {
	return withRequestID(withLog(mux, withRecover(withHeaders(withLimits(withErrorBody(mux))))))
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !requestIDPattern.MatchString(id) {
			id = uuid.NewV7().String()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(apierror.WithRequestID(r.Context(), id)))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the deadline and flush of the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func withLog(mux *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ServeMux sets r.Pattern on a copy of the request, so this layer asks the mux itself.
		_, route := mux.Handler(r)
		start, sw, caller := time.Now(), &statusWriter{ResponseWriter: w}, &callerIDs{}
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), callerKey{}, caller)))
		if strings.HasPrefix(route, "GET /health") {
			return
		}
		level := slog.LevelInfo
		if sw.status == 401 || sw.status == 403 || sw.status == 429 || sw.status >= 500 {
			level = slog.LevelWarn
		}
		// The pattern, never the path or the query: both can hold personal data (S03).
		slog.LogAttrs(r.Context(), level, "request finished",
			slog.String("request_id", apierror.RequestID(r.Context())),
			slog.String("route", route),
			slog.Int("status", sw.status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("account_id", caller.account),
			slog.String("company_id", caller.company))
	})
}

type (
	callerKey struct{}
	callerIDs struct{ account, company string }
)

// SetCaller adds the ids of the caller to the request log. The route group knows them later than the log layer.
func SetCaller(ctx context.Context, accountID, companyID uuid.UUID) {
	if caller, ok := ctx.Value(callerKey{}).(*callerIDs); ok {
		caller.account, caller.company = accountID.String(), companyID.String()
	}
}

func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				// The value of a panic can hold data, so the log keeps the place only.
				slog.ErrorContext(r.Context(), "panic", "request_id", apierror.RequestID(r.Context()), "stack", string(debug.Stack()))
				WriteError(w, r, apierror.New(http.StatusInternalServerError, apierror.CodeInternal, "Terjadi kesalahan pada sistem."))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func withLimits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		connection := http.NewResponseController(w)
		if strings.HasSuffix(r.URL.Path, "/events") { // a stream has its own maximum life (C06)
			_ = connection.SetWriteDeadline(time.Time{}) // clears the deadline of an earlier request; a test recorder has none
			next.ServeHTTP(w, r)
			return
		}
		_ = connection.SetWriteDeadline(time.Now().Add(writeTimeout)) // a test recorder has none
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// withErrorBody gives the plain-text 404 and 405 of ServeMux the common error body.
func withErrorBody(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		probe := &discardWriter{header: http.Header{}}
		handler.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			WriteError(w, r, apierror.New(http.StatusMethodNotAllowed, apierror.CodeMethodNotAllowed, "Metode tidak didukung."))
			return
		}
		WriteError(w, r, apierror.NotFound("Halaman tidak ditemukan."))
	})
}

type discardWriter struct {
	header http.Header
	status int
}

func (w *discardWriter) Header() http.Header         { return w.header }
func (w *discardWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *discardWriter) WriteHeader(status int)      { w.status = status }

// WriteError writes the error body outside Huma.
func WriteError(w http.ResponseWriter, r *http.Request, body *apierror.ErrorBody) {
	body.RequestID = apierror.RequestID(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(body.GetStatus())
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(r.Context(), "write error answer", "error", err)
	}
}
```

- `ServeMux` answers 404 and 405 as plain text. `withErrorBody` asks the mux first and writes the common body.
- `ServeMux` sets `r.Pattern` on a copy of the request, so an outer layer does not see it. `withLog` asks the mux.
- `SetCaller` fills the ids of the caller into the log line. The route group calls it; the log layer runs outside and cannot see
  the actor.
- A handler that waits gets a cancelled `ctx` after 30 seconds. The query fails, and `apierror.From` answers 504. Do not use
  `http.TimeoutHandler`: it buffers the answer and breaks a stream.

## `httpserver/run.go`

```go
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// stopLimit is the time that running requests get. The supervisor must wait longer.
const stopLimit = 40 * time.Second

// Run serves until ctx ends. Then the readiness probe turns red, the server still answers for the drain time, so the
// proxy can send new requests elsewhere, and at last the running requests finish. Without a proxy, drain is 0.
func Run(ctx context.Context, addr string, handler http.Handler, probe *Probe, drain time.Duration) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }() // ends with Shutdown below
	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	probe.stopping.Store(true)
	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-time.After(drain):
	}
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopLimit)
	defer cancel()
	if err := server.Shutdown(stopCtx); err != nil {
		return fmt.Errorf("stop server: %w", errors.Join(err, server.Close()))
	}
	return nil
}
```

Order at a stop signal: `/health/ready` turns 503 → the server still serves for `API_DRAIN` → `Shutdown` waits for the running
requests (40 s) → the pools close.
Set `API_DRAIN` to twice the interval of the health check of the proxy. Without a proxy it is 0. The supervisor waits longer than
`API_DRAIN` + 40 s.

The SSE hub registers its end with `RegisterOnShutdown` (`live-updates`); add a parameter to `Run` with the first stream.

## `httpserver/health.go`

```go
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"hris/api/internal/platform/apierror"
)

// Check is one dependency of the readiness probe.
type Check func(ctx context.Context) error

// Probe tells the proxy whether this process takes new requests.
type Probe struct {
	stopping atomic.Bool
}

// AddHealth registers the two probes. They are not part of the contract.
func AddHealth(mux *http.ServeMux, checks map[string]Check) *Probe {
	probe := &Probe{}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if probe.stopping.Load() {
			WriteError(w, r, apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable, "Layanan sedang berhenti."))
			return
		}
		for name, check := range checks {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			err := check(ctx)
			cancel()
			if err != nil {
				slog.WarnContext(r.Context(), "not ready", "dependency", name, "error", err)
				WriteError(w, r, apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable, "Layanan belum siap."))
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return probe
}
```

## `ratelimit/ratelimit.go`

```go
// Package ratelimit counts attempts in fixed windows in Redis (S15).
package ratelimit

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/redis/go-redis/v9"

	"hris/api/internal/platform/apierror"
)

// The expiry is set with the first count in one step, so a crash never leaves a counter without an end.
var countScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return count`)

// Limiter allows a number of attempts per window.
type Limiter struct {
	redis *redis.Client
}

func New(client *redis.Client) *Limiter { return &Limiter{redis: client} }

// Allow counts one attempt and returns rate_limited above the limit.
// An unreachable Redis is an error: a sign-in then fails closed.
func (l *Limiter) Allow(ctx context.Context, key string, limit int64, window time.Duration) error {
	count, err := countScript.Run(ctx, l.redis, []string{"ratelimit:" + key}, window.Milliseconds()).Int64()
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	if count > limit {
		return apierror.RateLimited()
	}
	return nil
}

// ClientBucket is the key part of a client address. An IPv6 client controls a whole /64, so the /64 counts.
func ClientBucket(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return "unknown"
	}
	return prefix.String()
}
```

- A fixed window can let twice the limit pass around its edge. That is enough against guessing and against cost.
- Key: `<operation>:account:<id>` and `<operation>:client:<bucket>`. Count both.
- Losing Redis resets the counters and loses no data (ADR 0003).
