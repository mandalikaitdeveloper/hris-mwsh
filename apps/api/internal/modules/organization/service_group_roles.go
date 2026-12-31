package organization

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// GroupRoles returns every Group role, the system role first.
func (s *Service) GroupRoles(ctx context.Context) (GroupRoleList, error) {
	var out GroupRoleList
	err := db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
		out.Items, err = allGroupRoles(ctx, tx)
		return err
	})
	return out, err
}

// GroupRole returns the rights page of a Group role. Errors: ErrGroupRoleNotFound.
func (s *Service) GroupRole(ctx context.Context, caller actor.Actor, id uuid.UUID) (GroupRoleRightsDTO, error) {
	var out GroupRoleRightsDTO
	err := db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) error {
		by, err := s.currentGiver(ctx, tx, caller, uuid.Nil())
		if err != nil {
			return err
		}
		out, err = s.groupRolePage(ctx, tx, by, id)
		return err
	})
	return out, err
}

func (s *Service) groupRolePage(ctx context.Context, tx pgx.Tx, by giver, id uuid.UUID) (GroupRoleRightsDTO, error) {
	role, err := readGroupRole(ctx, tx, id)
	if err != nil {
		return GroupRoleRightsDTO{}, err
	}
	holderIDs, err := groupRoleHolders(ctx, tx, id)
	if err != nil {
		return GroupRoleRightsDTO{}, err
	}
	holders, err := s.namesOf(ctx, tx, holderIDs)
	if err != nil {
		return GroupRoleRightsDTO{}, err
	}
	keys := ofScope(each(role.Keys, func(name string) permission.Key { return permission.Key(name) }), permission.Group)
	if role.IsSystem {
		keys = permission.All(permission.Group)
	}
	own := id == by.groupRoleID
	return GroupRoleRightsDTO{
		ID: id, Name: role.Name, IsSystem: role.IsSystem,
		RoleRights: RoleRights{
			Modules: catalog(permission.Group, func(key permission.Key) bool {
				return !own && !role.IsSystem && by.mayMoveGroupKeys([]permission.Key{key})
			}),
			Keys: keyNames(keys), IsOwn: own, PeopleCount: int(role.PeopleCount), Holders: holders, Version: role.Version,
		},
	}, nil
}

// AddGroupRole adds a Group role without rights. Errors: ErrNameTaken, ErrTooManyGroupRoles.
func (s *Service) AddGroupRole(ctx context.Context, caller actor.Actor, in NewGroupRole) (GroupRoleDTO, error) {
	id := uuid.NewV7()
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockGroupRoleList(ctx, tx); err != nil {
			return err
		}
		count, err := countGroupRoles(ctx, tx)
		if err != nil {
			return err
		}
		if count >= maxGroupRoles {
			return ErrTooManyGroupRoles
		}
		if err := insertGroupRole(ctx, tx, id, in.Name); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: "organization.group_role_added", EntityID: id})
	})
	return GroupRoleDTO{ID: id, Name: in.Name, Version: 1}, err
}

// RenameGroupRole changes the name. Without a difference it writes nothing. Errors: ErrGroupRoleNotFound, ErrSystemRole,
// ErrStaleVersion, ErrNameTaken.
func (s *Service) RenameGroupRole(ctx context.Context, caller actor.Actor, id uuid.UUID, in GroupRoleChange) (GroupRoleDTO, error) {
	var out GroupRoleDTO
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		role, err := lockGroupRole(ctx, tx, id)
		if err != nil {
			return err
		}
		if role.Version != in.Version {
			return ErrStaleVersion
		}
		if in.Name != nil && *in.Name != role.Name {
			if err := setGroupRoleName(ctx, tx, id, *in.Name); err != nil {
				return err
			}
			err := audit.Record(ctx, tx, audit.Entry{
				Actor: caller, Action: "organization.group_role_changed", EntityID: id, Changed: []string{"name"},
			})
			if err != nil {
				return err
			}
		}
		row, err := readGroupRole(ctx, tx, id)
		out = toGroupRole(store.ListGroupRolesRow(row))
		return err
	})
	return out, err
}

// SetGroupRoleKeys replaces the rights of a Group role. Errors: ErrGroupRoleNotFound, ErrSystemRole, ErrStaleVersion,
// validation_failed at "keys", and permission_denied for the own role and for a right that the caller does not hold (BR19).
func (s *Service) SetGroupRoleKeys(ctx context.Context, caller actor.Actor, id uuid.UUID, in RoleKeysInput) (GroupRoleRightsDTO, error) {
	wanted, err := in.wanted(permission.Group)
	if err != nil {
		return GroupRoleRightsDTO{}, err
	}
	if !in.Reason.Known() {
		return GroupRoleRightsDTO{}, ErrReasonRequired
	}
	var out GroupRoleRightsDTO
	err = db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		held, err := s.lockGroupRoleRights(ctx, tx, caller, id)
		if err != nil {
			return err
		}
		change := differenceOf(held.stored, wanted)
		if err := held.by.mayChangeGroupRole(id, change.moved()); err != nil {
			return err
		}
		if held.version != in.Version {
			return ErrStaleVersion
		}
		if err := saveGroupKeys(ctx, tx, caller, id, change, in.Reason); err != nil {
			return err
		}
		out, err = s.groupRolePage(ctx, tx, held.by, id)
		return err
	})
	return out, err
}

// lockedGroupRole is a Group role under its lock, with the caller as of now.
type lockedGroupRole struct {
	by      giver
	stored  []permission.Key
	version int32
}

// lockGroupRoleRights locks the role first and then reads its keys and the rights of the caller (L001).
func (s *Service) lockGroupRoleRights(ctx context.Context, tx pgx.Tx, caller actor.Actor, id uuid.UUID) (lockedGroupRole, error) {
	role, err := lockGroupRole(ctx, tx, id)
	if err != nil {
		return lockedGroupRole{}, err
	}
	by, err := s.currentGiver(ctx, tx, caller, uuid.Nil())
	if err != nil {
		return lockedGroupRole{}, err
	}
	stored, err := keysOfGroupRoles(ctx, tx, []uuid.UUID{id})
	return lockedGroupRole{by: by, stored: stored, version: role.Version}, err
}

func saveGroupKeys(ctx context.Context, tx pgx.Tx, caller actor.Actor, id uuid.UUID, change keyChange, reason Reason) error {
	if len(change.moved()) == 0 {
		return nil
	}
	if err := removeGroupKeys(ctx, tx, id, change.removed); err != nil {
		return err
	}
	if err := addGroupKeys(ctx, tx, id, change.added); err != nil {
		return err
	}
	if err := raiseGroupRoleVersion(ctx, tx, id); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: "organization.group_role_keys_changed", EntityID: id, Changed: []string{"keys"},
		Details: change.details(reason),
	})
}

// DeleteGroupRole deletes a Group role that nobody holds. Its rights go with it, so the caller must hold them (AB4).
// Errors: ErrGroupRoleNotFound, ErrSystemRole, ErrGroupRoleInUse, and permission_denied.
func (s *Service) DeleteGroupRole(ctx context.Context, caller actor.Actor, id uuid.UUID) error {
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		held, err := s.lockGroupRoleRights(ctx, tx, caller, id)
		if err != nil {
			return err
		}
		if err := held.by.mayChangeGroupRole(id, held.stored); err != nil {
			return err
		}
		if err := removeGroupKeys(ctx, tx, id, held.stored); err != nil {
			return err
		}
		if err := deleteGroupRole(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: "organization.group_role_deleted", EntityID: id,
			Details: map[string]any{"removed_keys": keyNames(held.stored)},
		})
	})
}
