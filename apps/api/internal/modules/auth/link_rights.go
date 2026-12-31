package auth

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/permission"
)

// linkRights is every right of one Account at one moment. An access link stores the rights of its issue, and it ends
// when the person gains one more (flow.md → Access link, AB8 of organization). It holds ids and keys only (S28).
type linkRights struct {
	// System marks the system role, which holds every key. Then Group is empty.
	System bool             `json:"system,omitempty"`
	Group  []permission.Key `json:"group,omitempty"`
	// Companies has an entry for each Company with a right, also for an inactive one: it works again after the activation.
	Companies map[uuid.UUID][]permission.Key `json:"companies,omitempty"`
}

func newLinkRights(group organization.GroupRights, companies map[uuid.UUID][]permission.Key) linkRights {
	if group.System {
		return linkRights{System: true, Companies: companies}
	}
	return linkRights{Group: group.Keys, Companies: companies}
}

// linkRightsOf reads the rights of the Account with two statements. The transaction shows the rows of that Account.
func (s *Service) linkRightsOf(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (linkRights, error) {
	group, err := s.rights.GroupRights(ctx, tx, accountID)
	if err != nil {
		return linkRights{}, err
	}
	companies, err := s.rights.KeysPerCompany(ctx, tx, accountID)
	return newLinkRights(group, companies), err
}

// exceeds reports whether r holds a right that issued does not hold. A lost right does not count.
func (r linkRights) exceeds(issued linkRights) bool {
	if issued.System {
		return false
	}
	if r.System || addsTo(issued.Group, r.Group) {
		return true
	}
	for companyID, keys := range r.Companies {
		if addsTo(issued.Companies[companyID], keys) {
			return true
		}
	}
	return false
}

func addsTo(issued, held []permission.Key) bool {
	return slices.ContainsFunc(held, func(key permission.Key) bool { return !slices.Contains(issued, key) })
}
