package auth

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
)

const actionSecondFactorReset = "auth.second_factor_reset"

// ResetSecondFactor removes the second factor of another Account and ends its access, so the next HR sign-in sets
// the factor up again (BR22). Errors: errAccountNotFound and permission_denied, also for the own Account.
func (s *Service) ResetSecondFactor(ctx context.Context, caller actor.Actor, targetID uuid.UUID) error {
	return s.changeTarget(ctx, caller, targetID, func(ctx context.Context, tx pgx.Tx, _ accessTarget) error {
		if err := deleteFactor(ctx, tx, targetID); err != nil {
			return err
		}
		counts, err := endAccess(ctx, tx, caller, targetID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: actionSecondFactorReset, EntityID: targetID, Details: counts,
		})
	})
}
