package auth

import (
	"context"
	"errors"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// targetRights is what the Account that somebody acts on may do, read in every Company.
type targetRights struct {
	system, groupRole, otherCompany bool
	groupKeys, companyKeys          []permission.Key
}

// accessTarget is the locked Account of a check, and its Employee when it has one.
type accessTarget struct {
	account  signInAccount
	employee *store.GetBoundEmployeeRow
	rights   targetRights
}

type targetAction func(ctx context.Context, tx pgx.Tx, target accessTarget) error

// mayTouch is the rule of "Rights of a target" (docs/modules/auth/flow.md, AB4, AB11). A caller without a Company
// works for the Group.
func mayTouch(caller actor.Actor, callerGroup organization.GroupRights, target targetRights) bool {
	if target.system && !callerGroup.System {
		return false
	}
	if caller.CompanyID == uuid.Nil() {
		return holdsAll(caller, target.groupKeys)
	}
	return !target.otherCompany && !target.groupRole && holdsAll(caller, target.companyKeys)
}

func holdsAll(caller actor.Actor, keys []permission.Key) bool {
	return !slices.ContainsFunc(keys, func(key permission.Key) bool { return caller.Require(key) != nil })
}

// changeTarget runs a change of the access of another Account. Nobody changes the own one here (S14). fn runs
// only when the caller may touch the target. Errors: not_found, permission_denied, and the errors of fn.
func (s *Service) changeTarget(ctx context.Context, caller actor.Actor, targetID uuid.UUID, fn targetAction) error {
	if targetID == caller.AccountID {
		return apierror.PermissionDenied()
	}
	return s.onTarget(ctx, caller, targetID, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		own, err := s.rights.GroupRights(ctx, tx, caller.AccountID)
		if err != nil {
			return err
		}
		if !mayTouch(caller, own, target.rights) {
			return apierror.PermissionDenied()
		}
		return fn(ctx, tx, target)
	})
}

// onTarget is the one transaction of the order in the flow: lock the Account row, read all roles of the target as
// that Account, switch to the Company, and check that the target belongs to it. Errors: errAccountNotFound.
func (s *Service) onTarget(ctx context.Context, caller actor.Actor, targetID uuid.UUID, fn targetAction) error {
	var target accessTarget
	return db.InAccountThenCompany(ctx, s.pool, db.Target{AccountID: targetID, CompanyID: caller.CompanyID},
		func(ctx context.Context, tx pgx.Tx) (err error) {
			target, err = s.readTarget(ctx, tx, caller.CompanyID, targetID)
			return err
		},
		func(ctx context.Context, tx pgx.Tx) error {
			if caller.CompanyID != uuid.Nil() {
				// Under the Company setting the policy shows a binding of this Company only (S09).
				if _, err := findBoundEmployee(ctx, tx, targetID); err != nil {
					if errors.Is(err, errNotBound) {
						return errAccountNotFound
					}
					return err
				}
			}
			return fn(ctx, tx, target)
		})
}

// readTarget locks the Account row first (N2), so no role appears while the rights are compared. Each change of a
// role takes this lock too.
func (s *Service) readTarget(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (accessTarget, error) {
	var target accessTarget
	var err error
	target.account, err = lockAccount(ctx, tx, id)
	if errors.Is(err, errNoAccount) {
		return accessTarget{}, errAccountNotFound
	}
	if err != nil {
		return accessTarget{}, err
	}
	bound, err := findBoundEmployee(ctx, tx, id)
	if err == nil {
		target.employee = &bound
	} else if !errors.Is(err, errNotBound) {
		return accessTarget{}, err
	}
	target.rights, err = s.readTargetRights(ctx, tx, companyID, id)
	return target, err
}

func (s *Service) readTargetRights(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (targetRights, error) {
	group, err := s.rights.GroupRights(ctx, tx, id)
	if err != nil {
		return targetRights{}, err
	}
	rights := targetRights{system: group.System, groupRole: group.Held, groupKeys: group.Keys}
	if companyID == uuid.Nil() {
		return rights, nil
	}
	companies, err := s.rights.CompaniesWithRole(ctx, tx, id)
	if err != nil {
		return targetRights{}, err
	}
	rights.otherCompany = slices.ContainsFunc(companies, func(one uuid.UUID) bool { return one != companyID })
	found, err := s.rights.CompanyRights(ctx, tx, companyID, id)
	rights.companyKeys = found.Keys
	return rights, err
}
