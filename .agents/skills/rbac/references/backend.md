# RBAC: API

The registry is `apps/api/internal/platform/permission/` (planned). It imports no module. The code below was compiled with
Go 1.27 and Huma 2.41 on 2026-12-30; its keys are examples.

## Registry

```go
// Package permission is the registry of permission keys. It imports no module.
package permission

import "slices"

// Key is the right to do one task.
type Key string

// Reference is a choice that a form of another module needs.
type Reference string

// Scope says where a key works.
type Scope int

const (
	// Company keys work inside one Company.
	Company Scope = iota + 1
	// Group keys work in the Group mode only.
	Group
)

// The keys of the examples.
const (
	DivisionRead  Key = "division:read"
	DivisionWrite Key = "division:write"
	EmployeeRead  Key = "employee:read"
	EmployeeWrite Key = "employee:write"
)

// RefDivision is the choice of a Division.
const RefDivision Reference = "division"

// Def describes one key.
type Def struct {
	Scope      Scope
	Requires   []Key       // keys of the same module that this key needs
	References []Reference // choices of other modules that the task needs
}

var registry = map[Key]Def{
	DivisionRead:  {Scope: Company},
	DivisionWrite: {Scope: Company, Requires: []Key{DivisionRead}},
	EmployeeRead:  {Scope: Company, References: []Reference{RefDivision}},
	EmployeeWrite: {Scope: Company, Requires: []Key{EmployeeRead}, References: []Reference{RefDivision}},
}

// owners maps a reference to the read key of the module that owns the data.
var owners = map[Reference]Key{RefDivision: DivisionRead}

// Lookup returns the definition of a key.
func Lookup(k Key) (Def, bool) {
	d, ok := registry[k]
	return d, ok
}

// Opens reports whether one of the held keys may use the choice.
func Opens(held []Key, ref Reference) bool {
	return slices.ContainsFunc(held, func(k Key) bool {
		return k == owners[ref] || slices.Contains(registry[k].References, ref)
	})
}
```

A test walks the registry: each `Requires` names a key of the same module and scope, and each reference has an owner.

## Add a key

1. Add the constant and its `Def` with scope, `Requires`, and `References`. A read key lists a reference when the list of A
   has a filter by B.
2. Set the key on the operation as `x-permission`, and call `Require` with the same constant in the handler.
3. Regenerate `openapi.json` and the client.
4. When you remove or rename a key, plan what happens with stored rights that name it. An unknown stored key gives nothing.

## Check in the handler

```go
func (h *handlers) list(ctx context.Context, in *listInput) (*listOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.EmployeeRead); err != nil {
		return nil, err
	}
	// one service call
}
```

- `Require` is the first check of the handler (S01). The session, its audience, and the Company were checked before it, by the
  middleware of the route group.
- Sub-routes such as `/export` and `/{id}/status` have their own check.
- `act.CompanyID` is the checked Company. A handler never reads the header itself. In a Group operation it is empty: the
  body names the Companies, and the service checks each one.
- The rights are loaded on each request (ADR 0010), so a change applies at the next request. Do not cache them.
- An actor grants only rights that it holds, and never changes its own (S14).

`x-permission` holds the key, `"session"` for a `/me/*` operation, or `"public"`. A test compares the document with the
registry and fails for an operation without a value (H08).

## Options endpoint

`GET <base of B>/options`, in the module that owns B. One per reference. `RequireReference` passes when
`permission.Opens` is true for the keys of the actor.

```go
// Option is one choice for a form of another module. It never gets a fourth field.
type Option struct {
	ID    uuid.UUID `json:"id"`
	Label string    `json:"label"`
	Hint  string    `json:"hint" doc:"Tells two equal labels apart. Can be empty."`
}

type optionsInput struct {
	Q   string      `query:"q" maxLength:"64" doc:"Search text"`
	IDs []uuid.UUID `query:"ids" maxItems:"20" doc:"Labels of ids that the URL holds"`
}

type optionsOutput struct {
	Body struct {
		Items []Option `json:"items"`
	}
}

// In routes.go, next to the other operations. The group r.HR adds the prefix /hr.
	huma.Register(r.HR, huma.Operation{
		OperationID: "list-division-options",
		Method:      http.MethodGet,
		Path:        "/divisions/options",
		Extensions:  map[string]any{"x-reference": permission.RefDivision},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests},
	}, h.options)

func (h *handlers) options(ctx context.Context, in *optionsInput) (*optionsOutput, error) {
	act := actor.From(ctx)
	if err := act.RequireReference(permission.RefDivision); err != nil {
		return nil, err
	}
	items, err := h.svc.Options(ctx, act, in.Q, in.IDs)
	if err != nil {
		return nil, toAPIError(err)
	}
	out := &optionsOutput{}
	out.Body.Items = items
	return out, nil
}
```

- `q` gives active rows of the Company, sorted by label, at most 20, no cursor. More matches mean: type more. The query runs in
  `db.ListRead` and follows the search path of `backend-database` → `references/performance.md`.
- An option of a person shows name and number. It never holds specific personal data (S29).
- `ids` gives the labels of an id in the URL, for example of a filter. The same scope holds. An unknown or inactive id is
  left out. The label of a stored choice comes from the record itself, through its join.
- `q` can hold a name of a person. The web app sends it in a POST server function, and the API log holds no query values
  (S03, FS11).
- Return an empty list, not `null`, when nothing matches.
- The endpoint has a rate limit (S15), because it can list names.
- `/me/*` forms use an options endpoint under `/me/`. It needs a session only, so it shows only what each employee may know.

## The save

The service checks each foreign id again inside the transaction: in this Company, else 404, and active, else 409
`invalid_state`. A composite foreign key `(company_id, <ref>_id)` backs it (D13, S09).
