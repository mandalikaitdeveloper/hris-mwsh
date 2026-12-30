# Template 04: `service.go`

Business rules, transactions, calls to other modules, audit (A04, D03, S02). No HTTP and no SQL. The actor is a parameter, so a
test and
a job pass their own.

## `division`

```go
package division

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/division/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

const (
	archiveAfterDays = 30
	purgeAfterDays   = 365
	retentionBatch   = 1000
)

// Get returns one active division. Errors: ErrNotFound.
func (s *Service) Get(ctx context.Context, a actor.Actor, id uuid.UUID) (DivisionDTO, error) {
	var out DivisionDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := find(ctx, tx, a.CompanyID, id)
		out = toDTO(row)
		return err
	})
	return out, err
}

// List returns one page of active divisions. Errors: validation_failed for an unknown sort or a bad cursor.
func (s *Service) List(ctx context.Context, a actor.Actor, in ListInput) (pagination.CursorPage[DivisionDTO], error) {
	var none pagination.CursorPage[DivisionDTO]
	sort, err := pagination.ParseSort(in.Sort, sortColumns, defaultSort)
	if err != nil {
		return none, err
	}
	seek, err := pagination.ParseCursor(in.Cursor, sort)
	if err != nil {
		return none, err
	}
	var rows []store.Division
	err = db.ListRead(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err = list(ctx, tx, a.CompanyID, sort, seek, in.Limit)
		return err
	})
	if err != nil {
		return none, err
	}
	return pagination.Page(rows, in.Limit, sort, position(sort), toDTO)
}

// Create adds a division. Errors: ErrCodeTaken.
func (s *Service) Create(ctx context.Context, a actor.Actor, in DivisionInput) (DivisionDTO, error) {
	var out DivisionDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := insert(ctx, tx, store.InsertDivisionParams{
			ID: uuid.NewV7(), CompanyID: a.CompanyID, Code: in.Code, Name: in.Name,
		})
		if err != nil {
			return err
		}
		out = toDTO(row)
		return audit.Record(ctx, tx, audit.Entry{Actor: a, Action: "division.create", EntityID: row.ID})
	})
	return out, err
}

// Update replaces the code and the name. Errors: ErrNotFound, ErrStaleVersion, ErrCodeTaken.
func (s *Service) Update(ctx context.Context, a actor.Actor, id uuid.UUID, in DivisionUpdateInput) (DivisionDTO, error) {
	var out DivisionDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := update(ctx, tx, store.UpdateDivisionParams{
			CompanyID: a.CompanyID, ID: id, Version: in.Version, Code: in.Code, Name: in.Name,
		})
		if err != nil {
			return err
		}
		out = toDTO(row)
		return audit.Record(ctx, tx, audit.Entry{
			Actor: a, Action: "division.update", EntityID: id, Changed: []string{"code", "name"},
		})
	})
	return out, err
}

// Delete marks a division as deleted. Its code is free again. Errors: ErrNotFound.
func (s *Service) Delete(ctx context.Context, a actor.Actor, id uuid.UUID) error {
	return db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := softDelete(ctx, tx, a.CompanyID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: a, Action: "division.delete", EntityID: id})
	})
}

// RequireActive locks an active division until the transaction of the caller ends, so nobody can delete it in
// between. Another module calls it before it stores the id. Errors: ErrNotFound.
func (s *Service) RequireActive(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	return lock(ctx, tx, companyID, id)
}

// ApplyRetention archives and purges the deleted divisions of one Company in batches (D11). Safe to repeat (J03).
func (s *Service) ApplyRetention(ctx context.Context, companyID uuid.UUID) error {
	for _, step := range []func(context.Context, pgx.Tx, uuid.UUID) (int64, error){archive, purge} {
		for {
			var moved int64
			err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
				var err error
				moved, err = step(ctx, tx, companyID)
				return err
			})
			if err != nil {
				return fmt.Errorf("division retention: %w", err)
			}
			if moved < retentionBatch {
				break
			}
		}
	}
	return nil
}
```

## `employee`: another module, a job, an own row

