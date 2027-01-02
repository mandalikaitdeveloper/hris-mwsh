package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/db"
)

// insertBinding returns ErrAccountBound or ErrEmployeeBound when one of the two already has a partner (E03).
func insertBinding(ctx context.Context, tx pgx.Tx, in EmployeeBinding) error {
	err := store.New(tx).InsertAccountEmployee(ctx, store.InsertAccountEmployeeParams{
		AccountID: in.AccountID, CompanyID: in.CompanyID, EmployeeID: in.EmployeeID,
	})
	switch {
	case db.IsConstraint(err, "account_employees_pk"):
		return ErrAccountBound
	case db.IsConstraint(err, "account_employees_company_id_employee_id_uq"):
		return ErrEmployeeBound
	case err != nil:
		return fmt.Errorf("bind employee: %w", err)
	}
	return nil
}

func findAccountOfEmployee(ctx context.Context, tx pgx.Tx, companyID, employeeID uuid.UUID) (uuid.UUID, bool, error) {
	id, err := store.New(tx).GetAccountOfEmployee(ctx, store.GetAccountOfEmployeeParams{CompanyID: companyID, EmployeeID: employeeID})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), false, nil
	}
	if err != nil {
		return uuid.Nil(), false, fmt.Errorf("get account of employee: %w", err)
	}
	return id, true, nil
}

func accountsOfEmployees(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, employeeIDs []uuid.UUID,
) (map[uuid.UUID]EmployeeAccount, error) {
	rows, err := store.New(tx).ListAccountsOfEmployees(ctx, store.ListAccountsOfEmployeesParams{CompanyID: companyID, EmployeeIds: employeeIDs})
	if err != nil {
		return nil, fmt.Errorf("list accounts of employees: %w", err)
	}
	accounts := make(map[uuid.UUID]EmployeeAccount, len(rows))
	for _, row := range rows {
		accounts[row.EmployeeID] = EmployeeAccount{ID: row.ID, Username: row.Username, AccessState: stateOf(row.Active, row.HasPassword)}
	}
	return accounts, nil
}

// renameAccount returns false when the Account already has the name.
func renameAccount(ctx context.Context, tx pgx.Tx, id uuid.UUID, name string) (bool, error) {
	changed, err := store.New(tx).RenameAccount(ctx, store.RenameAccountParams{ID: id, DisplayName: name})
	if err != nil {
		return false, fmt.Errorf("rename account: %w", err)
	}
	return changed == 1, nil
}

// setAccountClosesAt stores the instant of a planned close, or takes it away with nil.
func setAccountClosesAt(ctx context.Context, tx pgx.Tx, id uuid.UUID, at *time.Time) error {
	if err := store.New(tx).SetAccountClosesAt(ctx, store.SetAccountClosesAtParams{ID: id, ClosesAt: at}); err != nil {
		return fmt.Errorf("plan close of account: %w", err)
	}
	return nil
}

func setAccountReopened(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	if err := store.New(tx).SetAccountReopened(ctx, id); err != nil {
		return fmt.Errorf("reopen account: %w", err)
	}
	return nil
}
