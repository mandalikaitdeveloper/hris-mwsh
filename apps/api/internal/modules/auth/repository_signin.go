package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// signInAccount is what a password proof reads about an Account. The zero value stands for no Account: it has no
// hash and is not active.
type signInAccount struct {
	ID   uuid.UUID
	Hash string
	// Active is false for a closed Account, and from the instant of a planned close on.
	Active bool

	// The rest is set by lockAccount only.
	Version int32
	Closed  bool // the close itself ran
	Closing bool // a close is planned, or its instant has come
}

// findSignInAccount takes a normalized name: with an @ it is an email, with the form of a username it is one, and
// anything else matches nothing. Errors: errNoAccount.
func findSignInAccount(ctx context.Context, tx pgx.Tx, name string) (signInAccount, error) {
	var params store.GetSignInAccountParams
	switch {
	case strings.Contains(name, "@"):
		params.Email = &name
	case validUsername(name):
		params.Username = &name
	}
	row, err := store.New(tx).GetSignInAccount(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return signInAccount{}, errNoAccount
	}
	if err != nil {
		return signInAccount{}, fmt.Errorf("find account: %w", err)
	}
	return toSignInAccount(row.ID, row.PasswordHash, row.Active), nil
}

// lockAccount locks the row until the end of the transaction. Errors: errNoAccount.
func lockAccount(ctx context.Context, tx pgx.Tx, id uuid.UUID) (signInAccount, error) {
	row, err := store.New(tx).LockAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return signInAccount{}, errNoAccount
	}
	if err != nil {
		return signInAccount{}, fmt.Errorf("lock account: %w", err)
	}
	account := toSignInAccount(id, row.PasswordHash, row.Active)
	account.Version, account.Closed, account.Closing = row.Version, row.Closed, row.Closing
	return account, nil
}

func toSignInAccount(id uuid.UUID, hash *string, active bool) signInAccount {
	account := signInAccount{ID: id, Active: active}
	if hash != nil {
		account.Hash = *hash
	}
	return account
}

func setPasswordHash(ctx context.Context, tx pgx.Tx, id uuid.UUID, hash string) error {
	if err := store.New(tx).SetPasswordHash(ctx, store.SetPasswordHashParams{ID: id, PasswordHash: &hash}); err != nil {
		return fmt.Errorf("set password hash: %w", err)
	}
	return nil
}

// passwordHashOf is empty for an Account without a password. Errors: errBadCredentials.
func passwordHashOf(ctx context.Context, tx pgx.Tx, id uuid.UUID) (string, error) {
	hash, err := store.New(tx).GetPasswordHash(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errBadCredentials
	}
	if err != nil {
		return "", fmt.Errorf("get password hash: %w", err)
	}
	return toSignInAccount(id, hash, true).Hash, nil
}

func sessionEnds(ctx context.Context, tx pgx.Tx, id uuid.UUID, idle int32) (SessionEnds, error) {
	row, err := store.New(tx).GetSessionEnds(ctx, store.GetSessionEndsParams{ID: id, IdleMinutes: idle})
	if err != nil {
		return SessionEnds{}, fmt.Errorf("read session ends: %w", err)
	}
	return SessionEnds{ExpiresAt: row.ExpiresAt, IdleEndsAt: row.IdleEndsAt}, nil
}
