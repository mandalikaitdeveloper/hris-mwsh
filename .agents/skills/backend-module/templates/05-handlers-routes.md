# Template 05: `handlers_hr.go`, `handlers_me.go`, `routes.go`

Add the keys to the registry first (`rbac` → `references/backend.md`). Rules: S01, S20, H01, H05, H08.

## `division`

`handlers_hr.go`. Every handler has the same shape: actor, `Require`, one service call, answer:

```go
package division

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

type handlers struct {
	svc *Service
}

func (h *handlers) list(ctx context.Context, in *ListInput) (*listOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.DivisionRead); err != nil {
		return nil, err
	}
	page, err := h.svc.List(ctx, act, *in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &listOutput{Body: page}, nil
}

func (h *handlers) get(ctx context.Context, in *idInput) (*output, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.DivisionRead); err != nil {
		return nil, err
	}
	division, err := h.svc.Get(ctx, act, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &output{Body: division}, nil
}

func (h *handlers) create(ctx context.Context, in *createInput) (*output, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.DivisionWrite); err != nil {
		return nil, err
	}
	division, err := h.svc.Create(ctx, act, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &output{Body: division}, nil
}

func (h *handlers) update(ctx context.Context, in *updateInput) (*output, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.DivisionWrite); err != nil {
		return nil, err
	}
	division, err := h.svc.Update(ctx, act, in.ID, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &output{Body: division}, nil
}

func (h *handlers) delete(ctx context.Context, in *idInput) (*struct{}, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.DivisionWrite); err != nil {
		return nil, err
	}
	return nil, toAPIError(h.svc.Delete(ctx, act, in.ID))
}
```

`routes.go`:

```go
package division

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// Register adds the operations. Each one declares its key; the route group and the handler check it (S01, H08).
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"division"}

	huma.Register(r.HR, huma.Operation{
		OperationID: "list-divisions", Method: http.MethodGet, Path: "/divisions", Tags: tags,
		Summary:    "List the active divisions of the Company",
		Extensions: map[string]any{"x-permission": permission.DivisionRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.list)
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-division", Method: http.MethodGet, Path: "/divisions/{id}", Tags: tags,
		Summary:    "Get one division",
		Extensions: map[string]any{"x-permission": permission.DivisionRead},
		Errors:     []int{401, 403, 404},
	}, h.get)
	huma.Register(r.HR, huma.Operation{
		OperationID: "create-division", Method: http.MethodPost, Path: "/divisions", Tags: tags,
		Summary:       "Create a division",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.DivisionWrite},
		Errors:        []int{400, 401, 403, 404, 409},
	}, h.create)
	huma.Register(r.HR, huma.Operation{
		OperationID: "update-division", Method: http.MethodPut, Path: "/divisions/{id}", Tags: tags,
		Summary:    "Replace the code and the name of a division",
		Extensions: map[string]any{"x-permission": permission.DivisionWrite},
		Errors:     []int{400, 401, 403, 404, 409},
	}, h.update)
	huma.Register(r.HR, huma.Operation{
		OperationID: "delete-division", Method: http.MethodDelete, Path: "/divisions/{id}", Tags: tags,
		Summary:       "Delete a division",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.DivisionWrite},
		Errors:        []int{401, 403, 404},
	}, h.delete)
}
```

## `employee`: an action and a `/me/*` operation

`handlers_me.go`:

```go
package employee

import (
	"context"

	"hris/api/internal/platform/actor"
)

// profile takes no id: the person and the Company come from the session (S05).
func (h *handlers) profile(ctx context.Context, _ *struct{}) (*profileOutput, error) {
	profile, err := h.svc.Profile(ctx, actor.From(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &profileOutput{Body: profile}, nil
}
```

`routes.go`:

```go
package employee

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// Register adds the operations of both route groups.
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"employee"}

	huma.Register(r.HR, huma.Operation{
		OperationID: "list-employees", Method: http.MethodGet, Path: "/employees", Tags: tags,
		Summary:    "List the employees of the Company",
		Extensions: map[string]any{"x-permission": permission.EmployeeRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.list)
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-employee", Method: http.MethodGet, Path: "/employees/{id}", Tags: tags,
		Summary:    "Get one employee",
		Extensions: map[string]any{"x-permission": permission.EmployeeRead},
		Errors:     []int{401, 403, 404},
	}, h.get)
	huma.Register(r.HR, huma.Operation{
		OperationID: "create-employee", Method: http.MethodPost, Path: "/employees", Tags: tags,
		Summary:       "Create an employee",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.EmployeeWrite},
		Errors:        []int{400, 401, 403, 404, 409},
	}, h.create)
	huma.Register(r.HR, huma.Operation{
		OperationID: "update-employee", Method: http.MethodPut, Path: "/employees/{id}", Tags: tags,
		Summary:    "Replace the editable fields of an employee",
		Extensions: map[string]any{"x-permission": permission.EmployeeWrite},
		Errors:     []int{400, 401, 403, 404, 409},
	}, h.update)
	huma.Register(r.HR, huma.Operation{
		OperationID: "suspend-employee", Method: http.MethodPost, Path: "/employees/{id}/suspend", Tags: tags,
		Summary:    "Suspend an active employee",
		Extensions: map[string]any{"x-permission": permission.EmployeeSuspend},
		Errors:     []int{401, 403, 404, 409},
	}, h.suspend)

	huma.Register(r.HR, huma.Operation{
		OperationID: "bulk-suspend-employees", Method: http.MethodPost, Path: "/employees/bulk-suspend", Tags: tags,
		Summary:    "Suspend several employees, with one result per employee",
		Extensions: map[string]any{"x-permission": permission.EmployeeSuspend},
		Errors:     []int{400, 401, 403, 404},
	}, h.bulkSuspend)

	// The group documents "session" as the access of a /me operation.
	huma.Register(r.Me, huma.Operation{
		OperationID: "get-my-profile", Method: http.MethodGet, Path: "/profile", Tags: tags,
		Summary: "Get the own profile",
		Errors:  []int{401, 404},
	}, h.profile)
}
```

`handlers_hr.go` follows `division`. The action uses its own key:

```go
func (h *handlers) suspend(ctx context.Context, in *idInput) (*output, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.EmployeeSuspend); err != nil {
		return nil, err
	}
	employee, err := h.svc.Suspend(ctx, act, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &output{Body: employee}, nil
}
```

Notes:

- `r.HR` adds `/hr`, the bearer scheme, and the header `X-Company-Id` to the document. `r.Me` adds `/me` and `"x-permission":
  "session"`.
- A handler that returns `nil, nil` answers with `DefaultStatus` and no body.
- Never read the header of the Company or the session in a handler. `act.CompanyID` is the checked value.
- A field of the input that the design does not need for this area stays out. Two areas share the service, not the input type.
