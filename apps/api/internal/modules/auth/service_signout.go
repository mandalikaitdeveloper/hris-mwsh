package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
)

const actionSignOut = "auth.sign_out"

// SignOut ends the session of the token, of either audience. A token that opens nothing is no error and changes
// nothing, so a person who signs out always ends on the sign-in page.
func (s *Service) SignOut(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		session, err := findSessionToSignOut(ctx, tx, token)
		if errors.Is(err, errNoSession) {
			return nil
		}
		if err != nil {
			return err
		}
		// The Account row comes before its sessions, as for every change of an Account (N2).
		if _, err := lockAccount(ctx, tx, session.AccountID); err != nil {
			return err
		}
		ended, err := revokeSession(ctx, tx, session.ID)
		if err != nil || !ended {
			return err
		}
		caller := actor.Actor{AccountID: session.AccountID, SessionID: session.ID, Audience: actor.Audience(session.Audience)}
		return recordSession(ctx, tx, caller, actionSignOut, nil)
	})
}
