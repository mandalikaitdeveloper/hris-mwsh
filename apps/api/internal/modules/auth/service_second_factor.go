package auth

import (
	"context"
	"encoding/base32"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/sealed"
)

const (
	actionSecondFactorSet       = "auth.second_factor_set"
	actionRecoveryCodesReplaced = "auth.recovery_codes_replaced"

	wayCode          = "code"
	wayRecoveryCode  = "recovery_code"
	wayTrustedDevice = "trusted_device"

	// factorIssuer is the name that the authenticator app shows beside the username.
	factorIssuer = "HRIS"
)

// signInStep is one call of a started sign-in.
type signInStep struct {
	kind   challengeKind
	client netip.Addr
	// guesses marks a step that checks a code. It takes an attempt of the challenge and of the Account.
	guesses bool
	// password is checked when the challenge needs it, or when it stands in place of the code (BR9, BR24).
	password string
	// noCode marks a step that sends no code, so only the password can be what the person typed.
	noCode bool
}

// FinishWithCode opens the HR session with a code of the authenticator, with a recovery code, which then ends, or
// with the password on a trusted device (BR9). A wanted trust needs a code of the authenticator (BR23).
// Errors: errBadCredentials, validation_failed at device_label, rate_limited, unavailable.
func (s *Service) FinishWithCode(ctx context.Context, in HRCodeInput, client netip.Addr) (HRCodeDone, error) {
	trust := deviceTrust{asked: in.TrustDevice, label: strings.TrimSpace(in.DeviceLabel)}
	if err := trust.check(); err != nil {
		return HRCodeDone{}, err
	}
	code := string(in.Code)
	step := signInStep{
		kind: challengeCode, client: client, guesses: true, password: string(in.Password), noCode: code == "",
	}
	var result HRCodeDone
	err := s.runStep(ctx, step, string(in.Challenge),
		func(ctx context.Context, tx pgx.Tx, started startedSignIn, challenge lockedChallenge) error {
			way, err := s.proveSecond(ctx, tx, started.AccountID, code, string(in.DeviceToken))
			if err != nil {
				return err
			}
			if err := useChallenge(ctx, tx, started.ID); err != nil {
				return err
			}
			caller, session, err := openHRSession(ctx, tx, started.AccountID, challenge.PasswordAt, way)
			if err != nil {
				return err
			}
			result = HRCodeDone{SessionToken: session}
			if !trust.asked || way != wayCode {
				return nil
			}
			result.DeviceToken, err = trustDevice(ctx, tx, caller, trust.label)
			return err
		})
	if err != nil {
		return HRCodeDone{}, err
	}
	return result, nil
}

// proveSecond takes what stands beside the password: a code, or else a trusted device. Without a code the caller
// has checked the password in this call.
func (s *Service) proveSecond(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, code, device string) (string, error) {
	if code != "" {
		return s.spendCode(ctx, tx, accountID, code)
	}
	trusted, err := useTrustedDevice(ctx, tx, accountID, device)
	if err == nil && !trusted {
		err = errBadCredentials
	}
	return wayTrustedDevice, err
}

// spendCode takes a code of the authenticator or a recovery code, each of which works once.
func (s *Service) spendCode(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, code string) (string, error) {
	if !isAuthenticatorCode(code) {
		return wayRecoveryCode, deleteRecoveryCode(ctx, tx, accountID, hashRecoveryCode(s.recoveryKey, code))
	}
	return wayCode, s.spendAuthenticatorCode(ctx, tx, accountID, code)
}

// spendAuthenticatorCode refuses a code of a time step that was used (RFC 6238 §5.2).
func (s *Service) spendAuthenticatorCode(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, code string) error {
	step, err := s.matchFactor(ctx, tx, accountID, code)
	if err != nil {
		return err
	}
	return useFactorStep(ctx, tx, accountID, step)
}

// matchFactor returns the time step of the code. Errors: errBadCredentials.
func (s *Service) matchFactor(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, code string) (int64, error) {
	factor, err := findSecondFactor(ctx, tx, accountID)
	if err != nil {
		return 0, err
	}
	if factor.Sealed == nil {
		return 0, errBadCredentials
	}
	secret, err := s.sealed.Open(factor.Sealed, factorPlace(accountID))
	if err != nil {
		return 0, err
	}
	step, ok := matchCode(secret, code, time.Now())
	if !ok {
		return 0, errBadCredentials
	}
	return step, nil
}

