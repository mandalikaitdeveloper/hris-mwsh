package auth

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/permission"
)

// companyKeys returns the keys of the Account in the Company. The second result is false when the Account may not
// work there. The system role holds every key without a role in the Company (BR26).
func companyKeys(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) ([]permission.Key, bool, error) {
	group, _, err := groupRole(ctx, tx, accountID)
	if err != nil {
		return nil, false, err
	}
	if group.System {
		return permission.All(permission.Company), true, nil
	}
	found, held, err := companyRole(ctx, tx, companyID, accountID)
	if err != nil {
		return nil, false, err
	}
	return ofScope(found.Keys, permission.Company), held, nil
}

// groupKeys returns the keys of the Account in the Group mode. Without a Group role there are none.
func groupKeys(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]permission.Key, error) {
	group, _, err := groupRole(ctx, tx, accountID)
	if err != nil {
		return nil, err
	}
	if group.System {
		return permission.All(permission.Group), nil
	}
	return ofScope(group.Keys, permission.Group), nil
}

// ofScope drops a key that the registry does not know, and a key of the other scope: a Company role never opens
// a Group operation (ADR 0008).
func ofScope(keys []permission.Key, scope permission.Scope) []permission.Key {
	return slices.DeleteFunc(slices.Clone(keys), func(key permission.Key) bool {
		def, known := permission.Lookup(key)
		return !known || def.Scope != scope
	})
}
