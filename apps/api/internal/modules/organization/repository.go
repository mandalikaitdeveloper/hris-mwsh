package organization

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/permission"
)

// storedCompanyRole is the Jabatan of an Account in one Company as the tables hold it.
type storedCompanyRole struct {
	Held bool // false without a Jabatan there today
	Keys []permission.Key
	// IDs are the Jabatan of today and each later one (ADR 0031).
	IDs []uuid.UUID
}

func findCompanyRole(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) (storedCompanyRole, error) {
	rows, err := store.New(tx).ListCompanyRoleKeys(ctx, store.ListCompanyRoleKeysParams{
		CompanyID: companyID, AccountID: accountID,
	})
	if err != nil {
		return storedCompanyRole{}, fmt.Errorf("list company role keys: %w", err)
	}
	var found storedCompanyRole
	var keys []*string
	for _, row := range rows {
		if !slices.Contains(found.IDs, row.RoleID) {
			found.IDs = append(found.IDs, row.RoleID)
		}
		if row.HoldsNow {
			found.Held = true
			keys = append(keys, row.Key)
		}
	}
	found.Keys = toKeys(keys)
	return found, nil
}

// storedGroupRole is the Group role of an Account as the tables hold it.
type storedGroupRole struct {
	ID           uuid.UUID
	Held, System bool
	Keys         []permission.Key
}

func findGroupRole(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (storedGroupRole, error) {
	rows, err := store.New(tx).ListGroupRoleKeys(ctx, accountID)
	if err != nil {
		return storedGroupRole{}, fmt.Errorf("list group role keys: %w", err)
	}
	found := storedGroupRole{Held: len(rows) > 0}
	keys := make([]*string, len(rows))
	for i, row := range rows {
		found.ID, found.System = row.RoleID, row.IsSystem
		keys[i] = row.Key
	}
	found.Keys = toKeys(keys)
	return found, nil
}

// toKeys skips the NULL key that stands for a role without keys.
func toKeys(rows []*string) []permission.Key {
	var keys []permission.Key
	for _, key := range rows {
		if key != nil {
			keys = append(keys, permission.Key(*key))
		}
	}
	return keys
}

// keyNames never returns nil: the audit log and the answers hold a list.
func keyNames(keys []permission.Key) []string {
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = string(key)
	}
	return names
}

func accountCompanyIDs(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListAccountCompanyIDs(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list companies of the account: %w", err)
	}
	return ids, nil
}

func accountCompanyIDsWithKey(
	ctx context.Context, tx pgx.Tx, accountID uuid.UUID, known []permission.Key,
) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListAccountCompanyIDsWithKey(ctx, store.ListAccountCompanyIDsWithKeyParams{
		AccountID: accountID, KnownKeys: keyNames(known),
	})
	if err != nil {
		return nil, fmt.Errorf("list companies with a right of the account: %w", err)
	}
	return ids, nil
}

func accountCompanyKeys(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (map[uuid.UUID][]permission.Key, error) {
	rows, err := store.New(tx).ListAccountCompanyKeys(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list company keys of the account: %w", err)
	}
	keys := map[uuid.UUID][]permission.Key{}
	for _, row := range rows {
		keys[row.CompanyID] = append(keys[row.CompanyID], permission.Key(row.Key))
	}
	return keys, nil
}

func lockSystemRole(ctx context.Context, tx pgx.Tx) (SystemRole, error) {
	row, err := store.New(tx).LockSystemRole(ctx)
	if err != nil {
		return SystemRole{}, fmt.Errorf("lock the system role: %w", err)
	}
	return SystemRole{ID: row.ID, FirstHeldAt: row.FirstHeldAt}, nil
}

func systemRoleHolders(ctx context.Context, tx pgx.Tx) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListSystemRoleHolders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the holders of the system role: %w", err)
	}
	return ids, nil
}

// setSystemRoleFirstHeld returns ErrSystemRoleTaken when somebody held the role before.
func setSystemRoleFirstHeld(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) error {
	changed, err := store.New(tx).SetSystemRoleFirstHeld(ctx, roleID)
	if err != nil {
		return fmt.Errorf("mark the system role as held: %w", err)
	}
	if changed != 1 {
		return ErrSystemRoleTaken
	}
	return nil
}

func insertGroupRoleHolder(ctx context.Context, tx pgx.Tx, accountID, roleID uuid.UUID) error {
	err := store.New(tx).InsertGroupRoleHolder(ctx, store.InsertGroupRoleHolderParams{AccountID: accountID, RoleID: roleID})
	if err != nil {
		return fmt.Errorf("give group role: %w", err)
	}
	return nil
}
