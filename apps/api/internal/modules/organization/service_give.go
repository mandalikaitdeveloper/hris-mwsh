package organization

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/permission"
)

// The methods of this file give and take a role in the transaction of the module auth (A02). Before the call, auth
// holds these locks in this order: LockSystemRole, then the row of the Account (flow.md → Locks). auth also decides
// whether the caller may touch the Account at all: the "Rights of a target" of docs/modules/auth/flow.md stay there.
// Each method checks the rights of the caller itself and writes its audit entries.

// CompanyRoleGrant names a Jabatan for an Account.
type CompanyRoleGrant struct {
	CompanyID, AccountID, RoleID uuid.UUID
	// Reason is required in the Group mode when rights move (BR18). It is optional otherwise.
	Reason Reason
}

// CompanyRoleRemoval names the Company in which an Account loses its Jabatan.
type CompanyRoleRemoval struct {
	CompanyID, AccountID uuid.UUID
	Reason               Reason
}

// GroupRoleGrant names a Group role for an Account.
type GroupRoleGrant struct {
	AccountID, RoleID uuid.UUID
	Reason            Reason
}

// GroupRoleRemoval names the Account that loses its Group role.
type GroupRoleRemoval struct {
	AccountID uuid.UUID
	Reason    Reason
}

// GiveCompanyRole gives a Jabatan. It replaces another one of the same Company (BR10), and the same one changes nothing.
// The transaction shows the rows of in.CompanyID. Errors: ErrCompanyNotFound, ErrRoleNotFound, ErrRoleOfEmployee,
// ErrReasonRequired, and permission_denied for the own Account and for rights that the caller may not give or take.
func (s *Service) GiveCompanyRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in CompanyRoleGrant) error {
	return s.moveCompanyRole(ctx, tx, caller, in)
}

// TakeCompanyRole takes the Jabatan away. The preconditions are those of GiveCompanyRole. Errors: ErrCompanyNotFound,
// ErrNoRole, ErrReasonRequired, and permission_denied.
func (s *Service) TakeCompanyRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in CompanyRoleRemoval) error {
	return s.moveCompanyRole(ctx, tx, caller, CompanyRoleGrant{CompanyID: in.CompanyID, AccountID: in.AccountID, Reason: in.Reason})
}

// moveCompanyRole gives in.RoleID, or takes the held Jabatan when it is the nil UUID.
func (s *Service) moveCompanyRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in CompanyRoleGrant) error {
	return s.inPlace(caller, in.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if in.AccountID == caller.AccountID {
			return apierror.PermissionDenied()
		}
		held, err := heldCompanyRole(ctx, tx, in.CompanyID, in.AccountID)
		if err != nil {
			return err
		}
		move, err := roleMoveOf(held, in.RoleID)
		if err != nil || move.nothing() {
			return err
		}
		if err := refuseSecondKind(ctx, tx, in); err != nil {
			return err
		}
		keys, err := shareCompanyRoles(ctx, tx, in.CompanyID, move.roles())
		if err != nil {
			return err
		}
		by, err := s.currentGiver(ctx, tx, caller, in.CompanyID)
		if err != nil {
			return err
		}
		if !by.mayMoveCompanyKeys(keys) {
			return apierror.PermissionDenied()
		}
		if by.forGroup && len(ofScope(keys, permission.Company)) > 0 && !in.Reason.Known() {
			return ErrReasonRequired
		}
		if move.given == uuid.Nil() {
			err = deleteCompanyRoleHolder(ctx, tx, in.CompanyID, in.AccountID)
		} else {
			err = setCompanyRoleHolder(ctx, tx, store.SetCompanyRoleHolderParams{
				CompanyID: in.CompanyID, AccountID: in.AccountID, RoleID: in.RoleID,
			})
		}
		if err != nil {
			return err
		}
		return move.record(ctx, tx, at(caller, in.CompanyID), "organization.role", in.AccountID, in.Reason)
	})(ctx, tx)
}

