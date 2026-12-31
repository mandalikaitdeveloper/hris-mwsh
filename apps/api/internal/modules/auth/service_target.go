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
	system, groupRole bool
	// otherCompany is access beyond the Company of the caller: a Jabatan or an Employee there. A reset link for an
	// Employee of another Company would open the employee app of that Company.
	otherCompany           bool
	groupKeys, companyKeys []permission.Key
	// inSomeCompany is a right in any Company, also an inactive one: it works again after the activation.
	inSomeCompany bool
}

// accessTarget is the locked Account of a check, and its Employee when it has one.
type accessTarget struct {
	account   signInAccount
	held      linkRights // every right, for the snapshot of a link
	employee  *store.GetBoundEmployeeRow
	rights    targetRights
	companies []uuid.UUID // each Company with a Jabatan, also an inactive one
	here      bool        // a Jabatan or an Employee in the Company of the caller
}

type targetAction func(ctx context.Context, tx pgx.Tx, target accessTarget) error

// targetPlan says which Account an operation reads or changes, and how its transaction starts.
type targetPlan struct {
	caller    actor.Actor
	accountID uuid.UUID
	// shown is the Company whose rows the action sees. The nil UUID is none.
	shown uuid.UUID
	// first runs before the lock of the Account, for a lock that comes earlier in the order (N2). It can be nil.
	first func(ctx context.Context, tx pgx.Tx) error
	// opensAccount marks an access link. Its holder sets the password, so the link gives the rights of the target.
	opensAccount bool
}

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

// mayOpen is the second check of a link in the Group mode: a link for a person with a right in some Company gives that
// right (AB7 and BR18 of organization). callerGroup is read after the lock, so a right that was just taken counts (L001).
func mayOpen(caller actor.Actor, callerGroup organization.GroupRights, target targetRights) bool {
	return caller.CompanyID != uuid.Nil() || !target.inSomeCompany ||
		slices.Contains(callerGroup.Keys, permission.OrganizationSetupGrant)
}

func holdsAll(caller actor.Actor, keys []permission.Key) bool {
	return !slices.ContainsFunc(keys, func(key permission.Key) bool { return caller.Require(key) != nil })
}

// changeTarget runs a change of the access of another Account. Nobody changes the own one here (S14). fn runs
// only when the caller may touch the target. Errors: not_found, permission_denied, and the errors of fn.
func (s *Service) changeTarget(ctx context.Context, caller actor.Actor, targetID uuid.UUID, fn targetAction) error {
	return s.changePlanned(ctx, targetPlan{caller: caller, accountID: targetID, shown: caller.CompanyID}, fn)
}

func (s *Service) changePlanned(ctx context.Context, plan targetPlan, fn targetAction) error {
	if plan.accountID == plan.caller.AccountID {
		return apierror.PermissionDenied()
	}
	return s.onPlanned(ctx, plan, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		own, err := s.rights.GroupRights(ctx, tx, plan.caller.AccountID)
		if err != nil {
			return err
		}
		if !mayTouch(plan.caller, own, target.rights) || plan.opensAccount && !mayOpen(plan.caller, own, target.rights) {
			return apierror.PermissionDenied()
		}
		return fn(ctx, tx, target)
	})
}

// onTarget reads another Account without the check of its rights. Errors: errAccountNotFound.
func (s *Service) onTarget(ctx context.Context, caller actor.Actor, targetID uuid.UUID, fn targetAction) error {
	return s.onPlanned(ctx, targetPlan{caller: caller, accountID: targetID, shown: caller.CompanyID}, fn)
}

// onPlanned is the one transaction of the order in the flow: lock the Account row, read all roles of the target as
// that Account, check that the target belongs to the Company of the caller, and switch to the shown Company.
// Errors: errAccountNotFound.
func (s *Service) onPlanned(ctx context.Context, plan targetPlan, fn targetAction) error {
	var target accessTarget
	return db.InAccountThenCompany(ctx, s.pool, db.Target{AccountID: plan.accountID, CompanyID: plan.shown},
		func(ctx context.Context, tx pgx.Tx) (err error) {
			if plan.first != nil {
				if err := plan.first(ctx, tx); err != nil {
					return err
				}
			}
			target, err = s.readTarget(ctx, tx, plan.caller.CompanyID, plan.accountID)
			return err
		},
		func(ctx context.Context, tx pgx.Tx) error {
			if plan.caller.CompanyID != uuid.Nil() && !target.here {
				return errAccountNotFound // S09: the same answer as for an unknown one
			}
			return fn(ctx, tx, target)
		})
}

// readTarget locks the Account row first (N2), so no role appears while the rights are compared. Each change of a
// role takes this lock too. companyID is the Company of the caller, or the nil UUID.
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
	group, err := s.rights.GroupRights(ctx, tx, id)
	if err != nil {
		return accessTarget{}, err
	}
	target.rights = targetRights{system: group.System, groupRole: group.Held, groupKeys: group.Keys}
	if target.companies, err = s.rights.CompaniesWithRole(ctx, tx, id); err != nil {
		return accessTarget{}, err
	}
	keys, err := s.rights.KeysPerCompany(ctx, tx, id)
	if err != nil {
		return accessTarget{}, err
	}
	target.held = newLinkRights(group, keys)
	target.rights.inSomeCompany = len(keys) > 0
	if companyID == uuid.Nil() {
		return target, nil
	}
	target.rights.companyKeys = keys[companyID]
	for _, one := range target.reach() {
		if one == companyID {
			target.here = true
			continue
		}
		target.rights.otherCompany = true
	}
	return target, nil
}

// reach names each Company that the Account can work in, in one of the two apps.
func (t accessTarget) reach() []uuid.UUID {
	if t.employee == nil {
		return t.companies
	}
	return append(slices.Clone(t.companies), t.employee.CompanyID)
}
