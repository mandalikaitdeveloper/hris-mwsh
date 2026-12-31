package organization

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/permission"
)

const (
	shownHolders = 20
	shownOptions = 20
)

func getCompanyRole(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.GetCompanyRoleRow, error) {
	row, err := store.New(tx).GetCompanyRole(ctx, store.GetCompanyRoleParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetCompanyRoleRow{}, ErrRoleNotFound
	}
	if err != nil {
		return store.GetCompanyRoleRow{}, fmt.Errorf("get company role: %w", err)
	}
	return row, nil
}

func companyRoleHolders(ctx context.Context, tx pgx.Tx, companyID, roleID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListCompanyRoleHolders(ctx, store.ListCompanyRoleHoldersParams{
		CompanyID: companyID, RoleID: roleID, MaxRows: shownHolders,
	})
	if err != nil {
		return nil, fmt.Errorf("list holders of company role: %w", err)
	}
	return ids, nil
}

func addCompanyKeys(ctx context.Context, tx pgx.Tx, companyID, roleID uuid.UUID, keys []permission.Key) error {
	err := store.New(tx).InsertKeysOfCompanyRole(ctx, store.InsertKeysOfCompanyRoleParams{
		CompanyID: companyID, RoleID: roleID, Keys: keyNames(keys),
	})
	if err != nil {
		return fmt.Errorf("add keys of company role: %w", err)
	}
	return nil
}

func raiseCompanyRoleVersion(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	err := store.New(tx).RaiseCompanyRoleVersion(ctx, store.RaiseCompanyRoleVersionParams{CompanyID: companyID, ID: id})
	if err != nil {
		return fmt.Errorf("raise version of company role: %w", err)
	}
	return nil
}

// heldCompanyRole returns the nil UUID for an Account without a Jabatan in the Company.
func heldCompanyRole(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) (uuid.UUID, error) {
	id, err := store.New(tx).GetHeldCompanyRole(ctx, store.GetHeldCompanyRoleParams{CompanyID: companyID, AccountID: accountID})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), nil
	}
	if err != nil {
		return uuid.Nil(), fmt.Errorf("get held company role: %w", err)
	}
	return id, nil
}

// shareCompanyRoles locks the Jabatan that somebody receives or loses, and then reads all their keys. The locks come
// first, so the keys stay true until the commit. Errors: ErrRoleNotFound.
func shareCompanyRoles(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, ids []uuid.UUID) ([]permission.Key, error) {
	q := store.New(tx)
	locked, err := q.ShareCompanyRoles(ctx, store.ShareCompanyRolesParams{CompanyID: companyID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("lock company roles: %w", err)
	}
	if len(locked) != len(ids) {
		return nil, ErrRoleNotFound
	}
	keys, err := q.ListKeysOfCompanyRoles(ctx, store.ListKeysOfCompanyRolesParams{CompanyID: companyID, RoleIds: ids})
	if err != nil {
		return nil, fmt.Errorf("list keys of company roles: %w", err)
	}
	return each(keys, func(name string) permission.Key { return permission.Key(name) }), nil
}

func setCompanyRoleHolder(ctx context.Context, tx pgx.Tx, params store.SetCompanyRoleHolderParams) error {
	if err := store.New(tx).SetCompanyRoleHolder(ctx, params); err != nil {
		return fmt.Errorf("give company role: %w", err)
	}
	return nil
}

func deleteCompanyRoleHolder(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) error {
	err := store.New(tx).DeleteCompanyRoleHolder(ctx, store.DeleteCompanyRoleHolderParams{CompanyID: companyID, AccountID: accountID})
	if err != nil {
		return fmt.Errorf("take company role: %w", err)
	}
	return nil
}

func companyRoleOptions(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, query OptionQuery, beyond []permission.Key,
) ([]RoleOption, error) {
	rows, err := store.New(tx).ListCompanyRoleOptions(ctx, store.ListCompanyRoleOptionsParams{
		CompanyID: companyID, Ids: notNil(query.IDs), Search: query.Q, Beyond: keyNames(beyond), MaxRows: shownOptions,
	})
	if err != nil {
		return nil, fmt.Errorf("list company role options: %w", err)
	}
	return each(rows, func(row store.ListCompanyRoleOptionsRow) RoleOption { return RoleOption{ID: row.ID, Label: row.Label} }), nil
}

func groupRoleOptions(ctx context.Context, tx pgx.Tx, query OptionQuery, beyond []permission.Key) ([]RoleOption, error) {
	rows, err := store.New(tx).ListGroupRoleOptions(ctx, store.ListGroupRoleOptionsParams{
		Ids: notNil(query.IDs), Search: query.Q, Beyond: keyNames(beyond), MaxRows: shownOptions,
	})
	if err != nil {
		return nil, fmt.Errorf("list group role options: %w", err)
	}
	return each(rows, func(row store.ListGroupRoleOptionsRow) RoleOption { return RoleOption{ID: row.ID, Label: row.Label} }), nil
}

// notNil sends an empty array: a nil slice is NULL, and a comparison with NULL finds no row.
func notNil(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}
