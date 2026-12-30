package auth

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
)

// newSession stores a session of the Account and returns its id and the token, which is shown once. passwordAt is
// the time when the person typed the password; a handoff passes the time of the session that it comes from (BR9).
func newSession(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, audience actor.Audience, passwordAt time.Time) (uuid.UUID, Secret, error) {
	token, hash := newToken()
	id := uuid.NewV7()
	err := insertSession(ctx, tx, store.InsertSessionParams{
		ID: id, AccountID: accountID, Audience: string(audience), TokenHash: hash,
		PasswordAt: passwordAt, LifetimeMinutes: lifetimeMinutes(audience),
	})
	if err != nil {
		return uuid.Nil(), "", err
	}
	return id, Secret(token), nil
}

// lifetimeMinutes is nil for a session without a fixed end. The table refuses that for an HR session.
func lifetimeMinutes(audience actor.Audience) *int32 {
	if audience != actor.AudienceHR {
		return nil
	}
	minutes := int32(hrSessionLife / time.Minute)
	return &minutes
}

// idleMinutes is 0 for an unknown audience, so no session of it is ever live.
func idleMinutes(audience actor.Audience) int32 {
	switch audience {
	case actor.AudienceHR:
		return int32(hrIdle / time.Minute)
	case actor.AudienceEmployee:
		return int32(employeeIdle / time.Minute)
	default:
		return 0
	}
}
