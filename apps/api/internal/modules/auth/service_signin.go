package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/ratelimit"
)

const (
	actionSignIn = "auth.sign_in"
	wayPassword  = "password"
)

// SignInEmployee opens a session of the employee app with a password (BR6). client is the address of the person.
// Errors: errBadCredentials for every refusal, and rate_limited or unavailable of the limit (BR18).
func (s *Service) SignInEmployee(ctx context.Context, in SignInInput, client netip.Addr) (SessionToken, error) {
	name := strings.ToLower(strings.TrimSpace(in.Name))
	attempt, err := s.reserveAttempt(ctx, name, client)
	if err != nil {
		logAttempt(ctx, actor.AudienceEmployee, uuid.Nil(), client, err)
		return SessionToken{}, err
	}
	result, accountID, err := s.signInEmployee(ctx, name, string(in.Password))
	// Only a failure counts. A right password and a fault of the system give their place back.
	if !errors.Is(err, errBadCredentials) {
		s.refundAttempt(ctx, attempt)
	}
	logAttempt(ctx, actor.AudienceEmployee, accountID, client, err)
	return result, err
}

// signInEmployee also returns the Account of the name when it is known, for the log (S30).
func (s *Service) signInEmployee(ctx context.Context, name, password string) (SessionToken, uuid.UUID, error) {
	proven, stale, err := s.provePassword(ctx, name, password)
	if err != nil {
		return SessionToken{}, proven.ID, err
	}
	if err := s.requireActiveEmployee(ctx, proven.ID); err != nil {
		return SessionToken{}, proven.ID, err
	}
	var newHash string
	if stale {
		// Before the transaction: a hash takes long, and the lock of the Account row would wait for it.
		if newHash, err = s.passwords.hash(ctx, password); err != nil {
			return SessionToken{}, proven.ID, err
		}
	}
	result, err := s.startEmployeeSession(ctx, proven, newHash)
	return result, proven.ID, err
}

// provePassword does the same password work for an unknown name, a closed Account, and an Account without a
// password, so the time of the answer does not tell which one it was (S15).
func (s *Service) provePassword(ctx context.Context, name, password string) (signInAccount, bool, error) {
	var account signInAccount
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		account, err = findSignInAccount(ctx, tx, name)
		return err
	})
	if err != nil && !errors.Is(err, errNoAccount) {
		return signInAccount{}, false, err
	}
	ok, stale, err := s.passwords.verify(ctx, password, account.Hash)
	if err != nil {
		return account, false, err
	}
	if !ok || !account.Active {
		return account, false, errBadCredentials
	}
	return account, stale, nil
}

// requireActiveEmployee refuses an Account without an Employee, or whose Employee or Company is not active (BR10).
func (s *Service) requireActiveEmployee(ctx context.Context, accountID uuid.UUID) error {
	var bound store.GetBoundEmployeeRow
	err := db.InAccount(ctx, s.pool, accountID, func(ctx context.Context, tx pgx.Tx) (err error) {
		bound, err = findBoundEmployee(ctx, tx, accountID)
		return err
	})
	if err == nil {
		err = db.InCompany(ctx, s.pool, bound.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
			_, err := s.activeNames(ctx, tx, bound)
			return err
		})
	}
	if errors.Is(err, errNotBound) || errors.Is(err, errNotActive) {
		return errBadCredentials
	}
	return err
}

// startEmployeeSession writes the session, the audit entry, and the new hash together. It reads the Account again
// under its lock: a password change or a close that ran after the proof refuses this sign-in (N2). The transaction
// has no Company, because a session and its entry belong to the Account.
func (s *Service) startEmployeeSession(ctx context.Context, proven signInAccount, newHash string) (SessionToken, error) {
	var result SessionToken
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		current, err := lockAccount(ctx, tx, proven.ID)
		if errors.Is(err, errNoAccount) || (err == nil && (!current.Active || current.Hash != proven.Hash)) {
			return errBadCredentials
		}
		if err != nil {
			return err
		}
		id, token, err := newSession(ctx, tx, proven.ID, actor.AudienceEmployee, time.Now())
		if err != nil {
			return err
		}
		if newHash != "" {
			if err := setPasswordHash(ctx, tx, proven.ID, newHash); err != nil {
				return err
			}
		}
		caller := actor.Actor{AccountID: proven.ID, SessionID: id, Audience: actor.AudienceEmployee}
		if err := recordSession(ctx, tx, caller, actionSignIn, map[string]any{"way": wayPassword}); err != nil {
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

// recordSession writes the entry of a session that a person started or ended. It names the audience and no
// personal value (S28).
func recordSession(ctx context.Context, tx pgx.Tx, caller actor.Actor, action string, details map[string]any) error {
	all := map[string]any{"audience": string(caller.Audience)}
	for key, value := range details {
		all[key] = value
	}
	return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: action, EntityID: caller.SessionID, Details: all})
}

// attempt holds the places that one sign-in took in the two limits.
type attempt struct {
	name, client ratelimit.Key
}

// reserveAttempt takes a place in the limit of the name with the client, and in the wider limit of the client
// (BR18). The places are taken before the password check, so parallel attempts cannot pass a limit.
func (s *Service) reserveAttempt(ctx context.Context, name string, client netip.Addr) (attempt, error) {
	bucket := ratelimit.ClientBucket(client)
	taken := attempt{
		name:   s.limiter.NewKey("sign-in-name", name, bucket),
		client: s.limiter.NewKey("sign-in-client", bucket),
	}
	if err := s.limiter.Reserve(ctx, taken.name, signInAttempts, signInWindow); err != nil {
		return attempt{}, err
	}
	if err := s.limiter.Reserve(ctx, taken.client, signInClientAttempts, signInWindow); err != nil {
		s.limiter.Refund(ctx, taken.name)
		return attempt{}, err
	}
	return taken, nil
}

func (s *Service) refundAttempt(ctx context.Context, taken attempt) {
	s.limiter.Refund(ctx, taken.name)
	s.limiter.Refund(ctx, taken.client)
}

// logAttempt is the security event of a sign-in (S30). It never holds the typed name: a person can type the
// password into that field.
func logAttempt(ctx context.Context, audience actor.Audience, accountID uuid.UUID, client netip.Addr, err error) {
	attributes := []any{
		"request_id", apierror.RequestID(ctx), "audience", string(audience), "outcome", outcome(err),
		"client", cutAddress(client),
	}
	if accountID != uuid.Nil() {
		attributes = append(attributes, "account_id", accountID.String())
	}
	if err == nil {
		slog.InfoContext(ctx, "sign-in attempt", attributes...)
		return
	}
	slog.WarnContext(ctx, "sign-in attempt", attributes...)
}

func outcome(err error) string {
	if err == nil {
		return "success"
	}
	if errors.Is(err, errBadCredentials) {
		return string(apierror.CodeInvalidCredentials)
	}
	if body, ok := errors.AsType[*apierror.ErrorBody](err); ok {
		return string(body.Code)
	}
	return string(apierror.CodeInternal)
}

// cutAddress keeps the network of an address for an investigation, not the address of a person (S03).
func cutAddress(address netip.Addr) string {
	bits := 48
	if address.Is4() {
		bits = 24
	}
	network, err := address.Prefix(bits)
	if err != nil {
		return "unknown"
	}
	return network.String()
}
