package organization

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/permission"
)

// The methods of this file read in the transaction of the caller, which shows the rows of the Account: db.InAccount,
// or the account part of db.InAccountThenCompany. In a transaction of a Company they see that Company only.

// CompanyRights is what the Jabatan of an Account gives in one Company.
type CompanyRights struct {
	Held bool // false without a Jabatan there
	Keys []permission.Key
}

// GroupRights is what the Group role of an Account gives.
type GroupRights struct {
	Held   bool // false without a Group role
	System bool // the system role, which holds every key (BR26 of auth)
	Keys   []permission.Key
}

// CompanyRights returns the rights of the Jabatan in the Company. It does not look at the system role: KeysInCompany
// does.
func (s *Service) CompanyRights(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) (CompanyRights, error) {
	role, err := findCompanyRole(ctx, tx, companyID, accountID)
	if err != nil {
		return CompanyRights{}, err
	}
	return CompanyRights{Held: role.Held, Keys: ofScope(role.Keys, permission.Company)}, nil
}

// GroupRights returns the rights of the Group role. The system role gives every Group key of the registry.
func (s *Service) GroupRights(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (GroupRights, error) {
	found, err := findGroupRole(ctx, tx, accountID)
	if err != nil {
		return GroupRights{}, err
	}
	rights := GroupRights{Held: found.Held, System: found.System, Keys: ofScope(found.Keys, permission.Group)}
	if found.System {
		rights.Keys = permission.All(permission.Group)
	}
	return rights, nil
}

// KeysInCompany returns the keys that the Account holds in the Company. The second result is false when the Account
// may not work there. The system role holds every key without a Jabatan (BR26 of auth); another Group role opens no
// Company (BR11).
func (s *Service) KeysInCompany(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) ([]permission.Key, bool, error) {
	group, err := findGroupRole(ctx, tx, accountID)
	if err != nil {
		return nil, false, err
	}
	if group.System {
		return permission.All(permission.Company), true, nil
	}
	rights, err := s.CompanyRights(ctx, tx, companyID, accountID)
	return rights.Keys, rights.Held, err
}

// HasAnyRight reports whether the Account holds at least one right, in a Company or in the Group, so the HR app opens
// to it (BR12). A stored key that the registry does not know is no right.
func (s *Service) HasAnyRight(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (bool, error) {
	group, err := s.GroupRights(ctx, tx, accountID)
	if err != nil || len(group.Keys) > 0 {
		return err == nil, err
	}
	companies, err := s.CompaniesWithRight(ctx, tx, accountID)
	return len(companies) > 0, err
}

// CompaniesWithRight returns the Companies in which the Jabatan of the Account holds at least one right. It does not
// look at the system role and not at the status of a Company.
func (s *Service) CompaniesWithRight(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]uuid.UUID, error) {
	return accountCompanyIDsWithKey(ctx, tx, accountID, permission.All(permission.Company))
}

// KeysPerCompany returns the rights of the Jabatan of the Account in every Company, with one statement. It serves the
// check of a target and the snapshot of an access link, so a later Jabatan counts: who opens the Account today still has it
// on the day on which the rights start. A Company without a right is missing in the answer. Like CompaniesWithRight, it does not look at the system role and not at the
// status of a Company.
func (s *Service) KeysPerCompany(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (map[uuid.UUID][]permission.Key, error) {
	stored, err := accountCompanyKeys(ctx, tx, accountID)
	if err != nil {
		return nil, err
	}
	rights := make(map[uuid.UUID][]permission.Key, len(stored))
	for companyID, keys := range stored {
		if known := ofScope(keys, permission.Company); len(known) > 0 {
			rights[companyID] = known
		}
	}
	return rights, nil
}

// CompaniesWithRole returns the Companies in which the Account has a Jabatan, also one without rights, and a later
// one.
func (s *Service) CompaniesWithRole(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]uuid.UUID, error) {
	return accountCompanyIDs(ctx, tx, accountID)
}

// ofScope drops a key that the registry does not know, and a key of the other scope: a Jabatan never opens a Group
// operation (ADR 0008).
func ofScope(keys []permission.Key, scope permission.Scope) []permission.Key {
	return slices.DeleteFunc(slices.Clone(keys), func(key permission.Key) bool {
		def, known := permission.Lookup(key)
		return !known || def.Scope != scope
	})
}
