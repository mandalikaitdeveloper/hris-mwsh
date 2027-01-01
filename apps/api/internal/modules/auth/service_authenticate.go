package auth

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
)

const companyNotFound = "Perusahaan tidak ditemukan."

// Authenticate is the actor.Authenticator of the route groups (docs/modules/auth/flow.md → Each request). It reads
// everything on each request, so a revoke or a changed right holds at once. Errors: unauthenticated for a session
// that is not live, and not_found for a Company that the Account may not work in.
func (s *Service) Authenticate(ctx context.Context, c actor.Credentials) (actor.Actor, error) {
	live, err := s.liveSession(ctx, c)
	if errors.Is(err, errNoSession) {
		return actor.Actor{}, apierror.Unauthenticated()
	}
	if err != nil {
		return actor.Actor{}, err
	}
	caller := actor.Actor{AccountID: live.AccountID, SessionID: live.ID, Audience: c.Audience}
	switch c.Audience {
	case actor.AudienceHR:
		return s.hrActor(ctx, caller, c.CompanyID)
	case actor.AudienceEmployee:
		return s.employeeActor(ctx, caller)
	default:
		return actor.Actor{}, apierror.Unauthenticated()
	}
}

// liveSession finds the session and moves its idle time, but not for a background read (S31).
func (s *Service) liveSession(ctx context.Context, c actor.Credentials) (store.GetLiveSessionRow, error) {
	var live store.GetLiveSessionRow
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		live, err = findSession(ctx, tx, store.GetLiveSessionParams{
			TokenHash: hashToken(c.Token), Audience: string(c.Audience), IdleMinutes: idleMinutes(c.Audience),
		})
		if err != nil || c.Background {
			return err
		}
		return touchSession(ctx, tx, live.ID)
	})
	return live, err
}

// hrActor reads the roles as the Account, which the policies show in every Company (ADR 0025). Without a Company
// the request is in the Group mode.
func (s *Service) hrActor(ctx context.Context, caller actor.Actor, claimed *uuid.UUID) (actor.Actor, error) {
	var result actor.Actor
	err := db.InAccount(ctx, s.pool, caller.AccountID, func(ctx context.Context, tx pgx.Tx) error {
		if claimed == nil {
			group, err := s.rights.GroupRights(ctx, tx, caller.AccountID)
			result = caller.WithKeys(group.Keys...)
			return err
		}
		// An inactive Company is closed to everybody, the system role included.
		found, err := s.companies.Get(ctx, tx, *claimed)
		if errors.Is(err, company.ErrNotFound) || (err == nil && !found.Active) {
			return apierror.NotFound(companyNotFound)
		}
		if err != nil {
			return err
		}
		keys, allowed, err := s.rights.KeysInCompany(ctx, tx, found.ID, caller.AccountID)
		if err != nil {
			return err
		}
		if !allowed {
			return apierror.NotFound(companyNotFound)
		}
		result = caller.WithKeys(keys...)
		result.CompanyID = found.ID
		return nil
	})
	if err != nil {
		return actor.Actor{}, err
	}
	return result, nil
}

// employeeActor binds the session to the Employee of the Account. The Employee and its Company must be active.
func (s *Service) employeeActor(ctx context.Context, caller actor.Actor) (actor.Actor, error) {
	var bound store.GetBoundEmployeeRow
	err := db.InAccount(ctx, s.pool, caller.AccountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		bound, err = findBoundEmployee(ctx, tx, caller.AccountID)
		return err
	})
	if errors.Is(err, errNotBound) {
		return actor.Actor{}, apierror.Unauthenticated()
	}
	if err != nil {
		return actor.Actor{}, err
	}
	// ADR 0015: the Company is set only now, so this read sees the rows of that Company and nothing else.
	err = db.InCompany(ctx, s.pool, bound.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := s.activeNames(ctx, tx, bound)
		return err
	})
	if errors.Is(err, errNotActive) {
		return actor.Actor{}, apierror.Unauthenticated()
	}
	if err != nil {
		return actor.Actor{}, err
	}
	caller.CompanyID = bound.CompanyID
	caller.EmployeeID = &bound.EmployeeID
	return caller, nil
}

// employeeNames is what a session answer shows about a bound Employee.
type employeeNames struct {
	Company, Person string
}

// activeNames reads the Employee and its Company in a transaction of that Company. Errors: errNotActive.
func (s *Service) activeNames(ctx context.Context, tx pgx.Tx, bound store.GetBoundEmployeeRow) (employeeNames, error) {
	owner, err := s.companies.Get(ctx, tx, bound.CompanyID)
	if errors.Is(err, company.ErrNotFound) || (err == nil && !owner.Active) {
		return employeeNames{}, errNotActive
	}
	if err != nil {
		return employeeNames{}, err
	}
	person, err := s.employees.Get(ctx, tx, bound.CompanyID, bound.EmployeeID)
	if errors.Is(err, employee.ErrNotFound) || (err == nil && !person.Active) {
		return employeeNames{}, errNotActive
	}
	if err != nil {
		return employeeNames{}, err
	}
	return employeeNames{Company: owner.Name, Person: person.Name}, nil
}