// refuseSecondKind keeps the Jabatan for access away from an Employee with a dated one in the same Company, so an Account
// holds at most one of both (ADR 0031). Errors: ErrRoleOfEmployee.
func refuseSecondKind(ctx context.Context, tx pgx.Tx, in CompanyRoleGrant) error {
	if in.RoleID == uuid.Nil() {
		return nil
	}
	dated, err := hasDatedCompanyRole(ctx, tx, in.CompanyID, in.AccountID)
	if err == nil && dated {
		return ErrRoleOfEmployee
	}
	return err
}

// GiveGroupRole gives a Group role. It replaces another one (BR10), and the same one changes nothing. The transaction
// has no Company. Errors: ErrGroupRoleNotFound, ErrSystemRole, ErrReasonRequired, and permission_denied for the own
// Account and for Group rights that the caller does not hold (BR19).
func (s *Service) GiveGroupRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in GroupRoleGrant) error {
	return s.moveGroupRole(ctx, tx, caller, in)
}

// TakeGroupRole takes the Group role away. The preconditions are those of GiveGroupRole. Errors: ErrNoRole,
// ErrSystemRole, ErrReasonRequired, and permission_denied.
func (s *Service) TakeGroupRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in GroupRoleRemoval) error {
	return s.moveGroupRole(ctx, tx, caller, GroupRoleGrant{AccountID: in.AccountID, Reason: in.Reason})
}

func (s *Service) moveGroupRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in GroupRoleGrant) error {
	if caller.CompanyID != uuid.Nil() || in.AccountID == caller.AccountID {
		return apierror.PermissionDenied()
	}
	held, err := findGroupRole(ctx, tx, in.AccountID)
	if err != nil {
		return err
	}
	move, err := roleMoveOf(held.ID, in.RoleID)
	if err != nil || move.nothing() {
		return err
	}
	keys, err := shareGroupRoles(ctx, tx, move.roles())
	if err != nil {
		return err
	}
	by, err := s.currentGiver(ctx, tx, caller, uuid.Nil())
	if err != nil {
		return err
	}
	if !by.mayMoveGroupKeys(keys) {
		return apierror.PermissionDenied()
	}
	if len(ofScope(keys, permission.Group)) > 0 && !in.Reason.Known() {
		return ErrReasonRequired
	}
	if move.given == uuid.Nil() {
		err = deleteGroupRoleHolder(ctx, tx, in.AccountID)
	} else {
		err = setGroupRoleHolder(ctx, tx, store.SetGroupRoleHolderParams{AccountID: in.AccountID, RoleID: in.RoleID})
	}
	if err != nil {
		return err
	}
	return move.record(ctx, tx, caller, "organization.group_role", in.AccountID, in.Reason)
}

// roleMove is what changes for one Account: the role that it loses and the one that it gets. The nil UUID is none.
type roleMove struct {
	taken, given uuid.UUID
}

func roleMoveOf(held, wanted uuid.UUID) (roleMove, error) {
	if held == uuid.Nil() && wanted == uuid.Nil() {
		return roleMove{}, ErrNoRole
	}
	if held == wanted {
		return roleMove{}, nil
	}
	return roleMove{taken: held, given: wanted}, nil
}

func (m roleMove) nothing() bool { return m == roleMove{} }

// roles returns the one or two roles whose rights move. To replace a role is to take one and to give one.
func (m roleMove) roles() []uuid.UUID {
	return slices.DeleteFunc([]uuid.UUID{m.taken, m.given}, func(id uuid.UUID) bool { return id == uuid.Nil() })
}

// record writes one entry per role, so the history of each role is complete. The kind is the start of the action.
func (m roleMove) record(ctx context.Context, tx pgx.Tx, caller actor.Actor, kind string, accountID uuid.UUID, reason Reason) error {
	details := map[string]any{"account_id": accountID}
	if reason.Known() {
		details["reason"] = reason
	}
	for _, one := range []struct {
		action string
		id     uuid.UUID
	}{{kind + "_taken", m.taken}, {kind + "_given", m.given}} {
		if one.id == uuid.Nil() {
			continue
		}
		if err := audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: one.action, EntityID: one.id, Details: details}); err != nil {
			return err
		}
	}
	return nil
}
