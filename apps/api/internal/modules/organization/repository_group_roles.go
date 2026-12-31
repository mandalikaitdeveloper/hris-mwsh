package organization

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

const groupRoleNameTaken = "group_roles_name_uq"

// lockGroupRoleList puts the adds in a line, so the limit holds (D14).
func lockGroupRoleList(ctx context.Context, tx pgx.Tx) error {
	if err := store.New(tx).LockGroupRoleList(ctx); err != nil {
		return fmt.Errorf("lock group role list: %w", err)
	}
	return nil
}

func countGroupRoles(ctx context.Context, tx pgx.Tx) (int64, error) {
	count, err := store.New(tx).CountGroupRoles(ctx)
	if err != nil {
		return 0, fmt.Errorf("count group roles: %w", err)
	}
	return count, nil
}

func allGroupRoles(ctx context.Context, tx pgx.Tx) ([]GroupRoleDTO, error) {
	rows, err := store.New(tx).ListGroupRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list group roles: %w", err)
	}
	return each(rows, toGroupRole), nil
}

func readGroupRole(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.GetGroupRoleRow, error) {
	row, err := store.New(tx).GetGroupRole(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetGroupRoleRow{}, ErrGroupRoleNotFound
	}
	if err != nil {
		return store.GetGroupRoleRow{}, fmt.Errorf("get group role: %w", err)
	}
	return row, nil
}

func insertGroupRole(ctx context.Context, tx pgx.Tx, id uuid.UUID, name string) error {
	err := store.New(tx).InsertGroupRole(ctx, store.InsertGroupRoleParams{ID: id, Name: name})
	if db.IsConstraint(err, groupRoleNameTaken) {
		return ErrNameTaken
	}
	if err != nil {
		return fmt.Errorf("insert group role: %w", err)
	}
	return nil
}

// lockGroupRole keeps the role until the end of the transaction. Errors: ErrGroupRoleNotFound, and ErrSystemRole,
// because nobody changes that one.
func lockGroupRole(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.LockGroupRoleRow, error) {
	row, err := store.New(tx).LockGroupRole(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.LockGroupRoleRow{}, ErrGroupRoleNotFound
	}
	if err != nil {
		return store.LockGroupRoleRow{}, fmt.Errorf("lock group role: %w", err)
	}
	if row.IsSystem {
		return store.LockGroupRoleRow{}, ErrSystemRole
	}
	return row, nil
}

func setGroupRoleName(ctx context.Context, tx pgx.Tx, id uuid.UUID, name string) error {
	err := store.New(tx).RenameGroupRole(ctx, store.RenameGroupRoleParams{ID: id, Name: name})
	if db.IsConstraint(err, groupRoleNameTaken) {
		return ErrNameTaken
	}
	if err != nil {
		return fmt.Errorf("rename group role: %w", err)
	}
	return nil
}

func raiseGroupRoleVersion(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	if err := store.New(tx).RaiseGroupRoleVersion(ctx, id); err != nil {
		return fmt.Errorf("raise version of group role: %w", err)
	}
	return nil
}

func addGroupKeys(ctx context.Context, tx pgx.Tx, roleID uuid.UUID, keys []permission.Key) error {
	err := store.New(tx).InsertKeysOfGroupRole(ctx, store.InsertKeysOfGroupRoleParams{RoleID: roleID, Keys: keyNames(keys)})
	if err != nil {
		return fmt.Errorf("add keys of group role: %w", err)
	}
	return nil
}

func removeGroupKeys(ctx context.Context, tx pgx.Tx, roleID uuid.UUID, keys []permission.Key) error {
	err := store.New(tx).DeleteKeysOfGroupRole(ctx, store.DeleteKeysOfGroupRoleParams{RoleID: roleID, Keys: keyNames(keys)})
	if err != nil {
		return fmt.Errorf("remove keys of group role: %w", err)
	}
	return nil
}

func deleteGroupRole(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	err := store.New(tx).DeleteGroupRole(ctx, id)
	if db.IsConstraint(err, "account_group_roles_role_id_fk") {
		return ErrGroupRoleInUse
	}
	if err != nil {
		return fmt.Errorf("delete group role: %w", err)
	}
	return nil
}

func groupRoleHolders(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListGroupRoleHolders(ctx, store.ListGroupRoleHoldersParams{RoleID: roleID, MaxRows: shownHolders})
	if err != nil {
		return nil, fmt.Errorf("list holders of group role: %w", err)
	}
	return ids, nil
}

// keysOfGroupRoles returns every stored key of the roles, sorted. The caller holds their locks.
func keysOfGroupRoles(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]permission.Key, error) {
	rows, err := store.New(tx).ListKeysOfGroupRoles(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list keys of group roles: %w", err)
	}
	return each(rows, func(name string) permission.Key { return permission.Key(name) }), nil
}

// shareGroupRoles locks the roles that somebody receives or loses, and then reads all their keys. Errors:
// ErrGroupRoleNotFound, ErrSystemRole.
func shareGroupRoles(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]permission.Key, error) {
	locked, err := store.New(tx).ShareGroupRoles(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("lock group roles: %w", err)
	}
	if len(locked) != len(ids) {
		return nil, ErrGroupRoleNotFound
	}
	if slices.ContainsFunc(locked, func(row store.ShareGroupRolesRow) bool { return row.IsSystem }) {
		return nil, ErrSystemRole
	}
	return keysOfGroupRoles(ctx, tx, ids)
}

func setGroupRoleHolder(ctx context.Context, tx pgx.Tx, params store.SetGroupRoleHolderParams) error {
	if err := store.New(tx).SetGroupRoleHolder(ctx, params); err != nil {
		return fmt.Errorf("give group role: %w", err)
	}
	return nil
}

func deleteGroupRoleHolder(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	if err := store.New(tx).DeleteGroupRoleHolder(ctx, accountID); err != nil {
		return fmt.Errorf("take group role: %w", err)
	}
	return nil
}
