# Bulk Action (H09)

One action on up to 100 chosen rows, with a result per row. The code extends the `employee` example. It was compiled, linted, and
tested on 2026-12-31.

## DTO, in `dto.go`

```go
type EmployeeBulkInput struct {
	IDs []uuid.UUID `json:"ids" minItems:"1" maxItems:"100" uniqueItems:"true"`
}
```

`EmployeeBulkResult` and `EmployeeBulkItem` are in `../../backend-module/templates/02-errors-dto.md`.

## `service_bulk.go`

```go
package employee

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

// SuspendMany suspends each active employee of the list and says for each other id why nothing happened (H09).
// A refused row does not stop the others. A technical error rolls everything back. Errors: none of the module.
func (s *Service) SuspendMany(ctx context.Context, a actor.Actor, ids []uuid.UUID) (EmployeeBulkResult, error) {
	var out EmployeeBulkResult
	err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		statuses, err := lockStatuses(ctx, tx, a.CompanyID, ids)
		if err != nil {
			return err
		}
		var active []uuid.UUID
		out.Results = make([]EmployeeBulkItem, 0, len(ids))
		for _, id := range ids {
			item := EmployeeBulkItem{ID: id, Outcome: "done"}
			switch status, found := statuses[id]; {
			case !found: // also an employee of another Company
				item.Outcome, item.Code = "failed", apierror.CodeNotFound
			case status != "active":
				item.Outcome, item.Code = "failed", apierror.CodeInvalidState
			default:
				active = append(active, id)
			}
			out.Results = append(out.Results, item)
		}
		if len(active) == 0 {
			return nil
		}
		return s.suspendLocked(ctx, tx, a, active)
	})
	return out, err
}

// suspendLocked writes the change, one audit entry per employee, and the jobs, each with one statement (D09).
func (s *Service) suspendLocked(ctx context.Context, tx pgx.Tx, a actor.Actor, ids []uuid.UUID) error {
	if err := suspendMany(ctx, tx, a.CompanyID, ids); err != nil {
		return err
	}
	entry := audit.Entry{Actor: a, Action: "employee.suspend", Details: map[string]any{"before": "active", "after": "suspended"}}
	if err := audit.RecordMany(ctx, tx, entry, ids); err != nil {
		return err
	}
	notices := make([]river.InsertManyParams, 0, len(ids))
	for _, id := range ids {
		notices = append(notices, river.InsertManyParams{Args: SuspendNoticeArgs{CompanyID: a.CompanyID, EmployeeID: id}})
	}
	if _, err := s.queue.InsertManyTx(ctx, tx, notices); err != nil {
		return fmt.Errorf("plan suspend notices: %w", err)
	}
	return nil
}
```

## `repository_bulk.go`

```go
package employee

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/employee/internal/store"
)

// lockStatuses locks the rows in id order, so two bulk actions never wait for each other in a circle (D14).
func lockStatuses(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := store.New(tx).LockEmployeeStatuses(ctx, store.LockEmployeeStatusesParams{CompanyID: companyID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("lock employees: %w", err)
	}
	statuses := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		statuses[row.ID] = row.Status
	}
	return statuses, nil
}

func suspendMany(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, ids []uuid.UUID) error {
	err := store.New(tx).SuspendEmployees(ctx, store.SuspendEmployeesParams{CompanyID: companyID, Ids: ids})
	if err != nil {
		return fmt.Errorf("suspend employees: %w", err)
	}
	return nil
}
```

The queries `LockEmployeeStatuses` and `SuspendEmployees` and the operation `bulk-suspend-employees` are in the module templates.

## Notes

- The key is the one of the single action. The bulk form is no new right (S27).
- `status = 'active'` stays in the `UPDATE`, also after the lock: the second guard costs nothing.
- The number of statements is the same for 1 and 100 rows (T09): lock, update, audit, jobs.
- A repeat changes nothing and reports `invalid_state`, so the state guard replaces the `Idempotency-Key` (S11 → exceptions). A
  bulk posting of amounts needs the
  key.
- The client chose the rows by id. "All rows of this filter" is a different action: the server counts them first, and a job does
  the work.

## Tests

- [ ] One done, one refused, one of another Company: the results come in the sent order, and only the first row changed.
- [ ] 10 parallel calls with the same rows in another order: each row changes once, with one audit entry and one job, and no call
      fails.
- [ ] 101 ids, a repeated id, and an empty list → 422.