// SetUpFactor gives a new secret for a setup challenge. It replaces an unconfirmed one, and never a confirmed one.
// Errors: errBadCredentials, rate_limited, unavailable.
func (s *Service) SetUpFactor(ctx context.Context, token string, client netip.Addr) (FactorSetupDTO, error) {
	var result FactorSetupDTO
	err := s.runStep(ctx, signInStep{kind: challengeSetup, client: client}, token,
		func(ctx context.Context, tx pgx.Tx, started startedSignIn, challenge lockedChallenge) error {
			// A challenge without a code left is over.
			if challenge.Attempts >= challengeAttempts {
				return errBadCredentials
			}
			secret := newFactorSecret()
			err := saveUnconfirmedFactor(ctx, tx, started.AccountID, s.sealed.Seal(secret, factorPlace(started.AccountID)))
			if err != nil {
				return err
			}
			username, _, err := accountProfile(ctx, tx, started.AccountID)
			result = FactorSetupDTO{
				Secret:     base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret),
				OtpauthURL: otpauthURL(factorIssuer, username, secret),
			}
			return err
		})
	if err != nil {
		return FactorSetupDTO{}, err
	}
	return result, nil
}

// ConfirmFactor takes the first code of the authenticator, confirms the factor, and opens the HR session. The
// recovery codes are in this answer only (BR5). Errors: errBadCredentials, rate_limited, unavailable.
func (s *Service) ConfirmFactor(ctx context.Context, in ChallengeCodeInput, client netip.Addr) (HRSetupDone, error) {
	code := string(in.Code)
	step := signInStep{kind: challengeSetup, client: client, guesses: true, password: string(in.Password)}
	var result HRSetupDone
	err := s.runStep(ctx, step, string(in.Challenge),
		func(ctx context.Context, tx pgx.Tx, started startedSignIn, challenge lockedChallenge) error {
			step, err := s.matchFactor(ctx, tx, started.AccountID, code)
			if err != nil {
				return err
			}
			if err := confirmFactor(ctx, tx, started.AccountID, step); err != nil {
				return err
			}
			codes, err := s.storeNewRecoveryCodes(ctx, tx, started.AccountID)
			if err != nil {
				return err
			}
			if err := useChallenge(ctx, tx, started.ID); err != nil {
				return err
			}
			_, session, err := openHRSession(ctx, tx, started.AccountID, challenge.PasswordAt, wayCode)
			if err != nil {
				return err
			}
			result = HRSetupDone{SessionToken: session, RecoveryCodes: codes}
			// The entry names the Account: the factor is a part of it and outlives the session.
			return audit.Record(ctx, tx, audit.Entry{
				Actor:  actor.Actor{AccountID: started.AccountID, Audience: actor.AudienceHR},
				Action: actionSecondFactorSet, EntityID: started.AccountID,
			})
		})
	if err != nil {
		return HRSetupDone{}, err
	}
	return result, nil
}

// ReplaceRecoveryCodes ends the old codes and returns ten new ones. It needs a code of the authenticator, because a
// session alone must not be enough (BR24). Errors: errWrongCode, rate_limited, unavailable.
func (s *Service) ReplaceRecoveryCodes(ctx context.Context, caller actor.Actor, code string, client netip.Addr) (RecoveryCodesDTO, error) {
	caller = ofTheAccount(caller)
	key := s.codeKey(caller.AccountID, client)
	if err := s.limiter.Reserve(ctx, key, codeAttempts, signInWindow); err != nil {
		return RecoveryCodesDTO{}, err
	}
	var codes []string
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		if _, err := lockAccount(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		if err := s.spendAuthenticatorCode(ctx, tx, caller.AccountID, code); err != nil {
			return err
		}
		if codes, err = s.storeNewRecoveryCodes(ctx, tx, caller.AccountID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: actionRecoveryCodesReplaced, EntityID: caller.AccountID,
		})
	})
	if errors.Is(err, errBadCredentials) {
		slog.WarnContext(ctx, "recovery codes refused",
			"request_id", apierror.RequestID(ctx), "account_id", caller.AccountID.String())
		return RecoveryCodesDTO{}, errWrongCode
	}
	s.limiter.Refund(ctx, key)
	if err != nil {
		return RecoveryCodesDTO{}, err
	}
	return RecoveryCodesDTO{RecoveryCodes: codes}, nil
}

func (s *Service) storeNewRecoveryCodes(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]string, error) {
	codes := newRecoveryCodes()
	hashes := make([][]byte, len(codes))
	for i, code := range codes {
		hashes[i] = hashRecoveryCode(s.recoveryKey, code)
	}
	return codes, replaceRecoveryCodes(ctx, tx, accountID, hashes)
}

type stepWork func(ctx context.Context, tx pgx.Tx, started startedSignIn, challenge lockedChallenge) error

