// Package employee holds the record of an Employee of a Company: who the person is, and when the person works there.
// Owns: employees and employee_periods. Depends on: auth, which asks this module back only through the function that
// internal/app passes (ADR 0031).
package employee

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth"
)

// FactsOf is the auth.EmployeeFactsOf of the wiring. It is no method, because internal/app builds auth before this module.
// The transaction must be one of db.InCompany for the same Company, or the policy hides every row. Errors: ErrNotFound.
func FactsOf(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (auth.EmployeeFacts, error) {
	return findFacts(ctx, tx, companyID, id)
}
