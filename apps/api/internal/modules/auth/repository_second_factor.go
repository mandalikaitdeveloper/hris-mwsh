package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// secondFactor is the stored factor of an Account. The zero value stands for none.
type secondFactor struct {
	Sealed    []byte
	Confirmed bool
}

// findSecondFactor returns the zero value for an Account without a factor.
func findSecondFactor(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (secondFactor, error) {
	row, err := store.New(tx).GetSecondFactor(ctx, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return secondFactor{}, nil
	}
	if err != nil {
		return secondFactor{}, fmt.Errorf("get second factor: %w", err)
	}
	return secondFactor{Sealed: row.Secret, Confirmed: row.ConfirmedAt != nil}, nil
}

func insertChallenge(ctx context.Context, tx pgx.Tx, params store.InsertChallengeParams) error {
	if err := store.New(tx).InsertChallenge(ctx, params); err != nil {
		return fmt.Errorf("insert challenge: %w", err)
	}
	return nil
}

// startedSignIn names a challenge and its Account.
type startedSignIn struct {
	ID, AccountID uuid.UUID
	// NeedsPassword marks a challenge from the other app that also asks for the password (BR9).
	NeedsPassword bool
}

// findChallenge returns errBadCredentials for a token that names no challenge.
func findChallenge(ctx context.Context, tx pgx.Tx, token string) (startedSignIn, error) {
	row, err := store.New(tx).GetChallengeByToken(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return startedSignIn{}, errBadCredentials
	}
	if err != nil {
		return startedSignIn{}, fmt.Errorf("find challenge: %w", err)
	}
	return startedSignIn{ID: row.ID, AccountID: row.AccountID, NeedsPassword: row.NeedsPassword}, nil
}

// countAttempt returns errBadCredentials when the challenge is over or has no attempt left.
func countAttempt(ctx context.Context, tx pgx.Tx, challengeID uuid.UUID) error {
	counted, err := store.New(tx).CountChallengeAttempt(ctx, store.CountChallengeAttemptParams{
		ID: challengeID, MaxAttempts: challengeAttempts,
	})
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	return oneRow(counted)
}

type lockedChallenge struct {
	Attempts   int32
	PasswordAt time.Time
}

// lockChallenge locks a live, unused challenge of the kind. Errors: errBadCredentials.
func lockChallenge(ctx context.Context, tx pgx.Tx, id uuid.UUID, kind challengeKind) (lockedChallenge, error) {
	row, err := store.New(tx).LockChallenge(ctx, store.LockChallengeParams{ID: id, Kind: string(kind)})
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedChallenge{}, errBadCredentials
	}
	if err != nil {
		return lockedChallenge{}, fmt.Errorf("lock challenge: %w", err)
	}
	return lockedChallenge{Attempts: row.Attempts, PasswordAt: row.PasswordAt}, nil
}

func useChallenge(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	used, err := store.New(tx).UseChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("use challenge: %w", err)
	}
	return oneRow(used)
}

// saveUnconfirmedFactor returns errBadCredentials for an Account that has a confirmed factor.
func saveUnconfirmedFactor(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, sealed []byte) error {
	saved, err := store.New(tx).SaveUnconfirmedFactor(ctx, store.SaveUnconfirmedFactorParams{
		AccountID: accountID, Secret: sealed,
	})
	if err != nil {
		return fmt.Errorf("save second factor: %w", err)
	}
	return oneRow(saved)
}

// confirmFactor returns errBadCredentials for a factor that is confirmed already.
func confirmFactor(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, step int64) error {
	confirmed, err := store.New(tx).ConfirmFactor(ctx, store.ConfirmFactorParams{AccountID: accountID, Step: &step})
	if err != nil {
		return fmt.Errorf("confirm second factor: %w", err)
	}
	return oneRow(confirmed)
}

// useFactorStep returns errBadCredentials for a time step that was used.
func useFactorStep(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, step int64) error {
	used, err := store.New(tx).UseFactorStep(ctx, store.UseFactorStepParams{AccountID: accountID, Step: &step})
	if err != nil {
		return fmt.Errorf("use time step: %w", err)
	}
	return oneRow(used)
}

// deleteRecoveryCode returns errBadCredentials for a code that the Account does not hold.
func deleteRecoveryCode(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, hash []byte) error {
	deleted, err := store.New(tx).DeleteRecoveryCode(ctx, store.DeleteRecoveryCodeParams{
		AccountID: accountID, CodeHash: hash,
	})
	if err != nil {
		return fmt.Errorf("delete recovery code: %w", err)
	}
	return oneRow(deleted)
}

// replaceRecoveryCodes removes the codes of the Account and stores the new hashes.
func replaceRecoveryCodes(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, hashes [][]byte) error {
	queries := store.New(tx)
	if err := queries.DeleteRecoveryCodes(ctx, accountID); err != nil {
		return fmt.Errorf("delete recovery codes: %w", err)
	}
	err := queries.InsertRecoveryCodes(ctx, store.InsertRecoveryCodesParams{AccountID: accountID, CodeHashes: hashes})
	if err != nil {
		return fmt.Errorf("insert recovery codes: %w", err)
	}
	return nil
}

// oneRow turns a conditional write that matched nothing into the refusal of the sign-in.
func oneRow(affected int64) error {
	if affected != 1 {
		return errBadCredentials
	}
	return nil
}
