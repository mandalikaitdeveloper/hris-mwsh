package auth

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
)

// challengeKind says what a started sign-in to the HR app waits for.
type challengeKind string

const (
	challengeCode  challengeKind = "code"  // the Account has a second factor
	challengeSetup challengeKind = "setup" // it has none yet (BR5)
)

// stepSession is the next step of a sign-in that needs none: a trusted device (BR23).
const stepSession = "session"

// SignInHR proves the password for the HR app and starts the wait for the second factor. Without a trusted device
// it makes no session (BR4).
// Errors: errBadCredentials for every refusal, also for an Account without a right (BR10), and rate_limited or
// unavailable of the limit (BR18).
func (s *Service) SignInHR(ctx context.Context, in HRSignInInput, client netip.Addr) (HRSignInStep, error) {
	name := strings.ToLower(strings.TrimSpace(in.Name))
	taken, err := s.reserveAttempt(ctx, name, client)
	if err != nil {
		logAttempt(ctx, actor.AudienceHR, uuid.Nil(), client, err)
		return HRSignInStep{}, err
	}
	result, accountID, err := s.signInHR(ctx, name, string(in.Password), string(in.DeviceToken))
	if !errors.Is(err, errBadCredentials) {
		s.refundAttempt(ctx, taken)
	}
	logAttempt(ctx, actor.AudienceHR, accountID, client, err)
	return result, err
}

// signInHR also returns the Account of the name when it is known, for the log (S30).
func (s *Service) signInHR(ctx context.Context, name, password, device string) (HRSignInStep, uuid.UUID, error) {
	proven, stale, err := s.provePassword(ctx, name, password)
	if err != nil {
		return HRSignInStep{}, proven.ID, err
	}
	var newHash string
	if stale {
		// Before the transaction: a hash takes long, and the lock of the Account row would wait for it.
		if newHash, err = s.passwords.hash(ctx, password); err != nil {
			return HRSignInStep{}, proven.ID, err
		}
	}
	result, err := s.startChallenge(ctx, proven, newHash, device)
	return result, proven.ID, err
}

// requireRight refuses an Account that holds no right at all, so the HR app is closed to it (BR10; BR12 of
// organization).
func (s *Service) requireRight(ctx context.Context, accountID uuid.UUID) error {
	var held bool
	err := db.InAccount(ctx, s.pool, accountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		held, err = s.rights.HasAnyRight(ctx, tx, accountID)
		return err
	})
	if err == nil && !held {
		return errBadCredentials
	}
	return err
}

type hrWork func(ctx context.Context, tx pgx.Tx, account signInAccount) error

// inHRAccount is the one transaction that gives an Account something of the HR app. It locks the Account row (N2) and
// then checks the rights: who gives or takes a role takes the same lock, so no role goes away before the commit (BR10,
// D14).
// work runs after the setting of the Account is cleared. Errors: errBadCredentials for a closed Account and for an
// Account without a right.
func (s *Service) inHRAccount(ctx context.Context, accountID uuid.UUID, work hrWork) error {
	var account signInAccount
	return db.InAccountThenCompany(ctx, s.pool, db.Target{AccountID: accountID},
		func(ctx context.Context, tx pgx.Tx) (err error) {
			account, err = lockAccount(ctx, tx, accountID)
			if errors.Is(err, errNoAccount) || (err == nil && !account.Active) {
				return errBadCredentials
			}
			if err != nil {
				return err
			}
			held, err := s.rights.HasAnyRight(ctx, tx, accountID)
			if err == nil && !held {
				return errBadCredentials
			}
			return err
		},
		func(ctx context.Context, tx pgx.Tx) error { return work(ctx, tx, account) })
}

// startChallenge reads the Account again under its lock, as for a session (N2). The challenge keeps the time of the
// password, which the session takes (BR9). A live device of the Account gets the session at once.
func (s *Service) startChallenge(
	ctx context.Context, proven signInAccount, newHash, device string,
) (HRSignInStep, error) {
	var result HRSignInStep
	err := s.inHRAccount(ctx, proven.ID, func(ctx context.Context, tx pgx.Tx, current signInAccount) (err error) {
		if current.Hash != proven.Hash {
			return errBadCredentials
		}
		if result, err = startHRStep(ctx, tx, proven.ID, device); err != nil || newHash == "" {
			return err
		}
		return setPasswordHash(ctx, tx, proven.ID, newHash)
	})
	if err != nil {
		return HRSignInStep{}, err
	}
	return result, nil
}

// startHRStep decides what a right password gets. A device counts only with a confirmed factor. The caller holds
// the lock of the Account row.
func startHRStep(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, device string) (HRSignInStep, error) {
	factor, err := findSecondFactor(ctx, tx, accountID)
	if err != nil {
		return HRSignInStep{}, err
	}
	kind := challengeSetup
	if factor.Confirmed {
		kind = challengeCode
		trusted, err := useTrustedDevice(ctx, tx, accountID, device)
		if err != nil {
			return HRSignInStep{}, err
		}
		if trusted {
			_, session, err := openHRSession(ctx, tx, accountID, time.Now(), wayTrustedDevice)
			return HRSignInStep{
				Next: stepSession, Token: session.Token,
				ExpiresAt: session.ExpiresAt, IdleEndsAt: &session.IdleEndsAt,
			}, err
		}
	}
	token, hash := newToken()
	err = insertChallenge(ctx, tx, store.InsertChallengeParams{
		ID: uuid.NewV7(), AccountID: accountID, Kind: string(kind), TokenHash: hash,
		LifetimeMinutes: int32(challengeLife / time.Minute),
	})
	return HRSignInStep{Next: string(kind), Challenge: token}, err
}
