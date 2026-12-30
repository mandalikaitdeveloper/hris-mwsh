# Template 03: `repository.go`

Unexported functions, one SQL operation each, always with `tx` (A05). They turn "no row" and a violated constraint into a business
error (E03) and wrap everything else with context (G06).

## `division`

```go
package division

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/division/internal/store"
	"hris/api/internal/platform/pagination"
)

var (
	sortName    = pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}
	sortCreated = pagination.Column{Key: "created_at", SQL: "created_at", Kind: pagination.Time}
	// sortColumns is the whitelist (D05). Each column is NOT NULL and has a (company_id, column, id) index.
	sortColumns = []pagination.Column{sortName, sortCreated}
	defaultSort = pagination.Sort{Column: sortName}
)

// position returns the sort value of a row for the next cursor.
func position(sort pagination.Sort) func(store.Division) (any, uuid.UUID) {
	return func(row store.Division) (any, uuid.UUID) {
		if sort.Column == sortCreated {
			return row.CreatedAt, row.ID
		}
		return row.Name, row.ID
	}
}

func find(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.Division, error) {
	row, err := store.New(tx).GetDivision(ctx, store.GetDivisionParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Division{}, ErrNotFound
	}
	if err != nil {
		return store.Division{}, fmt.Errorf("get division: %w", err)
	}
	return row, nil
}

// list uses pgx directly: sqlc cannot check a query whose order changes. A test reads every sort key.
func list(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, sort pagination.Sort, seek pagination.Seek, limit int) ([]store.Division, error) {
	args := pgx.NamedArgs{"company_id": companyID}
	sql := pagination.Finish(`
		SELECT id, company_id, code, name, version, created_at, updated_at, deleted_at
		FROM divisions
		WHERE company_id = @company_id AND deleted_at IS NULL`, args, sort, seek, limit)
	rows, err := tx.Query(ctx, sql, args)
	if err != nil {
		return nil, fmt.Errorf("list divisions: %w", err)
	}
	divisions, err := pgx.CollectRows(rows, pgx.RowToStructByName[store.Division])
	if err != nil {
		return nil, fmt.Errorf("list divisions: %w", err)
	}
	return divisions, nil
}

func insert(ctx context.Context, tx pgx.Tx, params store.InsertDivisionParams) (store.Division, error) {
	row, err := store.New(tx).InsertDivision(ctx, params)
	if err != nil {
		return store.Division{}, fmt.Errorf("insert division: %w", mapWriteError(err))
	}
	return row, nil
}

// update changes the row only when it still has the version that the caller read.
func update(ctx context.Context, tx pgx.Tx, params store.UpdateDivisionParams) (store.Division, error) {
	row, err := store.New(tx).UpdateDivision(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		// No row matched: tell a missing division from a stale version in the same transaction.
		if _, err := find(ctx, tx, params.CompanyID, params.ID); err != nil {
			return store.Division{}, err
		}
		return store.Division{}, ErrStaleVersion
	}
	if err != nil {
		return store.Division{}, fmt.Errorf("update division: %w", mapWriteError(err))
	}
	return row, nil
}

func softDelete(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	count, err := store.New(tx).SoftDeleteDivision(ctx, store.SoftDeleteDivisionParams{CompanyID: companyID, ID: id})
	if err != nil {
		return fmt.Errorf("delete division: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func lock(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	_, err := store.New(tx).LockDivision(ctx, store.LockDivisionParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock division: %w", err)
	}
	return nil
}

func archive(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	count, err := store.New(tx).ArchiveDivisions(ctx, store.ArchiveDivisionsParams{
		CompanyID: companyID, Days: archiveAfterDays, Batch: retentionBatch,
	})
	if err != nil {
		return 0, fmt.Errorf("archive divisions: %w", err)
	}
	return count, nil
}

func purge(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	count, err := store.New(tx).PurgeDivisions(ctx, store.PurgeDivisionsParams{
		CompanyID: companyID, Days: purgeAfterDays, Batch: retentionBatch,
	})
	if err != nil {
		return 0, fmt.Errorf("purge divisions: %w", err)
	}
	return count, nil
}
```

