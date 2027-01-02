package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
)

type openLink struct {
	Rights    linkRights // at the issue
	Purpose   string
	ExpiresAt time.Time
}

// redeemable is a link that still works, of an active Account.
type redeemable struct {
	ID, AccountID uuid.UUID
	Rights        linkRights // at the issue
	Factors       factors
}

// voidOpenLinks ends each link that is neither used nor voided, an expired one too. It returns their count.
func voidOpenLinks(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (int64, error) {
	voided, err := store.New(tx).VoidOpenAccessLinks(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("void open access links: %w", err)
	}
	return voided, nil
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

// voidLink ends the link. It returns false when another call used or voided it first.
func voidLink(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bool, error) {
	voided, err := store.New(tx).VoidAccessLink(ctx, id)
	if err != nil {
		return false, fmt.Errorf("void access link: %w", err)
	}
	return voided == 1, nil
}

func insertAccessLink(ctx context.Context, tx pgx.Tx, params store.InsertAccessLinkParams, rights linkRights) (time.Time, error) {
	var err error
	if params.Rights, err = json.Marshal(rights); err != nil {
		return time.Time{}, fmt.Errorf("encode rights of access link: %w", err)
	}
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
	found := openLink{Purpose: row.Purpose, ExpiresAt: row.ExpiresAt}
	if err := json.Unmarshal(row.Rights, &found.Rights); err != nil {
		return nil, fmt.Errorf("decode rights of access link: %w", err)
	}
	return &found, nil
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
	if err := json.Unmarshal(row.Rights, &found.Rights); err != nil {
		return redeemable{}, fmt.Errorf("decode rights of access link: %w", err)
	}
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
// its code. The caller holds the lock of the Account row (N2). It returns the counts for the audit entry.
func endAccess(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID) (map[string]any, error) {
	sessions, err := store.New(tx).RevokeAccountSessions(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("end sessions of the account: %w", err)
	}
	devices, err := dropTrust(ctx, tx, caller, accountID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"sessions": sessions, "devices": devices}, nil
}

// dropTrust removes what could open the HR app again without a new proof: the trusted devices, each with its audit
// entry, and the sign-ins that wait for their code. It returns the count of the devices.
func dropTrust(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID) (int, error) {
	devices, err := store.New(tx).DeleteAccountTrustedDevices(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("remove trusted devices: %w", err)
	}
	if err := store.New(tx).DeleteAccountChallenges(ctx, accountID); err != nil {
		return 0, fmt.Errorf("delete sign-in challenges: %w", err)
	}
	if len(devices) == 0 {
		return 0, nil
	}
	err = audit.RecordMany(ctx, tx, audit.Entry{
		Actor: caller, Action: actionDeviceRemoved, Details: map[string]any{"account_id": accountID},
	}, devices)
	return len(devices), err
}

func revokeOtherSessions(ctx context.Context, tx pgx.Tx, accountID, keepID uuid.UUID) (int64, error) {
	ended, err := store.New(tx).RevokeOtherSessions(ctx, store.RevokeOtherSessionsParams{
		AccountID: accountID, KeepID: keepID,
	})
	if err != nil {
		return 0, fmt.Errorf("end other sessions: %w", err)
	}
	return ended, nil
}

// deleteFactor removes the second factor and its recovery codes.
func deleteFactor(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	if err := store.New(tx).DeleteSecondFactor(ctx, accountID); err != nil {
		return fmt.Errorf("delete second factor: %w", err)
	}
	if err := store.New(tx).DeleteRecoveryCodes(ctx, accountID); err != nil {
		return fmt.Errorf("delete recovery codes: %w", err)
	}
	return nil
}

// countActive returns how many of the Accounts are active.
func countActive(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) (int64, error) {
	count, err := store.New(tx).CountActiveAccounts(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("count active accounts: %w", err)
	}
	return count, nil
}

// countStaying returns how many of the Accounts are open and have no planned close.
func countStaying(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) (int64, error) {
	count, err := store.New(tx).CountStayingAccounts(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("count staying accounts: %w", err)
	}
	return count, nil
}

func setAccountClosed(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	if err := store.New(tx).SetAccountClosed(ctx, id); err != nil {
		return fmt.Errorf("close account: %w", err)
	}
	return nil
}
