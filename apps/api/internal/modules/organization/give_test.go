package organization_test

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// giving runs a give or take as the module auth does: the row of the system role, the Account, then the Company.
func giving(t *testing.T, kit *testkit.DB, svc *organization.Service, companyID, accountID uuid.UUID, fn work) error {
	t.Helper()
	return db.InAccountThenCompany(t.Context(), kit.App, db.Target{AccountID: accountID, CompanyID: companyID},
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := svc.LockSystemRole(ctx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, accountID)
			return err
		}, fn)
}

type company struct {
	t   *testing.T
	kit *testkit.DB
	svc *organization.Service
	id  uuid.UUID
}

func newCompany(t *testing.T) company {
	t.Helper()
	kit := testkit.NewDB(t)
	return company{t: t, kit: kit, svc: newService(kit), id: kit.NewCompany(t)}
}

func (c company) give(who actor.Actor, accountID, roleID uuid.UUID, reason organization.Reason) error {
	return giving(c.t, c.kit, c.svc, c.id, accountID, func(ctx context.Context, tx pgx.Tx) error {
		return c.svc.GiveCompanyRole(ctx, tx, who, organization.CompanyRoleGrant{
			CompanyID: c.id, AccountID: accountID, RoleID: roleID, Reason: reason,
		})
	})
}

func (c company) take(who actor.Actor, accountID uuid.UUID, reason organization.Reason) error {
	return giving(c.t, c.kit, c.svc, c.id, accountID, func(ctx context.Context, tx pgx.Tx) error {
		return c.svc.TakeCompanyRole(ctx, tx, who, organization.CompanyRoleRemoval{CompanyID: c.id, AccountID: accountID, Reason: reason})
	})
}

func (c company) heldBy(accountID uuid.UUID) (roles []uuid.UUID) {
	c.t.Helper()
	require.NoError(c.t, c.kit.Owner.QueryRow(c.t.Context(),
		`SELECT coalesce(array_agg(role_id), '{}') FROM account_company_roles WHERE company_id = $1 AND account_id = $2`,
		c.id, accountID).Scan(&roles))
	return roles
}

// BR10: another Jabatan replaces the first one.
func TestAJabatanIsGivenReplacedAndTaken(t *testing.T) {
	c := newCompany(t)
	sari := companyActor(t, c.kit, c.id, permission.AccountRead)
	budi, staff, lead := c.kit.NewAccount(t), c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id, permission.AccountRead)

	require.NoError(t, c.give(sari, budi, staff, ""))
	require.NoError(t, c.give(sari, budi, staff, ""), "the same one changes nothing")
	require.NoError(t, c.give(sari, budi, lead, ""))
	require.Equal(t, []uuid.UUID{lead}, c.heldBy(budi))
	require.NoError(t, c.take(sari, budi, ""))
	require.Empty(t, c.heldBy(budi))
	require.ErrorIs(t, c.take(sari, budi, ""), organization.ErrNoRole)

	require.Equal(t, []string{"organization.role_given", "organization.role_taken"}, c.kit.AuditActions(t, staff))
	require.Equal(t, []string{"organization.role_given", "organization.role_taken"}, c.kit.AuditActions(t, lead))
	require.Equal(t, 4, c.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE company_id = $1 AND details->>'account_id' = $2`, c.id, budi.String()))
}

// Who may give which right, for a Jabatan of a person in the Company mode (BR8, BR9, AB4).
func TestACompanyAdminGivesAndTakesOnlyAJabatanWithOwnRights(t *testing.T) {
	c := newCompany(t)
	sari := companyActor(t, c.kit, c.id, permission.AccountRead)
	weak, strong := c.kit.NewCompanyRole(t, c.id, permission.AccountRead), c.kit.NewCompanyRole(t, c.id, permission.AccountWrite)
	budi := c.kit.NewAccount(t)
	boss := hold(t, c.kit, c.id, strong)

	requireDenied(t, c.give(sari, budi, strong, ""))
	requireDenied(t, c.take(sari, boss, ""))
	requireDenied(t, c.give(sari, boss, weak, ""))
	requireDenied(t, c.give(sari, sari.AccountID, weak, ""))
	requireDenied(t, c.take(sari, sari.AccountID, ""))
	require.Empty(t, c.heldBy(budi))
	require.Equal(t, []uuid.UUID{strong}, c.heldBy(boss))
	require.Zero(t, c.kit.Count(t, `SELECT count(*) FROM audit_logs`))
	require.NoError(t, c.give(sari, budi, weak, ""))
}

// The same rule in the Group mode: one right for all, and a reason (BR18).
func TestAGroupAdminGivesAJabatanWithRightsOnlyWithTheRightToGive(t *testing.T) {
	c := newCompany(t)
	helper, rina := groupActor(t, c.kit, permission.AccountSetupWrite), groupActor(t, c.kit, permission.OrganizationSetupGrant)
	empty, strong := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id, permission.AccountWrite)
	budi := c.kit.NewAccount(t)

	require.NoError(t, c.give(helper, budi, empty, ""), "a Jabatan without rights passes for everybody")
	requireDenied(t, c.give(helper, budi, strong, organization.ReasonOther))
	require.ErrorIs(t, c.give(rina, budi, strong, ""), organization.ErrReasonRequired)
	require.ErrorIs(t, c.give(rina, budi, strong, "karena"), organization.ErrReasonRequired)
	require.Equal(t, []uuid.UUID{empty}, c.heldBy(budi))
	require.NoError(t, c.give(rina, budi, strong, organization.ReasonFirstSetup))
	requireDenied(t, c.take(helper, budi, organization.ReasonOther))
	require.ErrorIs(t, c.take(rina, budi, ""), organization.ErrReasonRequired)
	require.NoError(t, c.take(rina, budi, organization.ReasonDutyRemoved))
	requireDenied(t, c.give(rina, rina.AccountID, empty, organization.ReasonOther))

	require.Equal(t, 1, c.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.role_taken'
		AND entity_id = $1 AND details->>'reason' = 'duty_removed' AND company_id = $2`, strong, c.id))
	deactivate(t, c.kit, c.id)
	require.ErrorIs(t, c.give(rina, budi, empty, ""), organization.ErrCompanyNotFound)
}

