package auth

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

const actionPasswordChanged = "auth.password_changed"

// provenPassword is what the check of the current password found.
type provenPassword struct {
	hash    string
	factors factors
}

// ChangePassword replaces the own password (BR20). The session in use stays; every other session, each trusted
// device, each started sign-in, and the open link end. Errors: errWrongPassword, a passwordError, errSamePassword,
// unauthenticated for a session that ended in the meantime, and rate_limited or unavailable of the limit (BR18).
func (s *Service) ChangePassword(ctx context.Context, caller actor.Actor, current, next string) error {
	caller = ofTheAccount(caller)
	proven, err := s.proveCurrentPassword(ctx, caller, current)
	if err != nil {
		return err
	}
	names, err := s.passwordNames(ctx, caller.AccountID)
	if err != nil {
		return err
	}
	if err := newPasswordError(next, proven.factors, names); err != nil {
		return err
	}
	if normalize(next) == normalize(current) {
		return errSamePassword
	}
	// Before the transaction: a hash takes long, and the lock of the Account row would wait for it.
	hash, err := s.passwords.hash(ctx, next)
	if err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		account, err := lockOwnAccount(ctx, tx, caller)
		if err != nil {
			return err
		}
		// Another change or a redeem that ran first is seen here (D14).
		if account.Hash != proven.hash {
			return errWrongPassword
		}
		has, err := factorsOfAccount(ctx, tx, caller.AccountID)
		if err != nil {
			return err
		}
		if err := newPasswordError(next, has, names); err != nil {
			return err
		}
		return replacePassword(ctx, tx, caller, hash)
	})
}

// proveCurrentPassword takes a place in the limit of the Account before the check, so parallel guesses cannot
// pass it. Only a wrong password keeps its place.
func (s *Service) proveCurrentPassword(ctx context.Context, caller actor.Actor, current string) (provenPassword, error) {
	key := s.limiter.NewKey("password-change", caller.AccountID.String())
	if err := s.limiter.Reserve(ctx, key, signInAttempts, signInWindow); err != nil {
		return provenPassword{}, err
	}
	proven, err := s.checkCurrentPassword(ctx, caller, current)
	if errors.Is(err, errWrongPassword) {
		slog.WarnContext(ctx, "password change refused",
			"request_id", apierror.RequestID(ctx), "account_id", caller.AccountID.String())
		return provenPassword{}, err
	}
	s.limiter.Refund(ctx, key)
	return proven, err
}

func (s *Service) checkCurrentPassword(ctx context.Context, caller actor.Actor, current string) (provenPassword, error) {
	var proven provenPassword
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		if proven.hash, err = passwordHashOf(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		proven.factors, err = factorsOfAccount(ctx, tx, caller.AccountID)
		return err
	})
	if err != nil {
		return provenPassword{}, err
	}
	ok, _, err := s.passwords.verify(ctx, current, proven.hash)
	if err == nil && !ok {
		err = errWrongPassword
	}
	return proven, err
}

// passwordNames returns the names that a new password of the Account must not hold (BR16): its username, its
// display name, and the name of its Employee. It runs outside the lock of the Account: a lock protects none of them,
// so the check under the lock takes the same names. The Account proved itself by its session or by its link.
func (s *Service) passwordNames(ctx context.Context, accountID uuid.UUID) ([]string, error) {
	var username, displayName string
	var bound store.GetBoundEmployeeRow
	err := db.InAccount(ctx, s.pool, accountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		if username, displayName, err = accountProfile(ctx, tx, accountID); err != nil {
			return err
		}
		bound, err = findBoundEmployee(ctx, tx, accountID)
		return err
	})
	if errors.Is(err, errNotBound) {
		return []string{username, displayName}, nil
	}
	if err != nil {
		return nil, err
	}
	var name string
	err = db.InCompany(ctx, s.pool, bound.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		person, err := s.employeeFacts(ctx, tx, bound.CompanyID, bound.EmployeeID)
		name = person.Name
		return err
	})
	if err != nil {
		return nil, err
	}
	return []string{username, displayName, name}, nil
}

// factorsOfAccount says whether the Account has a confirmed second factor, which decides the shortest password.
func factorsOfAccount(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (factors, error) {
	factor, err := findSecondFactor(ctx, tx, accountID)
	if err != nil || !factor.Confirmed {
		return passwordOnly, err
	}
	return withSecondFactor, nil
}

// replacePassword writes the new hash and ends everything that the old password opened.
func replacePassword(ctx context.Context, tx pgx.Tx, caller actor.Actor, hash string) error {
	if err := setPasswordHash(ctx, tx, caller.AccountID, hash); err != nil {
		return err
	}
	sessions, err := revokeOtherSessions(ctx, tx, caller.AccountID, caller.SessionID)
	if err != nil {
		return err
	}
	devices, err := dropTrust(ctx, tx, caller, caller.AccountID)
	if err != nil {
		return err
	}
	links, err := voidOpenLinks(ctx, tx, caller.AccountID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: actionPasswordChanged, EntityID: caller.AccountID,
		Details: map[string]any{"sessions": sessions, "devices": devices, "links": links},
	})
}

// EndOtherSessions ends every other session of the own Account, in both apps. Errors: unauthenticated for a
// session that ended in the meantime.
func (s *Service) EndOtherSessions(ctx context.Context, caller actor.Actor) error {
	caller = ofTheAccount(caller)
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := lockOwnAccount(ctx, tx, caller); err != nil {
			return err
		}
		sessions, err := revokeOtherSessions(ctx, tx, caller.AccountID, caller.SessionID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: actionSessionsEnded, EntityID: caller.AccountID,
			Details: map[string]any{"sessions": sessions},
		})
	})
}
