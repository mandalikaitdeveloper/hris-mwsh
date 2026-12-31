package auth

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
)

// findSessionToSignOut returns the live session of the token, of either audience. Errors: errNoSession.
func findSessionToSignOut(ctx context.Context, tx pgx.Tx, token string) (store.GetSessionToSignOutRow, error) {
	row, err := store.New(tx).GetSessionToSignOut(ctx, store.GetSessionToSignOutParams{
		TokenHash:           hashToken(token),
		HrIdleMinutes:       idleMinutes(actor.AudienceHR),
		EmployeeIdleMinutes: idleMinutes(actor.AudienceEmployee),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetSessionToSignOutRow{}, errNoSession
	}
	if err != nil {
		return store.GetSessionToSignOutRow{}, fmt.Errorf("find session to sign out: %w", err)
	}
	return row, nil
}

// revokeSession returns false when the session was already ended.
func revokeSession(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bool, error) {
	ended, err := store.New(tx).RevokeSession(ctx, id)
	if err != nil {
		return false, fmt.Errorf("revoke session: %w", err)
	}
	return ended == 1, nil
}