```go
package employee

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/employee/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

// Get returns one employee of the Company. Errors: ErrNotFound, also for an employee of another Company.
func (s *Service) Get(ctx context.Context, a actor.Actor, id uuid.UUID) (EmployeeDTO, error) {
	row, err := s.read(ctx, a.CompanyID, id)
	return toDTO(row), err
}

// Profile returns the own row of the caller (S05). Errors: ErrNotFound.
func (s *Service) Profile(ctx context.Context, a actor.Actor) (ProfileDTO, error) {
	id, err := a.Self()
	if err != nil {
		return ProfileDTO{}, err
	}
	row, err := s.read(ctx, a.CompanyID, id)
	return ProfileDTO{Number: row.Number, FullName: row.FullName}, err
}

func (s *Service) read(ctx context.Context, companyID, id uuid.UUID) (store.Employee, error) {
	var row store.Employee
	err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		row, err = find(ctx, tx, companyID, id)
		return err
	})
	return row, err
}

// List returns one page of employees. Errors: validation_failed for an unknown sort or a bad cursor.
func (s *Service) List(ctx context.Context, a actor.Actor, in ListInput) (pagination.CursorPage[EmployeeDTO], error) {
	var none pagination.CursorPage[EmployeeDTO]
	sort, err := pagination.ParseSort(in.Sort, sortColumns, defaultSort)
	if err != nil {
		return none, err
	}
	seek, err := pagination.ParseCursor(in.Cursor, sort)
	if err != nil {
		return none, err
	}
	var rows []store.Employee
	err = db.ListRead(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err = list(ctx, tx, a.CompanyID, in, sort, seek)
		return err
	})
	if err != nil {
		return none, err
	}
	return pagination.Page(rows, in.Limit, sort, position(sort), toDTO)
}

// Create adds an employee. Errors: ErrNumberTaken, division.ErrNotFound.
func (s *Service) Create(ctx context.Context, a actor.Actor, in EmployeeInput) (EmployeeDTO, error) {
	var out EmployeeDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.divisions.RequireActive(ctx, tx, a.CompanyID, in.DivisionID); err != nil {
			return err
		}
		row, err := insert(ctx, tx, store.InsertEmployeeParams{
			ID: uuid.NewV7(), CompanyID: a.CompanyID, DivisionID: in.DivisionID, Number: in.Number, FullName: in.FullName,
		})
		if err != nil {
			return err
		}
		out = toDTO(row)
		return audit.Record(ctx, tx, audit.Entry{Actor: a, Action: "employee.create", EntityID: row.ID})
	})
	return out, err
}

// Update replaces the editable fields. Errors: ErrNotFound, ErrStaleVersion, ErrNumberTaken, division.ErrNotFound.
func (s *Service) Update(ctx context.Context, a actor.Actor, id uuid.UUID, in EmployeeUpdateInput) (EmployeeDTO, error) {
	var out EmployeeDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.divisions.RequireActive(ctx, tx, a.CompanyID, in.DivisionID); err != nil {
			return err
		}
		row, err := update(ctx, tx, store.UpdateEmployeeParams{
			CompanyID: a.CompanyID, ID: id, Version: in.Version,
			DivisionID: in.DivisionID, Number: in.Number, FullName: in.FullName,
		})
		if err != nil {
			return err
		}
		out = toDTO(row)
		// The names of the fields only: a name of a person never enters the audit log (S28).
		return audit.Record(ctx, tx, audit.Entry{
			Actor: a, Action: "employee.update", EntityID: id, Changed: []string{"division_id", "number", "full_name"},
		})
	})
	return out, err
}

// Suspend ends the active status and plans the notice in the same transaction (J02).
// Errors: ErrNotFound, ErrNotActive.
func (s *Service) Suspend(ctx context.Context, a actor.Actor, id uuid.UUID) (EmployeeDTO, error) {
	var out EmployeeDTO
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := suspend(ctx, tx, a.CompanyID, id)
		if err != nil {
			return err
		}
		out = toDTO(row)
		err = audit.Record(ctx, tx, audit.Entry{
			Actor: a, Action: "employee.suspend", EntityID: id,
			Details: map[string]any{"before": "active", "after": "suspended"},
		})
		if err != nil {
			return err
		}
		_, err = s.queue.InsertTx(ctx, tx, SuspendNoticeArgs{CompanyID: a.CompanyID, EmployeeID: id}, nil)
		if err != nil {
			return fmt.Errorf("plan suspend notice: %w", err)
		}
		return nil
	})
	return out, err
}

// SendSuspendNotice sends the notice once. A repeat after success does nothing (J03). Errors: ErrNotFound.
func (s *Service) SendSuspendNotice(ctx context.Context, companyID, employeeID uuid.UUID) error {
	row, err := s.read(ctx, companyID, employeeID)
	if err != nil {
		return err
	}
	if row.SuspendNoticeAt != nil {
		return nil
	}
	// Outside the transaction (D03). A crash before the mark repeats the call, so the provider gets a stable key.
	if err := s.notifier.EmployeeSuspended(ctx, employeeID, employeeID); err != nil {
		return fmt.Errorf("send suspend notice: %w", err)
	}
	return db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		return markSuspendNotice(ctx, tx, companyID, employeeID)
	})
}
```

Notes:

- Returning an error rolls back. Return `out` only together with its error, as above: a caller must not use it when `err` is not nil.
- `Suspend` needs no `Idempotency-Key`: the condition `status = 'active'` refuses a repeat (S11 → state guard). It still needs the
  approved
  row in the module README.
- `SendSuspendNotice` calls the outside system between two transactions, never inside one (D03).
- `Profile` takes the id from the actor and has no parameter that a client fills (S05).
- Aim for 50 lines per method (G11).
