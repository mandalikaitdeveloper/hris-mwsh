# Template 02: `module.go`, `errors.go`, `dto.go`

Rules: A01, E01–E04, H02, H04, S10.

## `division`

`module.go`:

```go
// Package division holds the divisions of a Company: code and name.
// Owns the tables divisions and divisions_deleted. Depends on no other module.
package division

import "github.com/jackc/pgx/v5/pgxpool"

// Service holds the business rules. Another module uses only its exported methods (A02).
type Service struct {
	pool *pgxpool.Pool
}

// New makes the service. Only internal/app calls it (A06).
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}
```

`errors.go`:

```go
package division

import (
	"errors"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
)

var (
	// ErrNotFound means that no active division of the Company has this id.
	ErrNotFound = errors.New("division not found")
	// ErrCodeTaken means that an active division of the Company already uses the code.
	ErrCodeTaken = errors.New("division code is taken")
	// ErrStaleVersion means that the division changed after the caller read it.
	ErrStaleVersion = errors.New("division version is stale")
)

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierror.NotFound("Divisi tidak ditemukan.")
	case errors.Is(err, ErrCodeTaken):
		return apierror.Conflict("code", "Kode divisi sudah dipakai.")
	case errors.Is(err, ErrStaleVersion):
		return apierror.StaleVersion()
	default:
		return apierror.From(err)
	}
}

// mapWriteError turns a violated constraint into a business error (E03).
func mapWriteError(err error) error {
	if db.IsConstraint(err, "divisions_code_active_uq") {
		return ErrCodeTaken
	}
	return err
}
```

`dto.go`:

```go
package division

import (
	"strings"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/division/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/pagination"
)

// DivisionDTO is one division in an answer.
type DivisionDTO struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Version   int32     `json:"version" doc:"Send it back with the next edit"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toDTO(row store.Division) DivisionDTO {
	return DivisionDTO{
		ID: row.ID, Code: row.Code, Name: row.Name, Version: row.Version,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// DivisionInput is the body of a create. Huma refuses each field that is not here (H02, S10).
type DivisionInput struct {
	Code string `json:"code" minLength:"1" maxLength:"32" pattern:"^[A-Z0-9-]+$" patternDescription:"huruf besar, angka, atau tanda hubung"`
	Name string `json:"name" minLength:"1" maxLength:"200"`
}

// Resolve runs after the tags are checked. It trims the text and checks what is left.
func (in *DivisionInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return []error{apierror.Required(path.With("name"))}
	}
	return nil
}

// DivisionUpdateInput is the body of an edit. Version is the one that the form read (D12).
type DivisionUpdateInput struct {
	DivisionInput

	Version int32 `json:"version" minimum:"1"`
}

// ListInput holds the query of the list.
type ListInput struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	Sort   string `query:"sort" maxLength:"32" doc:"name or created_at; a leading - sorts descending. Default name"`
	Cursor string `query:"cursor" maxLength:"1024" doc:"next_cursor of the page before, with the same sort"`
}

type (
	idInput struct {
		ID uuid.UUID `path:"id"`
	}
	createInput struct{ Body DivisionInput }
	updateInput struct {
		ID   uuid.UUID `path:"id"`
		Body DivisionUpdateInput
	}
	output     struct{ Body DivisionDTO }
	listOutput struct {
		Body pagination.CursorPage[DivisionDTO]
	}
)
```

- The names carry the entity, because Huma names a schema by the Go type alone (H04).
- `Resolve` runs after the tags. It trims, then checks what is left. It must be on the pointer.
- Write the path parameter into each input. Huma 2.41 skips the fields of an unexported embedded struct without an error: the id stays the nil UUID, and
  each call answers 404. The body is always the field `Body`.

## `employee`

`module.go`. The module declares the interface that it needs from outside (A07):

```go
// Package employee holds the employees of a Company. Its code is the example of Company data.
// Owns the table employees. Depends on division (to check a chosen division).
package employee

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/division"
	"hris/api/internal/platform/jobs"
)

// Notifier sends messages outside the system. It is an interface because a real and a fake one exist (A07).
type Notifier interface {
	// EmployeeSuspended sends the notice. key is the same on each repeat, so the provider can drop a double.
	EmployeeSuspended(ctx context.Context, key, employeeID uuid.UUID) error
}

// Service holds the business rules. Another module uses only its exported methods (A02).
type Service struct {
	pool      *pgxpool.Pool
	queue     *jobs.Client
	divisions *division.Service
	notifier  Notifier
}

