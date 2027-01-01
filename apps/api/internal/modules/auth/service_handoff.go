package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/ratelimit"
)

const wayHandoff = "handoff"

// MakeHandoffKey gives the one-time key that opens the other app from the own live session (BR8, BR9).
// Errors: errNoAccess when the other app is closed to the Account.
func (s *Service) MakeHandoffKey(ctx context.Context, caller actor.Actor) (HandoffKeyDTO, error) {
	target := otherApp(caller.Audience)
	if err := s.requireApp(ctx, caller.AccountID, target); err != nil {
		if errors.Is(err, errBadCredentials) {
			return HandoffKeyDTO{}, errNoAccess
		}
		return HandoffKeyDTO{}, err
	}
	key, hash := newToken()
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		return insertHandoffKey(ctx, tx, store.InsertHandoffKeyParams{
			ID: uuid.NewV7(), SessionID: caller.SessionID, TokenHash: hash, Audience: string(target),
			LifetimeMinutes: int32(handoffKeyLife / time.Minute),
		})
	})
	if err != nil {
		return HandoffKeyDTO{}, err
	}
	// A key is no change of business data, so it goes to the log and not to the audit (S30).
	slog.InfoContext(ctx, "handoff key issued", "request_id", apierror.RequestID(ctx),
		"account_id", caller.AccountID.String(), "target", string(target))
	return HandoffKeyDTO{Key: key}, nil
}

func otherApp(audience actor.Audience) actor.Audience {
	if audience == actor.AudienceHR {
		return actor.AudienceEmployee
	}
	return actor.AudienceHR
}

// requireApp refuses an Account that may not open the app (BR10). Errors: errBadCredentials.
func (s *Service) requireApp(ctx context.Context, accountID uuid.UUID, app actor.Audience) error {
	if app == actor.AudienceHR {
		return s.requireRight(ctx, accountID)
	}
	return s.requireActiveEmployee(ctx, accountID)
}

type handoffWork func(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, passwordAt time.Time) error

// EnterEmployeeApp opens a session of the employee app with a key of the HR app. It copies the time of the password
// (BR9). Errors: errBadCredentials, rate_limited, unavailable.
func (s *Service) EnterEmployeeApp(ctx context.Context, key string, client netip.Addr) (SessionToken, error) {
	var result SessionToken
	err := s.spendHandoffKey(ctx, key, client, actor.AudienceEmployee,
		func(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, passwordAt time.Time) error {
			id, token, err := newSession(ctx, tx, accountID, actor.AudienceEmployee, passwordAt)
			if err != nil {
				return err
			}
			caller := actor.Actor{AccountID: accountID, SessionID: id, Audience: actor.AudienceEmployee}
			if err := recordSession(ctx, tx, caller, actionSignIn, map[string]any{"way": wayHandoff}); err != nil {
				return err
			}
			ends, err := sessionEnds(ctx, tx, id, idleMinutes(actor.AudienceEmployee))
			result = SessionToken{Token: string(token), SessionEnds: ends}
			return err
		})
	if err != nil {
		return SessionToken{}, err
	}
	return result, nil
}

// EnterHRApp starts a sign-in to the HR app with a key of the employee app. It never makes a session: the person
// still types a code or the password (BR24). Errors: errBadCredentials, rate_limited, unavailable.
func (s *Service) EnterHRApp(ctx context.Context, key string, client netip.Addr) (HRHandoffStep, error) {
	var result HRHandoffStep
	err := s.spendHandoffKey(ctx, key, client, actor.AudienceHR,
		func(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, passwordAt time.Time) error {
			factor, err := findSecondFactor(ctx, tx, accountID)
			if err != nil {
				return err
			}
			kind := challengeSetup
			if factor.Confirmed {
				kind = challengeCode
			}
			// A setup always needs a fresh password (BR9).
			needsPassword := !factor.Confirmed || time.Since(passwordAt) > passwordFreshFor
			token, hash := newToken()
			err = insertChallenge(ctx, tx, store.InsertChallengeParams{
				ID: uuid.NewV7(), AccountID: accountID, Kind: string(kind), TokenHash: hash,
				NeedsPassword: needsPassword, PasswordAt: &passwordAt,
				LifetimeMinutes: int32(challengeLife / time.Minute),
			})
			result = HRHandoffStep{Next: string(kind), Challenge: token, NeedsPassword: needsPassword}
			return err
		})
	if err != nil {
		return HRHandoffStep{}, err
	}
	return result, nil
}

// spendHandoffKey applies the limit of the client and runs the work when the key is good. Only a refusal keeps its
// place in the limit (BR18).
func (s *Service) spendHandoffKey(
	ctx context.Context, key string, client netip.Addr, target actor.Audience, work handoffWork,
) error {
	limit := s.limiter.NewKey("sign-in-client", ratelimit.ClientBucket(client))
	if err := s.limiter.Reserve(ctx, limit, signInClientAttempts, signInWindow); err != nil {
		logAttempt(ctx, target, uuid.Nil(), client, err)
		return err
	}
	accountID, err := s.redeemHandoffKey(ctx, key, target, work)
	if !errors.Is(err, errBadCredentials) {
		s.limiter.Refund(ctx, limit)
	}
	logAttempt(ctx, target, accountID, client, err)
	return err
}

// redeemHandoffKey uses the key once, while the session that made it is live (AB9, D12).
func (s *Service) redeemHandoffKey(
	ctx context.Context, key string, target actor.Audience, work handoffWork,
) (uuid.UUID, error) {
	var found store.GetHandoffKeyRow
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = findHandoffKey(ctx, tx, store.GetHandoffKeyParams{
			TokenHash: hashToken(key), Audience: string(target),
		})
		return err
	})
	if err != nil {
		return uuid.Nil(), err
	}
	// The session that made the key must still live, and the key works once.
	spend := func(ctx context.Context, tx pgx.Tx) error {
		source := otherApp(target)
		passwordAt, err := lockLiveSession(ctx, tx, store.LockLiveSessionParams{
			ID: found.SessionID, Audience: string(source), IdleMinutes: idleMinutes(source),
		})
		if err != nil {
			return err
		}
		if err := useHandoffKey(ctx, tx, found.ID); err != nil {
			return err
		}
		return work(ctx, tx, found.AccountID, passwordAt)
	}
	// The Account row comes before its sessions (N2).
	if target == actor.AudienceHR {
		return found.AccountID, s.inHRAccount(ctx, found.AccountID,
			func(ctx context.Context, tx pgx.Tx, _ signInAccount) error { return spend(ctx, tx) })
	}
	if err := s.requireActiveEmployee(ctx, found.AccountID); err != nil {
		return found.AccountID, err
	}
	return found.AccountID, db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		account, err := lockAccount(ctx, tx, found.AccountID)
		if errors.Is(err, errNoAccount) || (err == nil && !account.Active) {
			return errBadCredentials
		}
		if err != nil {
			return err
		}
		return spend(ctx, tx)
	})
}
