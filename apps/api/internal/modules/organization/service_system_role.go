package organization

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// SystemRole is the one Group role that holds every key.
type SystemRole struct {
	ID          uuid.UUID
	FirstHeldAt *time.Time // nil while nobody ever held it
}

// LockSystemRole locks the row of the system role until the end of the transaction. It is the first lock of each
// change that gives or takes a role or closes an Account, before the Account row (docs/modules/organization/flow.md →
// Locks).
func (s *Service) LockSystemRole(ctx context.Context, tx pgx.Tx) (SystemRole, error) {
	return lockSystemRole(ctx, tx)
}

// SystemRoleHolders returns every Account that holds the system role, also a closed one: only auth knows the status
// of an Account. The caller holds the lock of the role when it decides on the answer.
func (s *Service) SystemRoleHolders(ctx context.Context, tx pgx.Tx) ([]uuid.UUID, error) {
	return systemRoleHolders(ctx, tx)
}

// HoldSystemRoleFirst makes the Account the first holder of the system role. Only cmd/bootstrap reaches it, through
// auth, with a transaction of the owner of the tables: the database refuses it to hris_app. The caller holds the lock
// of the role and writes the audit entry. Errors: ErrSystemRoleTaken.
func (s *Service) HoldSystemRoleFirst(ctx context.Context, tx pgx.Tx, accountID, roleID uuid.UUID) error {
	if err := setSystemRoleFirstHeld(ctx, tx, roleID); err != nil {
		return err
	}
	return insertGroupRoleHolder(ctx, tx, accountID, roleID)
}