// New makes the service. Only internal/app calls it (A06).
func New(pool *pgxpool.Pool, queue *jobs.Client, divisions *division.Service, notifier Notifier) *Service {
	return &Service{pool: pool, queue: queue, divisions: divisions, notifier: notifier}
}
```

`errors.go`. It also maps the error of `division` that its form can cause:

```go
package employee

import (
	"errors"

	"hris/api/internal/modules/division"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
)

var (
	ErrNotFound     = errors.New("employee not found")
	ErrNumberTaken  = errors.New("employee number is taken")
	ErrStaleVersion = errors.New("employee version is stale")
	ErrNotActive    = errors.New("employee is not active")
)

func toAPIError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierror.NotFound("Karyawan tidak ditemukan.")
	case errors.Is(err, division.ErrNotFound): // the error of another module, seen from this form
		return apierror.NotFound("Divisi yang dipilih tidak ditemukan.")
	case errors.Is(err, ErrNumberTaken):
		return apierror.Conflict("number", "Nomor karyawan sudah dipakai.")
	case errors.Is(err, ErrStaleVersion):
		return apierror.StaleVersion()
	case errors.Is(err, ErrNotActive):
		return apierror.InvalidState("Karyawan ini tidak aktif.")
	default:
		return apierror.From(err)
	}
}

func mapWriteError(err error) error {
	if db.IsConstraint(err, "employees_number_uq") {
		return ErrNumberTaken
	}
	return err
}
```

`dto.go`. `/hr` and `/me` have different types:

```go
package employee

import (
	"strings"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/employee/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/pagination"
)

type EmployeeDTO struct {
	ID         uuid.UUID `json:"id"`
	DivisionID uuid.UUID `json:"division_id"`
	Number     string    `json:"number"`
	FullName   string    `json:"full_name"`
	Status     string    `json:"status" enum:"active,suspended"`
	Version    int32     `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func toDTO(row store.Employee) EmployeeDTO {
	return EmployeeDTO{
		ID: row.ID, DivisionID: row.DivisionID, Number: row.Number, FullName: row.FullName,
		Status: row.Status, Version: row.Version, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// ProfileDTO is what an employee sees of the own row. It is a type of its own, so a new HR field never leaks to /me.
type ProfileDTO struct {
	Number   string `json:"number"`
	FullName string `json:"full_name"`
}

type EmployeeInput struct {
	DivisionID uuid.UUID `json:"division_id"`
	Number     string    `json:"number" minLength:"1" maxLength:"32"`
	FullName   string    `json:"full_name" minLength:"1" maxLength:"200"`
}

func (in *EmployeeInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	in.Number, in.FullName = strings.TrimSpace(in.Number), strings.TrimSpace(in.FullName)
	var errs []error
	if in.Number == "" {
		errs = append(errs, apierror.Required(path.With("number")))
	}
	if in.FullName == "" {
		errs = append(errs, apierror.Required(path.With("full_name")))
	}
	return errs
}

type EmployeeUpdateInput struct {
	EmployeeInput

	Version int32 `json:"version" minimum:"1"`
}

type ListInput struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	Sort   string `query:"sort" maxLength:"32" doc:"full_name or created_at; a leading - sorts descending"`
	Cursor string `query:"cursor" maxLength:"1024"`
	Status string `query:"status" enum:"active,suspended"`
	// The nil UUID means "all divisions".
	DivisionID uuid.UUID `query:"division_id"`
	Q          string    `query:"q" minLength:"2" maxLength:"100" doc:"Part of the name"`
}

type (
	idInput struct {
		ID uuid.UUID `path:"id"`
	}
	createInput struct{ Body EmployeeInput }
	updateInput struct {
		ID   uuid.UUID `path:"id"`
		Body EmployeeUpdateInput
	}
	output     struct{ Body EmployeeDTO }
	listOutput struct {
		Body pagination.CursorPage[EmployeeDTO]
	}
	bulkInput     struct{ Body EmployeeBulkInput }
	bulkOutput    struct{ Body EmployeeBulkResult }
	profileOutput struct{ Body ProfileDTO }
)

type EmployeeBulkInput struct {
	IDs []uuid.UUID `json:"ids" minItems:"1" maxItems:"100" uniqueItems:"true"`
}

// EmployeeBulkResult has one item per sent id, in the same order (H09).
type EmployeeBulkResult struct {
	Results []EmployeeBulkItem `json:"results" nullable:"false"`
}

type EmployeeBulkItem struct {
	ID      uuid.UUID     `json:"id"`
	Outcome string        `json:"outcome" enum:"done,failed"`
	Code    apierror.Code `json:"code,omitempty"`
}
```
