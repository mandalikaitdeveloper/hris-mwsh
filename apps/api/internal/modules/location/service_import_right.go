package location

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/permission"
)

// mayStillImport reads at this moment whether the person who started the run may still write: an open Account, an
// active Company, and the key of the mode of the run (N5, S01). The transaction is db.InCompany with companyID.
func (s *Service) mayStillImport(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, run imports.Run) (bool, error) {
	starter, err := imports.Starter(ctx, tx, companyID, run.Module, run.ID)
	if err != nil {
		return false, fmt.Errorf("read the starter of an import: %w", err)
	}
	active, err := s.accountActive(ctx, tx, starter)
	if err != nil || !active {
		return false, err
	}
	found, err := s.companies.Get(ctx, tx, companyID)
	if errors.Is(err, company.ErrNotFound) || err == nil && !found.Active {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if run.BatchID != nil {
		rights, err := s.organizations.GroupRights(ctx, tx, starter)
		return slices.Contains(rights.Keys, permission.LocationSetupImport), err
	}
	keys, held, err := s.organizations.KeysInCompany(ctx, tx, companyID, starter)
	return held && slices.Contains(keys, permission.LocationImport), err
}
