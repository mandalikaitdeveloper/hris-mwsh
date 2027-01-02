package organization

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/db"
)

func employeeRolesOf(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, employeeIDs []uuid.UUID,
) (map[uuid.UUID][]EmployeeRole, error) {
	rows, err := store.New(tx).ListEmployeeRoles(ctx, store.ListEmployeeRolesParams{CompanyID: companyID, EmployeeIds: notNil(employeeIDs)})
	if err != nil {
		return nil, fmt.Errorf("list employee roles: %w", err)
	}
	found := make(map[uuid.UUID][]EmployeeRole, len(employeeIDs))
	for _, row := range rows {
		found[row.EmployeeID] = append(found[row.EmployeeID], EmployeeRole{
			ID: row.ID, RoleID: row.RoleID, DivisionID: row.DivisionID, Name: row.Name, From: row.ValidFrom, To: row.ValidTo,
			StartsAt: row.StartsAt, EndsAt: row.EndsAt, Started: row.Started, Ended: row.Ended,
		})
	}
	return found, nil
}

func isEmployeeOfAccount(ctx context.Context, tx pgx.Tx, who employeeOf, accountID uuid.UUID) (bool, error) {
	own, err := store.New(tx).IsEmployeeOfAccount(ctx, store.IsEmployeeOfAccountParams{
		CompanyID: who.companyID, EmployeeID: who.employeeID, AccountID: accountID,
	})
	if err != nil {
		return false, fmt.Errorf("compare employee with account: %w", err)
	}
	return own, nil
}

// accessRoleOfEmployee returns the Jabatan for access of the Employee in the same Company. The second result is false
// without one.
func accessRoleOfEmployee(ctx context.Context, tx pgx.Tx, who employeeOf) (store.GetAccessRoleOfEmployeeRow, bool, error) {
	row, err := store.New(tx).GetAccessRoleOfEmployee(ctx, store.GetAccessRoleOfEmployeeParams{
		CompanyID: who.companyID, EmployeeID: who.employeeID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetAccessRoleOfEmployeeRow{}, false, nil
	}
	if err != nil {
		return store.GetAccessRoleOfEmployeeRow{}, false, fmt.Errorf("get access role of employee: %w", err)
	}
	return row, true, nil
}

// hasDatedCompanyRole reports whether the Employee of the Account holds a Jabatan in the Company, now or later.
func hasDatedCompanyRole(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) (bool, error) {
	has, err := store.New(tx).HasDatedCompanyRole(ctx, store.HasDatedCompanyRoleParams{CompanyID: companyID, AccountID: accountID})
	if err != nil {
		return false, fmt.Errorf("look for a dated company role: %w", err)
	}
	return has, nil
}

func insertEmployeeRole(ctx context.Context, tx pgx.Tx, params store.InsertEmployeeRoleParams) error {
	if err := store.New(tx).InsertEmployeeRole(ctx, params); err != nil {
		return fmt.Errorf("insert employee role: %w", mapEmployeeRoleWrite(err))
	}
	return nil
}

func setEmployeeRoleStart(ctx context.Context, tx pgx.Tx, params store.SetEmployeeRoleStartParams) error {
	if err := store.New(tx).SetEmployeeRoleStart(ctx, params); err != nil {
		return fmt.Errorf("set start of employee role: %w", mapEmployeeRoleWrite(err))
	}
	return nil
}

func setEmployeeRoleEnd(ctx context.Context, tx pgx.Tx, params store.SetEmployeeRoleEndParams) error {
	if err := store.New(tx).SetEmployeeRoleEnd(ctx, params); err != nil {
		return fmt.Errorf("set end of employee role: %w", mapEmployeeRoleWrite(err))
	}
	return nil
}

func deleteEmployeeRoles(ctx context.Context, tx pgx.Tx, who employeeOf, ids []uuid.UUID) error {
	err := store.New(tx).DeleteEmployeeRoles(ctx, store.DeleteEmployeeRolesParams{
		CompanyID: who.companyID, EmployeeID: who.employeeID, Ids: ids,
	})
	if err != nil {
		return fmt.Errorf("delete employee roles: %w", err)
	}
	return nil
}

func moveEmployeeRoleInstants(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, starts, ends movedInstants) error {
	q := store.New(tx)
	if len(starts.ids) > 0 {
		err := q.MoveEmployeeRoleStarts(ctx, store.MoveEmployeeRoleStartsParams{CompanyID: companyID, Ids: starts.ids, Instants: starts.instants})
		if err != nil {
			return fmt.Errorf("move starts of employee roles: %w", err)
		}
	}
	if len(ends.ids) > 0 {
		err := q.MoveEmployeeRoleEnds(ctx, store.MoveEmployeeRoleEndsParams{CompanyID: companyID, Ids: ends.ids, Instants: ends.instants})
		if err != nil {
			return fmt.Errorf("move ends of employee roles: %w", err)
		}
	}
	return nil
}

// placeOf returns the Division and the rank of the Jabatan of today. The second result is false without one.
func placeOf(ctx context.Context, tx pgx.Tx, companyID, employeeID uuid.UUID) (store.GetPlaceOfEmployeeRow, bool, error) {
	row, err := store.New(tx).GetPlaceOfEmployee(ctx, store.GetPlaceOfEmployeeParams{CompanyID: companyID, EmployeeID: employeeID})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetPlaceOfEmployeeRow{}, false, nil
	}
	if err != nil {
		return store.GetPlaceOfEmployeeRow{}, false, fmt.Errorf("get place of employee: %w", err)
	}
	return row, true, nil
}

func holdersAbove(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, divisionIDs []uuid.UUID, rank int32,
) ([]store.ListHoldersAboveRow, error) {
	rows, err := store.New(tx).ListHoldersAbove(ctx, store.ListHoldersAboveParams{
		CompanyID: companyID, DivisionIds: divisionIDs, BelowRank: rank,
	})
	if err != nil {
		return nil, fmt.Errorf("list holders above: %w", err)
	}
	return rows, nil
}

// mapEmployeeRoleWrite turns a violated constraint into a business error (E03).
func mapEmployeeRoleWrite(err error) error {
	switch {
	case db.IsConstraint(err, "employee_roles_span_uq"):
		return ErrRoleDayTaken
	case db.IsConstraint(err, "employee_roles_company_id_role_id_fk"):
		return ErrRoleNotFound
	}
	return err
}
