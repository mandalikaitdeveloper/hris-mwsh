package auth

import (
	"context"
	"errors"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
)

const actionAccountClosed = "auth.account_closed"

const lastHolderText = "Akun ini satu-satunya Administrator Sistem yang aktif, sehingga tidak bisa ditutup."

// CloseAccount closes the Account in the transaction of the caller, and ends every session of both apps, the
// trusted devices, the started sign-ins, and the open link (BR19). A closed Account is left as it is.
// It takes the row of the system role before the Account row (N2), so the caller must not hold the Account row.
// Errors: not_found, and invalid_state for the last active holder of the system role (BR28).
func (s *Service) CloseAccount(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID) error {
	// Always, also for an Account without the role: that is known only under this lock.
	_, err := s.rights.LockSystemRole(ctx, tx)
	if err != nil {
		return err
	}
	account, err := lockAccount(ctx, tx, accountID)
	if errors.Is(err, errNoAccount) {
		return apierror.NotFound("Akun tidak ditemukan.")
	}
	if err != nil || !account.Active {
		return err
	}
	if err := s.requireAnotherHolder(ctx, tx, accountID); err != nil {
		return err
	}
	if err := setAccountClosed(ctx, tx, accountID); err != nil {
		return err
	}
	counts, err := endAccess(ctx, tx, caller, accountID)
	if err != nil {
		return err
	}
	if counts["links"], err = voidOpenLinks(ctx, tx, accountID); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: actionAccountClosed, EntityID: accountID, Details: counts,
	})
}

// requireAnotherHolder refuses the close that would leave no active holder of the system role. The caller holds
// the lock of the role row, so two closes cannot both count the other one (D14).
func (s *Service) requireAnotherHolder(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	holders, err := s.rights.SystemRoleHolders(ctx, tx)
	if err != nil || !slices.Contains(holders, accountID) {
		return err
	}
	// Only an active Account counts as a holder.
	others, err := countActive(ctx, tx, slices.DeleteFunc(holders, func(id uuid.UUID) bool { return id == accountID }))
	if err != nil {
		return err
	}
	if others == 0 {
		return apierror.InvalidState(lastHolderText)
	}
	return nil
}
