package auth

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/modules/company"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// ownAccount is what the HR session reads as the Account.
type ownAccount struct {
	username, displayName string
	bound                 *store.GetBoundEmployeeRow
	groupKeys             []permission.Key
	companies             []company.Company
	ends                  SessionEnds
}

// HRSession describes the own session in the HR app. The keys of a Company are those that the Authenticator loaded
// for the claimed Company; without one there are none.
func (s *Service) HRSession(ctx context.Context, caller actor.Actor) (HRSessionDTO, error) {
	own, err := s.readOwnAccount(ctx, caller)
	if err != nil {
		return HRSessionDTO{}, err
	}
	name, err := s.nameToShow(ctx, own)
	if err != nil {
		return HRSessionDTO{}, err
	}
	employeeAppOpen, err := s.employeeAppOpen(ctx, caller.AccountID)
	if err != nil {
		return HRSessionDTO{}, err
	}
	var companyKeys []permission.Key
	if caller.CompanyID != uuid.Nil() {
		for _, key := range permission.All(permission.Company) {
			if caller.Require(key) == nil {
				companyKeys = append(companyKeys, key)
			}
		}
	}
	return HRSessionDTO{
		AccountID: caller.AccountID, Name: name, Username: own.username, SessionEnds: own.ends,
		Companies: toChoices(own.companies), GroupKeys: keyNames(own.groupKeys), CompanyKeys: keyNames(companyKeys),
		EmployeeAppOpen: employeeAppOpen,
	}, nil
}

func (s *Service) readOwnAccount(ctx context.Context, caller actor.Actor) (ownAccount, error) {
	var own ownAccount
	err := db.InAccount(ctx, s.pool, caller.AccountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		own = ownAccount{}
		if own.username, own.displayName, err = accountProfile(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		bound, err := findBoundEmployee(ctx, tx, caller.AccountID)
		if err == nil {
			own.bound = &bound
		} else if !errors.Is(err, errNotBound) {
			return err
		}
		if own.groupKeys, err = groupKeys(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		group, _, err := groupRole(ctx, tx, caller.AccountID)
		if err != nil {
			return err
		}
		if own.companies, err = s.companiesOf(ctx, tx, caller.AccountID, group); err != nil {
			return err
		}
		own.ends, err = sessionEnds(ctx, tx, caller.SessionID, idleMinutes(actor.AudienceHR))
		return err
	})
	return own, err
}

// employeeAppOpen asks the check of the handoff, so the button shows only when the handoff works (BR10, BR35).
func (s *Service) employeeAppOpen(ctx context.Context, accountID uuid.UUID) (bool, error) {
	err := s.requireApp(ctx, accountID, actor.AudienceEmployee)
	if errors.Is(err, errBadCredentials) {
		return false, nil
	}
	return err == nil, err
}

// companiesOf returns the active Companies that the Account may work in: all of them for the system role (BR26).
func (s *Service) companiesOf(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, group role) ([]company.Company, error) {
	if group.System {
		return s.companies.ListActive(ctx, tx)
	}
	ids, err := accountCompanyIDs(ctx, tx, accountID)
	if err != nil {
		return nil, err
	}
	return s.companies.ListActiveOf(ctx, tx, ids)
}

// nameToShow is the name of the Employee, else the display name of the Account, else the username.
func (s *Service) nameToShow(ctx context.Context, own ownAccount) (string, error) {
	if own.bound != nil {
		var name string
		err := db.InCompany(ctx, s.pool, own.bound.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
			person, err := s.employees.Get(ctx, tx, own.bound.CompanyID, own.bound.EmployeeID)
			name = person.Name
			return err
		})
		return name, err
	}
	if own.displayName != "" {
		return own.displayName, nil
	}
	return own.username, nil
}

// MySession describes the own session in the employee app. The Authenticator already checked that the Employee and
// its Company are active.
func (s *Service) MySession(ctx context.Context, caller actor.Actor) (MySessionDTO, error) {
	employeeID, err := caller.Self()
	if err != nil {
		return MySessionDTO{}, err
	}
	result := MySessionDTO{AccountID: caller.AccountID}
	err = db.InAccount(ctx, s.pool, caller.AccountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		if result.HRAppOpen, err = hasAnyRole(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		result.SessionEnds, err = sessionEnds(ctx, tx, caller.SessionID, idleMinutes(actor.AudienceEmployee))
		return err
	})
	if err != nil {
		return MySessionDTO{}, err
	}
	err = db.InCompany(ctx, s.pool, caller.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		names, err := s.activeNames(ctx, tx, store.GetBoundEmployeeRow{CompanyID: caller.CompanyID, EmployeeID: employeeID})
		result.Name, result.CompanyName = names.Person, names.Company
		return err
	})
	if err != nil {
		return MySessionDTO{}, err
	}
	return result, nil
}

// hasAnyRole says whether the Account has a role in a Company or in the Group, so the HR app opens to it (BR10).
func hasAnyRole(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (bool, error) {
	_, held, err := groupRole(ctx, tx, accountID)
	if err != nil || held {
		return held, err
	}
	companies, err := accountCompanyIDs(ctx, tx, accountID)
	return len(companies) > 0, err
}

// ofTheAccount drops the Company of the caller. A change of the own Account runs in a transaction without a
// Company, and the policy of the audit log refuses an entry that names one there. Each such change starts with it.
func ofTheAccount(caller actor.Actor) actor.Actor {
	caller.CompanyID = uuid.Nil()
	return caller
}

// lockOwnAccount locks the Account row and then the session in use (N2): a session that HR ended while this call
// waited changes nothing.
func lockOwnAccount(ctx context.Context, tx pgx.Tx, caller actor.Actor) (signInAccount, error) {
	account, err := lockAccount(ctx, tx, caller.AccountID)
	if err != nil {
		return signInAccount{}, err
	}
	_, err = lockLiveSession(ctx, tx, store.LockLiveSessionParams{
		ID: caller.SessionID, Audience: string(caller.Audience), IdleMinutes: idleMinutes(caller.Audience),
	})
	if errors.Is(err, errBadCredentials) {
		return signInAccount{}, apierror.Unauthenticated()
	}
	return account, err
}