- `pgx.RowToStructByName` compares the names without `_` and without case. It fails when a column is missing, so the list names every
  column of the row type.
- `position` must return the same column that `Sort` uses. The paging test finds a mistake.

## `employee`: filters, search, status change

```go
package employee

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/employee/internal/store"
	"hris/api/internal/platform/pagination"
)

var (
	sortName    = pagination.Column{Key: "full_name", SQL: "full_name", Kind: pagination.Text}
	sortCreated = pagination.Column{Key: "created_at", SQL: "created_at", Kind: pagination.Time}
	sortColumns = []pagination.Column{sortName, sortCreated}
	defaultSort = pagination.Sort{Column: sortName}
)

func position(sort pagination.Sort) func(store.Employee) (any, uuid.UUID) {
	return func(row store.Employee) (any, uuid.UUID) {
		if sort.Column == sortCreated {
			return row.CreatedAt, row.ID
		}
		return row.FullName, row.ID
	}
}

func find(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.Employee, error) {
	row, err := store.New(tx).GetEmployee(ctx, store.GetEmployeeParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Employee{}, ErrNotFound
	}
	if err != nil {
		return store.Employee{}, fmt.Errorf("get employee: %w", err)
	}
	return row, nil
}

func list(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, in ListInput, sort pagination.Sort, seek pagination.Seek) ([]store.Employee, error) {
	sql := `
		SELECT id, company_id, division_id, number, full_name, status, suspend_notice_at, version, created_at, updated_at
		FROM employees
		WHERE company_id = @company_id`
	args := pgx.NamedArgs{"company_id": companyID}
	// Each filter adds constant text; the value is always an argument (D04).
	if in.Status != "" {
		sql += ` AND status = @status`
		args["status"] = in.Status
	}
	if in.DivisionID != uuid.Nil() {
		sql += ` AND division_id = @division_id`
		args["division_id"] = in.DivisionID
	}
	if in.Q != "" {
		sql += ` AND full_name ILIKE @q`
		args["q"] = "%" + pagination.EscapeLike(in.Q) + "%"
	}
	rows, err := tx.Query(ctx, pagination.Finish(sql, args, sort, seek, in.Limit), args)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	employees, err := pgx.CollectRows(rows, pgx.RowToStructByName[store.Employee])
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	return employees, nil
}

func insert(ctx context.Context, tx pgx.Tx, params store.InsertEmployeeParams) (store.Employee, error) {
	row, err := store.New(tx).InsertEmployee(ctx, params)
	if err != nil {
		return store.Employee{}, fmt.Errorf("insert employee: %w", mapWriteError(err))
	}
	return row, nil
}

func update(ctx context.Context, tx pgx.Tx, params store.UpdateEmployeeParams) (store.Employee, error) {
	row, err := store.New(tx).UpdateEmployee(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := find(ctx, tx, params.CompanyID, params.ID); err != nil {
			return store.Employee{}, err
		}
		return store.Employee{}, ErrStaleVersion
	}
	if err != nil {
		return store.Employee{}, fmt.Errorf("update employee: %w", mapWriteError(err))
	}
	return row, nil
}

// suspend changes the status in one statement, so of two parallel calls one finds no active row (D12).
func suspend(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.Employee, error) {
	row, err := store.New(tx).SuspendEmployee(ctx, store.SuspendEmployeeParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := find(ctx, tx, companyID, id); err != nil {
			return store.Employee{}, err
		}
		return store.Employee{}, ErrNotActive
	}
	if err != nil {
		return store.Employee{}, fmt.Errorf("suspend employee: %w", err)
	}
	return row, nil
}

func markSuspendNotice(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	_, err := store.New(tx).MarkSuspendNotice(ctx, store.MarkSuspendNoticeParams{CompanyID: companyID, ID: id})
	if err != nil {
		return fmt.Errorf("mark suspend notice: %w", err)
	}
	return nil
}
```

- Each optional filter adds constant text and one named argument (D04).
- `update` and `suspend` read the row again only when nothing matched. So the normal path is one statement.
