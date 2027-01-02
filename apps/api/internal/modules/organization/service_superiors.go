package organization

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// Superiors returns the Employees above the Employee today (BR21 of employee): every holder of the nearest higher Position
// in the same Division, else of the lowest higher Position in the nearest Division above that has one. It is empty at the
// top, and for an Employee without a Jabatan today. The transaction shows that Company. It checks no right.
func (s *Service) Superiors(ctx context.Context, tx pgx.Tx, companyID, employeeID uuid.UUID) ([]uuid.UUID, error) {
	place, held, err := placeOf(ctx, tx, companyID, employeeID)
	if err != nil || !held {
		return nil, err
	}
	divisions, err := listDivisions(ctx, tx, companyID)
	if err != nil {
		return nil, err
	}
	path := treeOf(divisions).path(place.DivisionID)
	// The lowest Position first. So the first holder of a Division has the nearest Position in both cases of the rule.
	holders, err := holdersAbove(ctx, tx, companyID, path, place.Rank)
	if err != nil {
		return nil, err
	}
	for _, division := range path {
		var superiors []uuid.UUID
		var nearest int32
		for _, one := range holders {
			if one.DivisionID != division || len(superiors) > 0 && one.Rank != nearest {
				continue
			}
			nearest = one.Rank
			superiors = append(superiors, one.EmployeeID)
		}
		if len(superiors) > 0 {
			return superiors, nil
		}
	}
	return nil, nil
}
