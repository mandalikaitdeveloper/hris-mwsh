package employee

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/employee/internal/store"
)

const statusActive = "active"

func find(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Employee, error) {
	row, err := store.New(tx).GetEmployee(ctx, store.GetEmployeeParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Employee{}, ErrNotFound
	}
	if err != nil {
		return Employee{}, fmt.Errorf("get employee: %w", err)
	}
	return Employee{ID: row.ID, Name: row.Name, Active: row.Status == statusActive}, nil
}

func findPhone(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (*string, error) {
	phone, err := store.New(tx).GetEmployeePhone(ctx, store.GetEmployeePhoneParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get employee phone: %w", err)
	}
	return phone, nil
}
