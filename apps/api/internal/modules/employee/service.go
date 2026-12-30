package employee

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// Employee is what another module may know about one.
type Employee struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// Get reads an Employee of the Company. The transaction must be one of db.InCompany for the same Company, or the
// policy hides every row. Errors: ErrNotFound.
func (s *Service) Get(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Employee, error) {
	return find(ctx, tx, companyID, id)
}

// Phone returns the digits of the phone of the Employee for wa.me, or nil without a number. It is personal data:
// only a caller that checked the key for it asks (auth: account:access). The transaction is one of db.InCompany.
// Errors: ErrNotFound.
func (s *Service) Phone(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (*string, error) {
	return findPhone(ctx, tx, companyID, id)
}