// AB1
func TestAJabatanOfAnotherCompanyIsNotGiven(t *testing.T) {
	c := newCompany(t)
	ptB := c.kit.NewCompany(t)
	foreign, budi := c.kit.NewCompanyRole(t, ptB), c.kit.NewAccount(t)

	require.ErrorIs(t, c.give(companyActor(t, c.kit, c.id), budi, foreign, ""), organization.ErrRoleNotFound)
	require.ErrorIs(t, c.give(companyActor(t, c.kit, ptB), budi, foreign, ""), organization.ErrCompanyNotFound)
	require.Empty(t, c.heldBy(budi))
}

// The Jabatan gains a right that the giver does not hold while the give waits for it.
func TestAGiveThatWaitedReadsTheRightsOfTheJabatanAgain(t *testing.T) {
	c := newCompany(t)
	sari, budi, role := companyActor(t, c.kit, c.id), c.kit.NewAccount(t), c.kit.NewCompanyRole(t, c.id)
	holder, err := c.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM company_roles WHERE id = $1 FOR UPDATE`, role)
	require.NoError(t, err)

	given := make(chan error, 1)
	go func() { given <- c.give(sari, budi, role, "") }()
	c.kit.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `INSERT INTO company_role_keys (company_id, role_id, key) VALUES ($1, $2, 'account:write')`, c.id, role)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	requireDenied(t, <-given)
	require.Empty(t, c.heldBy(budi))
}

// A Jabatan is not deleted while somebody receives it, and never both.
func TestAGiveAndADeleteOfOneJabatanNeverBothWin(t *testing.T) {
	c := newCompany(t)
	sari := companyActor(t, c.kit, c.id)
	for range 10 {
		budi, role := c.kit.NewAccount(t), c.kit.NewCompanyRole(t, c.id)
		var given, deleted error
		var wg sync.WaitGroup
		wg.Go(func() { given = c.give(sari, budi, role, "") })
		wg.Go(func() { deleted = c.svc.DeleteCompanyRole(t.Context(), sari, c.id, role) })
		wg.Wait()

		if given == nil {
			require.ErrorIs(t, deleted, organization.ErrRoleInUse)
			continue
		}
		require.ErrorIs(t, given, organization.ErrRoleNotFound)
		require.NoError(t, deleted)
	}
}

func TestTenParallelGivesLeaveOneJabatan(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewAccount(t)
	roles := make([]uuid.UUID, 10)
	for i := range roles {
		roles[i] = c.kit.NewCompanyRole(t, c.id)
	}
	errs := make([]error, len(roles))
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = c.give(sari, budi, roles[i], "") })
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Len(t, c.heldBy(budi), 1)
	require.Equal(t, 10, c.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.role_given'`))
	require.Equal(t, 9, c.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.role_taken'`))
}
