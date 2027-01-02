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

// RequireAny returns the asked keys that the actor holds, in the asked order, and an error when it holds none. The
// caller needs them when the keys differ in scope: a wider key reaches more rows.
func (a Actor) RequireAny(keys ...permission.Key) ([]permission.Key, error) {
	if a.AccountID == uuid.Nil() {
		return nil, apierror.Unauthenticated()
	}
	var held []permission.Key
	for _, key := range keys {
		if slices.Contains(a.keys, key) {
			held = append(held, key)
		}
	}
	if len(held) == 0 {
		return nil, apierror.PermissionDenied()
	}
	return held, nil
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
