package organization

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/permission"
)

// The methods of this file serve the lists of people of auth, which may not read these tables (A02). Each one reads in
// the transaction of the caller with one statement (D09). They check no right: the operation of the caller does.

// HeldRole is the Jabatan of an Account in one Company.
type HeldRole struct {
	ID   uuid.UUID
	Name string // "Division · Position"
}

// HeldGroupRole is the Group role of an Account.
type HeldGroupRole struct {
	ID     uuid.UUID
	Name   string
	System bool // the system role, which nobody gives or takes here (AB5)
}

// CompanyRolesOf returns the Jabatan of each Account of a page, by Account id. The transaction shows that Company. An
// Account without a Jabatan there is missing in the answer.
func (s *Service) CompanyRolesOf(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, accountIDs []uuid.UUID,
) (map[uuid.UUID]HeldRole, error) {
	return companyRolesOfAccounts(ctx, tx, companyID, accountIDs)
}

// GroupRolesOf returns the Group role of each Account of a page, by Account id. It needs no Company in the transaction.
// An Account without a Group role is missing in the answer.
func (s *Service) GroupRolesOf(ctx context.Context, tx pgx.Tx, accountIDs []uuid.UUID) (map[uuid.UUID]HeldGroupRole, error) {
	return groupRolesOfAccounts(ctx, tx, accountIDs)
}

// AccountsWithRole returns the ids of all Accounts with a Jabatan in the Company, in no order. The transaction shows
// that Company. The caller filters its own table with id = ANY(ids) and pages there with its keyset.
//
// The list is bounded without a limit here: a username has three letters and is unique (BR21 of auth), so the Group has
// at most 26³ = 17 576 Accounts, and the ids take at most 280 KB. When the username gets longer, page here by account_id.
func (s *Service) AccountsWithRole(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) ([]uuid.UUID, error) {
	return accountsWithCompanyRole(ctx, tx, companyID)
}

// SetupState is what the setup summary of auth asks about one Company.
type SetupState struct {
	HasRole bool // at least one Jabatan exists
	// AccountsWithRight hold a Jabatan with at least one right that the registry knows. auth knows which are active.
	AccountsWithRight []uuid.UUID
}

// SetupState returns the facts of one Company with two statements. The transaction shows that Company. The list has the
// bound of AccountsWithRole.
func (s *Service) SetupState(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (SetupState, error) {
	return setupStateOf(ctx, tx, companyID, permission.All(permission.Company))
}