// runStep applies the limits of a started sign-in and runs the work under the locks of the Account and of the
// challenge (N2). Only a refusal keeps its places in the limits of BR18.
func (s *Service) runStep(ctx context.Context, step signInStep, token string, work stepWork) error {
	clientKey := s.limiter.NewKey("sign-in-client", ratelimit.ClientBucket(step.client))
	if err := s.limiter.Reserve(ctx, clientKey, signInClientAttempts, signInWindow); err != nil {
		logAttempt(ctx, actor.AudienceHR, uuid.Nil(), step.client, err)
		return err
	}
	taken := []ratelimit.Key{clientKey}
	accountID, err := s.runCountedStep(ctx, step, token, &taken, work)
	if !errors.Is(err, errBadCredentials) {
		for _, key := range taken {
			s.limiter.Refund(ctx, key)
		}
	}
	logAttempt(ctx, actor.AudienceHR, accountID, step.client, err)
	return err
}

// runCountedStep adds the key of the Account to taken once it holds that place.
func (s *Service) runCountedStep(
	ctx context.Context, step signInStep, token string, taken *[]ratelimit.Key, work stepWork,
) (uuid.UUID, error) {
	var started startedSignIn
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		started, err = findChallenge(ctx, tx, token)
		return err
	})
	if err != nil {
		return uuid.Nil(), err
	}
	if step.guesses {
		key := s.codeKey(started.AccountID, step.client)
		if err := s.limiter.Reserve(ctx, key, codeAttempts, signInWindow); err != nil {
			return started.AccountID, err
		}
		*taken = append(*taken, key)
	}
	// The role can have gone since the password step (BR10).
	if err := s.requireRole(ctx, started.AccountID); err != nil {
		return started.AccountID, err
	}
	if step.guesses {
		// An own transaction before the check: whatever happens after it, the attempt stays counted (AB6).
		err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
			return countAttempt(ctx, tx, started.ID)
		})
		if err != nil {
			return started.AccountID, err
		}
	}
	proven, err := s.proveStepPassword(ctx, step, started)
	if err != nil {
		return started.AccountID, err
	}
	return started.AccountID, db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		account, err := lockAccount(ctx, tx, started.AccountID)
		if errors.Is(err, errNoAccount) || (err == nil && !account.Active) {
			return errBadCredentials
		}
		if err != nil {
			return err
		}
		challenge, err := lockChallenge(ctx, tx, started.ID, step.kind)
		if err != nil {
			return err
		}
		if proven != "" {
			// A password change after the check refuses this step, and a typed password gives a new time (BR9).
			if account.Hash != proven {
				return errBadCredentials
			}
			challenge.PasswordAt = time.Now()
		}
		return work(ctx, tx, started, challenge)
	})
}

// proveStepPassword checks the password of a step that asks for it, and returns the hash that matched. It runs
// before the transaction, because a hash takes long. Errors: errBadCredentials.
func (s *Service) proveStepPassword(ctx context.Context, step signInStep, started startedSignIn) (string, error) {
	// A step that only reads the secret of a setup proves nothing yet: the confirm asks for the password.
	if !step.guesses || (!started.NeedsPassword && !step.noCode) {
		return "", nil
	}
	if step.password == "" {
		return "", errBadCredentials
	}
	var hash string
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		hash, err = passwordHashOf(ctx, tx, started.AccountID)
		return err
	})
	if err != nil {
		return "", err
	}
	ok, _, err := s.passwords.verify(ctx, step.password, hash)
	if err == nil && !ok {
		err = errBadCredentials
	}
	return hash, err
}

// codeKey counts the wrong codes of one Account from one client, over all its started sign-ins (BR18).
func (s *Service) codeKey(accountID uuid.UUID, client netip.Addr) ratelimit.Key {
	return s.limiter.NewKey("sign-in-code", accountID.String(), ratelimit.ClientBucket(client))
}

// openHRSession makes the session and its audit entry in the transaction of the second factor (D12).
func openHRSession(
	ctx context.Context, tx pgx.Tx, accountID uuid.UUID, passwordAt time.Time, way string,
) (actor.Actor, SessionToken, error) {
	id, token, err := newSession(ctx, tx, accountID, actor.AudienceHR, passwordAt)
	if err != nil {
		return actor.Actor{}, SessionToken{}, err
	}
	caller := actor.Actor{AccountID: accountID, SessionID: id, Audience: actor.AudienceHR}
	if err := recordSession(ctx, tx, caller, actionSignIn, map[string]any{"way": way}); err != nil {
		return actor.Actor{}, SessionToken{}, err
	}
	ends, err := sessionEnds(ctx, tx, id, idleMinutes(actor.AudienceHR))
	return caller, SessionToken{Token: string(token), SessionEnds: ends}, err
}

// factorPlace binds the sealed secret to its row, so a copy in another row does not open.
func factorPlace(accountID uuid.UUID) sealed.Place {
	return sealed.Place{Table: "second_factors", Column: "secret", ID: accountID.String()}
}

// isAuthenticatorCode tells a code of the app from a recovery code, which has letters and ten characters.
func isAuthenticatorCode(code string) bool {
	if len(code) != codeDigits {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
