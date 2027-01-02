package organization

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

// giver is the caller of a change of rights, with the rights that it holds at this moment. The keys of the request are
// older than the locks, so they decide nothing here (S14, L001). The rules are those of flow.md → Who may give which
// right.
type giver struct {
	forGroup bool // the operation works for the Group and not in the Company of the caller
	// companyRoleIDs are the own Jabatan in the Company of the change, today and later. Nobody raises the rights of a later
	// one either (AB7 of employee).
	companyRoleIDs []uuid.UUID
	groupRoleID    uuid.UUID // the own Group role, or the nil UUID
	companyKeys    []permission.Key
	groupKeys      []permission.Key
}

// currentGiver reads the caller in the transaction of the change, after its locks. The transaction shows the rows of
// companyID. A change of Group rights passes the nil UUID.
func (s *Service) currentGiver(ctx context.Context, tx pgx.Tx, caller actor.Actor, companyID uuid.UUID) (giver, error) {
	by := giver{forGroup: caller.CompanyID == uuid.Nil()}
	group, err := findGroupRole(ctx, tx, caller.AccountID)
	if err != nil {
		return giver{}, err
	}
	by.groupRoleID, by.groupKeys = group.ID, ofScope(group.Keys, permission.Group)
	if group.System {
		by.groupKeys = permission.All(permission.Group)
	}
	if companyID == uuid.Nil() {
		return by, nil
	}
	own, err := findCompanyRole(ctx, tx, companyID, caller.AccountID)
	if err != nil {
		return giver{}, err
	}
	by.companyRoleIDs, by.companyKeys = own.IDs, ofScope(own.Keys, permission.Company)
	if group.System {
		by.companyKeys = permission.All(permission.Company)
	}
	return by, nil
}

// mayMoveCompanyKeys reports whether the caller may give and take the keys of a Jabatan. A key that the registry does
// not know gives nothing, so it needs no right.
func (g giver) mayMoveCompanyKeys(keys []permission.Key) bool {
	keys = ofScope(keys, permission.Company)
	if g.forGroup {
		// The one exception to "only the own rights" (BR18).
		return len(keys) == 0 || slices.Contains(g.groupKeys, permission.OrganizationSetupGrant)
	}
	return holdsEach(g.companyKeys, keys)
}

// mayChangeCompanyRole checks a change that adds or removes the keys of the Jabatan. Errors: permission_denied.
func (g giver) mayChangeCompanyRole(roleID uuid.UUID, moved []permission.Key) error {
	if slices.Contains(g.companyRoleIDs, roleID) || !g.mayMoveCompanyKeys(moved) {
		return apierror.PermissionDenied()
	}
	return nil
}

// mayChangeGroupRole is the same check for a Group role. There is no exception: only the own Group rights (BR19).
// Errors: permission_denied.
func (g giver) mayChangeGroupRole(roleID uuid.UUID, moved []permission.Key) error {
	if roleID == g.groupRoleID || !g.mayMoveGroupKeys(moved) {
		return apierror.PermissionDenied()
	}
	return nil
}

func (g giver) mayMoveGroupKeys(keys []permission.Key) bool {
	return g.forGroup && holdsEach(g.groupKeys, ofScope(keys, permission.Group))
}

// beyond returns the keys of the scope that fail the check, so a list can leave out the roles that hold one.
func beyond(scope permission.Scope, mayMove func(keys []permission.Key) bool) []permission.Key {
	return slices.DeleteFunc(permission.All(scope), func(key permission.Key) bool { return mayMove([]permission.Key{key}) })
}

func holdsEach(held, wanted []permission.Key) bool {
	return !slices.ContainsFunc(wanted, func(key permission.Key) bool { return !slices.Contains(held, key) })
}
