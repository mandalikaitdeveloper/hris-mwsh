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

type openLink struct {
	Purpose   string
	ExpiresAt time.Time
}

// redeemable is a link that still works, of an active Account.
type redeemable struct {
	ID, AccountID uuid.UUID
	Factors       factors
}

// voidOpenLinks ends each link that is neither used nor voided, an expired one too.
func voidOpenLinks(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	if _, err := store.New(tx).VoidOpenAccessLinks(ctx, accountID); err != nil {
		return fmt.Errorf("void open access links: %w", err)
	}
	return nil
}

// voidLiveLink ends the link that still works. Errors: errNoOpenLink.
func voidLiveLink(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (uuid.UUID, error) {
	id, err := store.New(tx).VoidLiveAccessLink(ctx, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil(), errNoOpenLink
	}
	if err != nil {
		return uuid.Nil(), fmt.Errorf("void access link: %w", err)
	}
	return id, nil
}

func insertAccessLink(ctx context.Context, tx pgx.Tx, params store.InsertAccessLinkParams) (time.Time, error) {
	expiresAt, err := store.New(tx).InsertAccessLink(ctx, params)
	if err != nil {
		return time.Time{}, fmt.Errorf("insert access link: %w", err)
	}
	return expiresAt, nil
}

// findOpenLink returns nil when the Account has no link that still works.
func findOpenLink(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (*openLink, error) {
	row, err := store.New(tx).GetOpenAccessLink(ctx, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get open access link: %w", err)
	}
	return &openLink{Purpose: row.Purpose, ExpiresAt: row.ExpiresAt}, nil
}

// findRedeemableLink returns errLinkDead for every link that does not work, so the answers cannot differ.
func findRedeemableLink(ctx context.Context, tx pgx.Tx, tokenHash []byte) (redeemable, error) {
	row, err := store.New(tx).GetRedeemableAccessLink(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return redeemable{}, errLinkDead
	}
	if err != nil {
		return redeemable{}, fmt.Errorf("find access link: %w", err)
	}
	found := redeemable{ID: row.ID, AccountID: row.AccountID, Factors: passwordOnly}
	if row.HasFactor {
		found.Factors = withSecondFactor
	}
	return found, nil
}

// useAccessLink returns errLinkDead when another call used or voided the link first.
func useAccessLink(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	used, err := store.New(tx).UseAccessLink(ctx, id)
	if err != nil {
		return fmt.Errorf("use access link: %w", err)
	}
	if used != 1 {
		return errLinkDead
	}
	return nil
}

// endAccess ends every session of both apps, removes the trusted devices, and drops each sign-in that waits for
// its code. The caller holds the lock of the
// Account row (N2). It returns the counts for the audit entry.
func endAccess(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (map[string]any, error) {
	sessions, err := store.New(tx).RevokeAccountSessions(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("end sessions of the account: %w", err)
	}
	devices, err := store.New(tx).DeleteAccountTrustedDevices(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("remove trusted devices: %w", err)
	}
	if err := store.New(tx).DeleteAccountChallenges(ctx, accountID); err != nil {
		return nil, fmt.Errorf("delete sign-in challenges: %w", err)
	}
	return map[string]any{"sessions": sessions, "devices": devices}, nil
}
