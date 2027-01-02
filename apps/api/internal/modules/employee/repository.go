package employee

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/employee/internal/store"
)

func findFacts(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (auth.EmployeeFacts, error) {
	row, err := store.New(tx).GetEmployeeFacts(ctx, store.GetEmployeeFactsParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.EmployeeFacts{}, ErrNotFound
	}
	if err != nil {
		return auth.EmployeeFacts{}, fmt.Errorf("get employee facts: %w", err)
	}
	return auth.EmployeeFacts{Name: row.Name, Phone: row.Phone, WorksNow: row.WorksNow}, nil
}
