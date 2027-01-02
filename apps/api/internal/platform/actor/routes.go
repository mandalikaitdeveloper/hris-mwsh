package actor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

const (
	// KeyExtension names the permission key of an operation in the contract (H08). A []permission.Key means that one
	// of the keys is enough.
	KeyExtension = "x-permission"
	// ReferenceExtension names the reference of an options endpoint (S27).
	ReferenceExtension = "x-reference"
	// sessionAccess is the value of x-permission for an operation that needs a session and no key. It is no key of
	// the registry, so no check may treat it as one.
	sessionAccess = "session"

	companyHeader = "X-Company-Id"
	// backgroundHeader marks a read that no person asked for: a poll, a refetch, a stream (S31).
	backgroundHeader = "X-Background-Read"
)

// Credentials is what a request claims. The Authenticator proves it.
type Credentials struct {
	Token    string
	Audience Audience
	// CompanyID is the claimed Company of an /hr operation. It is nil for a Group operation, for /me, and for an
	// own-account operation without the header.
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
	// Account is /hr/session and /hr/account/*: the own Account in the HR app, with no key (ADR 0022).
	Account huma.API
}

// NewRoutes makes the route groups.
func NewRoutes(api huma.API, authenticate Authenticator) Routes {
	hr := huma.NewGroup(api, "/hr")
	hr.UseSimpleModifier(documentBearer)
	hr.UseSimpleModifier(documentBackground)
	hr.UseSimpleModifier(documentCompany)
	hr.UseMiddleware(guard(api, authenticate, AudienceHR, claimedCompany, declaredAccess))

	group := huma.NewGroup(api, "/hr/group")
	group.UseSimpleModifier(documentBearer)
	group.UseSimpleModifier(documentBackground)
	group.UseMiddleware(guard(api, authenticate, AudienceHR, noCompany, declaredAccess))

	me := huma.NewGroup(api, "/me")
	me.UseSimpleModifier(documentBearer)
	me.UseSimpleModifier(documentBackground)
	me.UseSimpleModifier(documentSession)
	me.UseMiddleware(guard(api, authenticate, AudienceEmployee, noCompany, ownRows))

	account := huma.NewGroup(api, "/hr")
	account.UseSimpleModifier(documentBearer)
	account.UseSimpleModifier(documentBackground)
	account.UseSimpleModifier(documentOptionalCompany)
	account.UseSimpleModifier(documentSession)
	account.UseMiddleware(guard(api, authenticate, AudienceHR, optionalCompany, ownAccount))

	return Routes{Public: api, HR: hr, Group: group, Me: me, Account: account}
}

// guard runs before Huma reads the body: a caller without the key learns nothing about the fields.
func guard(
	api huma.API, authenticate Authenticator, audience Audience, company companyOf, access accessCheck,
) func(huma.Context, func(huma.Context)) {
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
		if err := authorize(a, ctx.Operation(), audience, access); err != nil {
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

// optionalCompany reads the Company when the request names one, for the keys of the session answer.
func optionalCompany(ctx huma.Context) (*uuid.UUID, error) {
	if ctx.Header(companyHeader) == "" {
		return nil, nil
	}
	return claimedCompany(ctx)
}

func authorize(a Actor, op *huma.Operation, audience Audience, access accessCheck) error {
	if a.Audience != audience {
		return apierror.Unauthenticated()
	}
	return access(a, op)
}

// accessCheck is the rule of one route group, after the session and its audience passed.
type accessCheck func(a Actor, op *huma.Operation) error

// declaredAccess checks the key, the list of keys, or the reference of an /hr operation.
func declaredAccess(a Actor, op *huma.Operation) error {
	if keys, ok := op.Extensions[KeyExtension].([]permission.Key); ok {
		if slices.Contains(keys, sessionAccess) {
			return apierror.PermissionDenied() // as for the single value below
		}
		_, err := a.RequireAny(keys...)
		return err
	}
	switch key := declared(op, KeyExtension); key {
	case "":
		if ref := declared(op, ReferenceExtension); ref != "" {
			return a.RequireReference(permission.Reference(ref))
		}
		// An /hr operation that declares nothing is closed. TestEveryOperationDeclaresItsAccess finds it.
		return apierror.PermissionDenied()
	case sessionAccess:
		// Only the own-account group may be open to every session.
		return apierror.PermissionDenied()
	default:
		return a.Require(permission.Key(key))
	}
}

func ownRows(a Actor, _ *huma.Operation) error {
	_, err := a.Self()
	return err
}

// ownAccount never calls Require. So an operation that declares a key or a reference here is closed: nothing
// would check it.
func ownAccount(_ Actor, op *huma.Operation) error {
	if declared(op, KeyExtension) != sessionAccess || declared(op, ReferenceExtension) != "" {
		return apierror.PermissionDenied()
	}
	return nil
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
		body = apierror.New(http.StatusInternalServerError, apierror.CodeInternal, "Terjadi kendala di sistem.")
		slog.ErrorContext(ctx.Context(), "authentication failed", "request_id", apierror.RequestID(ctx.Context()), "error", err)
	}
	if writeErr := huma.WriteErr(api, ctx, body.GetStatus(), body.Message, body); writeErr != nil {
		slog.WarnContext(ctx.Context(), "write error answer", "error", writeErr)
	}
}

func documentSession(op *huma.Operation) {
	extensions := map[string]any{KeyExtension: sessionAccess}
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
	addCompanyHeader(op, &huma.Param{Required: true, Description: "The active Company. The API checks it on each request."})
}

func documentOptionalCompany(op *huma.Operation) {
	addCompanyHeader(op, &huma.Param{Description: "The Company whose keys the answer holds. The API checks it."})
}

func addCompanyHeader(op *huma.Operation, param *huma.Param) {
	param.Name, param.In = companyHeader, "header"
	param.Schema = &huma.Schema{Type: huma.TypeString, Format: "uuid"}
	op.Parameters = append(op.Parameters[:len(op.Parameters):len(op.Parameters)], param)
}
