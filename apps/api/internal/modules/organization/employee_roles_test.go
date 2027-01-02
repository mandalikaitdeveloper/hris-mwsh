package organization_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/localtime"
	"hris/api/internal/platform/permission"
)

func day(t *testing.T, text string) localtime.Date {
	t.Helper()
	parsed, err := localtime.Parse(text)
	require.NoError(t, err)
	return parsed
}

func zoneOf(t *testing.T, name string) *time.Location {
	t.Helper()
	zone, err := localtime.LoadZone(name)
	require.NoError(t, err)
	return zone
}

// onEmployee runs a change as the module employee does: the structure of the Company, then the row of the Employee.
func (c company) onEmployee(employeeID uuid.UUID, fn work) error {
	c.t.Helper()
	return db.InCompany(c.t.Context(), c.kit.App, c.id, func(ctx context.Context, tx pgx.Tx) error {
		if err := c.svc.LockStructure(ctx, tx, c.id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM employees WHERE id = $1 FOR UPDATE`, employeeID); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// giveFrom gives a Jabatan from a day in the zone WIB.
func (c company) giveFrom(who actor.Actor, employeeID, roleID uuid.UUID, from string) error {
	c.t.Helper()
	in := organization.EmployeeRoleGrant{
		CompanyID: c.id, EmployeeID: employeeID, RoleID: roleID, From: day(c.t, from), Zone: zoneOf(c.t, "Asia/Jakarta"),
		Reason: organization.ReasonFirstSetup,
	}
	return c.onEmployee(employeeID, func(ctx context.Context, tx pgx.Tx) error { return c.svc.GiveEmployeeRole(ctx, tx, who, in) })
}

func (c company) correct(who actor.Actor, in organization.EmployeeRoleCorrection) error {
	c.t.Helper()
	in.CompanyID, in.Zone = c.id, zoneOf(c.t, "Asia/Jakarta")
	return c.onEmployee(in.EmployeeID, func(ctx context.Context, tx pgx.Tx) error { return c.svc.CorrectEmployeeRole(ctx, tx, who, in) })
}

func (c company) takeBack(who actor.Actor, employeeID, assignmentID uuid.UUID) error {
	c.t.Helper()
	in := organization.EmployeeRoleRemoval{CompanyID: c.id, EmployeeID: employeeID, AssignmentID: assignmentID}
	return c.onEmployee(employeeID, func(ctx context.Context, tx pgx.Tx) error { return c.svc.TakeBackEmployeeRole(ctx, tx, who, in) })
}

func (c company) rolesOf(employeeID uuid.UUID) (rows []organization.EmployeeRole) {
	c.t.Helper()
	require.NoError(c.t, db.InCompany(c.t.Context(), c.kit.App, c.id, func(ctx context.Context, tx pgx.Tx) error {
		found, err := c.svc.EmployeeRolesOf(ctx, tx, c.id, []uuid.UUID{employeeID})
		rows = found[employeeID]
		return err
	}))
	return rows
}

// span is a row in a short form. An open row has no To.
type span struct {
	role     uuid.UUID
	from, to string
}

func (c company) spansOf(employeeID uuid.UUID) []span {
	c.t.Helper()
	var spans []span
	for _, row := range c.rolesOf(employeeID) {
		one := span{role: row.RoleID, from: row.From.String()}
		if row.To != nil {
			one.to = row.To.String()
			require.NotNil(c.t, row.EndsAt)
		}
		spans = append(spans, one)
	}
	return spans
}

// BR16, AC18: a new row ends the one before, also between two rows, and the history keeps each one.
func TestALaterJabatanEndsTheOneBeforeOnItsFirstDay(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead, boss := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)

	require.NoError(t, c.giveFrom(sari, budi, staff, "2027-01-04"))
	require.NoError(t, c.giveFrom(sari, budi, boss, "2027-06-01"))
	require.NoError(t, c.giveFrom(sari, budi, lead, "2027-02-01"))

	require.Equal(t, []span{
		{staff, "2027-01-04", "2027-02-01"}, {lead, "2027-02-01", "2027-06-01"}, {boss, "2027-06-01", ""},
	}, c.spansOf(budi))
	rows := c.rolesOf(budi)
	for i := range rows[1:] {
		require.True(t, rows[i].EndsAt.Equal(rows[i+1].StartsAt), "no instant without a Jabatan, and none with two")
	}
	require.True(t, rows[1].StartsAt.Equal(time.Date(2027, 1, 31, 17, 0, 0, 0, time.UTC)), "the day starts in WIB")
	require.True(t, strings.HasPrefix(rows[0].Name, "Divisi "))
	require.Equal(t, 1, c.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'organization.role_given' AND entity_id = $1
		AND company_id = $2 AND details->>'employee_id' = $3 AND details->>'valid_from' = '2027-02-01'`, lead, c.id, budi.String()))
	require.Equal(t, []string{"organization.role_given", "organization.role_taken", "organization.role_taken"}, c.kit.AuditActions(t, staff))
}

func TestAJabatanWithTheSameFirstDayOrTheSameRoleAddsNoRow(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	require.NoError(t, c.giveFrom(sari, budi, staff, "2027-01-04"))

	require.ErrorIs(t, c.giveFrom(sari, budi, lead, "2027-01-04"), organization.ErrRoleDayTaken)
	require.NoError(t, c.giveFrom(sari, budi, staff, "2027-02-01"), "the same one changes nothing")
	require.ErrorIs(t, c.giveFrom(sari, budi, c.kit.NewCompanyRole(t, c.kit.NewCompany(t)), "2027-02-01"), organization.ErrRoleNotFound)

	require.Equal(t, []span{{staff, "2027-01-04", ""}}, c.spansOf(budi))
	require.Equal(t, 1, c.kit.Count(t, `SELECT count(*) FROM audit_logs`))
}

// BR19, AC21, AB8: the rights of both rows count, and the rule of the Group mode is the one of every give.
func TestHRGivesOnlyAJabatanWithinTheOwnRights(t *testing.T) {
	c := newCompany(t)
	sari := companyActor(t, c.kit, c.id, permission.AccountRead)
	helper, rina := groupActor(t, c.kit, permission.AccountSetupWrite), groupActor(t, c.kit, permission.OrganizationSetupGrant)
	weak, strong := c.kit.NewCompanyRole(t, c.id, permission.AccountRead), c.kit.NewCompanyRole(t, c.id, permission.AccountWrite)
	budi, chief := c.kit.NewEmployee(t, c.id), c.kit.NewEmployee(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, chief, strong)

	requireDenied(t, c.giveFrom(sari, budi, strong, "2030-01-01"))
	requireDenied(t, c.giveFrom(helper, budi, strong, "2030-01-01"))
	requireDenied(t, c.giveFrom(sari, chief, weak, "2030-01-01"))
	require.Empty(t, c.spansOf(budi))
	require.Zero(t, c.kit.Count(t, `SELECT count(*) FROM audit_logs`))
	require.NoError(t, c.giveFrom(sari, budi, weak, "2030-01-01"))
	require.NoError(t, c.giveFrom(rina, budi, strong, "2030-02-01"))

	later := c.rolesOf(budi)[1].ID
	requireDenied(t, c.correct(sari, organization.EmployeeRoleCorrection{EmployeeID: budi, AssignmentID: later, RoleID: weak, From: day(t, "2030-02-01")}))
	requireDenied(t, c.takeBack(sari, budi, later))
	err := c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error {
		return c.svc.GiveEmployeeRole(ctx, tx, rina, organization.EmployeeRoleGrant{
			CompanyID: c.id, EmployeeID: budi, RoleID: weak, From: day(t, "2030-03-01"), Zone: time.UTC,
		})
	})
	require.ErrorIs(t, err, organization.ErrReasonRequired)
}

// BR19, AB7: nobody changes the own Jabatan, and nobody raises the rights of one that the person gets later.
func TestNobodyRaisesAnOwnLaterJabatan(t *testing.T) {
	c := newCompany(t)
	account, sari := c.kit.NewAccount(t), c.kit.NewEmployee(t, c.id)
	c.kit.BindEmployee(t, account, c.id, sari)
	now := c.kit.NewCompanyRole(t, c.id, permission.OrganizationRead, permission.OrganizationGrant)
	later, free := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	held := c.kit.NewEmployeeRole(t, c.id, sari, now)
	self := actor.Actor{AccountID: account, CompanyID: c.id, Audience: actor.AudienceHR}.WithKeys(permission.OrganizationGrant)
	require.NoError(t, c.giveFrom(groupActor(t, c.kit, permission.OrganizationSetupGrant), sari, later, "2040-01-01"))
	keys := organization.RoleKeysInput{Keys: []string{string(permission.OrganizationRead)}, Reason: organization.ReasonOther, Version: 1}
	set := func(roleID uuid.UUID) error {
		_, err := c.svc.SetCompanyRoleKeys(t.Context(), self, c.id, roleID, keys)
		return err
	}

	requireDenied(t, set(now))
	requireDenied(t, set(later))
	require.NoError(t, set(free), "a Jabatan of nobody")
	requireDenied(t, c.giveFrom(self, sari, free, "2041-01-01"))
	requireDenied(t, c.correct(self, organization.EmployeeRoleCorrection{EmployeeID: sari, AssignmentID: held, RoleID: free, From: day(t, "2020-01-01")}))
	requireDenied(t, c.takeBack(self, sari, c.rolesOf(sari)[1].ID))
	page, err := c.svc.CompanyRole(t.Context(), self, c.id, later)
	require.NoError(t, err)
	require.True(t, page.IsOwn)
}

func TestACorrectionMovesTheBorderAndTheJabatan(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead, boss := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	require.NoError(t, c.giveFrom(sari, budi, staff, "2027-01-04"))
	require.NoError(t, c.giveFrom(sari, budi, lead, "2027-03-01"))
	require.NoError(t, c.giveFrom(sari, budi, boss, "2027-06-01"))
	rows := c.rolesOf(budi)
	fix := func(row int, role uuid.UUID, from string) error {
		return c.correct(sari, organization.EmployeeRoleCorrection{EmployeeID: budi, AssignmentID: rows[row].ID, RoleID: role, From: day(t, from)})
	}

	require.NoError(t, fix(1, lead, "2027-02-01"), "earlier")
	require.Equal(t, []span{{staff, "2027-01-04", "2027-02-01"}, {lead, "2027-02-01", "2027-06-01"}, {boss, "2027-06-01", ""}}, c.spansOf(budi))
	require.NoError(t, fix(1, boss, "2027-04-01"), "later, with another Jabatan")
	require.Equal(t, []span{{staff, "2027-01-04", "2027-04-01"}, {boss, "2027-04-01", "2027-06-01"}, {boss, "2027-06-01", ""}}, c.spansOf(budi))
	require.NoError(t, fix(0, lead, "2027-01-04"), "the first row can get another Jabatan")
	before := c.kit.Count(t, `SELECT count(*) FROM audit_logs`)
	require.NoError(t, fix(0, lead, "2027-01-04"), "no difference")
	require.Equal(t, before, c.kit.Count(t, `SELECT count(*) FROM audit_logs`))

	require.ErrorIs(t, fix(0, lead, "2027-02-01"), organization.ErrFirstRole, "a gap at the start of the employment")
	require.ErrorIs(t, fix(1, boss, "2027-01-04"), organization.ErrRoleDayTaken)
	require.ErrorIs(t, fix(1, boss, "2026-12-01"), organization.ErrRoleDayTaken)
	require.ErrorIs(t, fix(1, boss, "2027-06-01"), organization.ErrRoleDayTaken)
	rows[1].ID = uuid.NewV7()
	require.ErrorIs(t, fix(1, boss, "2027-04-01"), organization.ErrEmployeeRoleNotFound)
}

func TestOnlyAJabatanThatHasNotStartedIsTakenBack(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead, boss := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, budi, staff)
	require.NoError(t, c.giveFrom(sari, budi, lead, "2040-01-01"))
	require.NoError(t, c.giveFrom(sari, budi, boss, "2041-01-01"))
	rows := c.rolesOf(budi)

	require.NoError(t, c.takeBack(sari, budi, rows[1].ID))
	require.Equal(t, []span{{staff, "2020-01-01", "2041-01-01"}, {boss, "2041-01-01", ""}}, c.spansOf(budi))
	require.NoError(t, c.takeBack(sari, budi, rows[2].ID))
	require.Equal(t, []span{{staff, "2020-01-01", ""}}, c.spansOf(budi))
	require.ErrorIs(t, c.takeBack(sari, budi, rows[0].ID), organization.ErrRoleStarted)

	newcomer := c.kit.NewEmployee(t, c.id)
	require.NoError(t, c.giveFrom(sari, newcomer, staff, "2040-01-01"))
	require.ErrorIs(t, c.takeBack(sari, newcomer, c.rolesOf(newcomer)[0].ID), organization.ErrFirstRole)
	require.ErrorIs(t, c.takeBack(sari, newcomer, rows[0].ID), organization.ErrEmployeeRoleNotFound, "a row of a colleague")
}

// BR23: the open Jabatan ends on the last day, later ones go, and a taken back end opens only the cut row.
func TestTheEndOfAnEmploymentEndsTheJabatanAndCanBeTakenBack(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, budi, staff)
	require.NoError(t, c.giveFrom(sari, budi, lead, "2040-02-01"))
	last := day(t, "2040-01-15")
	endsAt := last.AddDays(1).Start(zoneOf(t, "Asia/Jakarta"))
	end := organization.EmployeeRolesEnd{CompanyID: c.id, EmployeeID: budi, LastDay: last, EndsAt: endsAt}

	require.NoError(t, c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error { return c.svc.EndEmployeeRoles(ctx, tx, sari, end) }))
	require.Equal(t, []span{{staff, "2020-01-01", "2040-01-16"}}, c.spansOf(budi))
	require.True(t, c.rolesOf(budi)[0].EndsAt.Equal(endsAt))
	require.Equal(t, []string{"organization.role_given", "organization.role_taken"}, c.kit.AuditActions(t, lead))

	reopen := func(last string) error {
		in := organization.EmployeeRolesReopening{CompanyID: c.id, EmployeeID: budi, LastDay: day(t, last)}
		return c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error { return c.svc.ReopenEmployeeRoles(ctx, tx, sari, in) })
	}
	require.ErrorIs(t, reopen("2040-01-14"), organization.ErrEmployeeRoleNotFound)
	require.NoError(t, reopen("2040-01-15"))
	require.Equal(t, []span{{staff, "2020-01-01", ""}}, c.spansOf(budi))

	// "Tutup sekarang": the instant is now, so the rights end at once.
	end.EndsAt = time.Now()
	require.NoError(t, c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error { return c.svc.EndEmployeeRoles(ctx, tx, sari, end) }))
	require.Equal(t, 0, c.peopleWith(staff))
}

func (c company) peopleWith(roleID uuid.UUID) int {
	c.t.Helper()
	page, err := c.svc.CompanyRole(c.t.Context(), companyActor(c.t, c.kit, c.id), c.id, roleID)
	require.NoError(c.t, err)
	return page.PeopleCount
}

// data.md, Dates and instants: a new main Location moves each instant that has not passed, and no other.
func TestANewZoneMovesOnlyTheInstantsToCome(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	staff, lead := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, budi, staff)
	require.NoError(t, c.giveFrom(sari, budi, lead, "2040-02-01"))
	last, east := day(t, "2040-03-31"), zoneOf(t, "Asia/Jayapura")
	require.NoError(t, c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error {
		return c.svc.EndEmployeeRoles(ctx, tx, sari, organization.EmployeeRolesEnd{
			CompanyID: c.id, EmployeeID: budi, LastDay: last, EndsAt: last.AddDays(1).Start(zoneOf(t, "Asia/Jakarta")),
		})
	}))
	before := c.rolesOf(budi)

	require.NoError(t, c.onEmployee(budi, func(ctx context.Context, tx pgx.Tx) error {
		return c.svc.MoveEmployeeRoleZones(ctx, tx, organization.EmployeeRoleZones{
			CompanyID: c.id, EmployeeID: budi, On: func(localtime.Date) *time.Location { return east },
		})
	}))

	rows := c.rolesOf(budi)
	require.True(t, rows[0].StartsAt.Equal(before[0].StartsAt), "a passed instant stays")
	require.True(t, rows[1].StartsAt.Equal(day(t, "2040-02-01").Start(east)))
	require.True(t, rows[0].EndsAt.Equal(rows[1].StartsAt))
	require.True(t, rows[1].EndsAt.Equal(last.AddDays(1).Start(east)))
}

// T07: the lock of the Employee puts the gives in order, so no day is free and none has two.
func TestTenParallelDatedGivesLeaveNoGap(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	require.NoError(t, c.giveFrom(sari, budi, c.kit.NewCompanyRole(t, c.id), "2027-01-04"))
	roles := make([]uuid.UUID, 10)
	for i := range roles {
		roles[i] = c.kit.NewCompanyRole(t, c.id)
	}
	errs := make([]error, len(roles))
	var wg sync.WaitGroup
	for i := range roles {
		wg.Go(func() { errs[i] = c.giveFrom(sari, budi, roles[i], day(t, "2027-02-01").AddDays(i/2).String()) })
	}
	wg.Wait()

	won := 0
	for _, err := range errs {
		if err == nil {
			won++
			continue
		}
		require.ErrorIs(t, err, organization.ErrRoleDayTaken)
	}
	require.Equal(t, 5, won, "two calls per day, one wins")
	spans := c.spansOf(budi)
	require.Len(t, spans, 6)
	for i := range spans[1:] {
		require.Equal(t, spans[i].to, spans[i+1].from)
	}
	require.Empty(t, spans[5].to)
}

// BR15: a holder now, later, or before keeps a Jabatan alive, and only the first two count as people.
func TestAJabatanWithADatedHolderIsNotDeleted(t *testing.T) {
	c := newCompany(t)
	sari, budi := companyActor(t, c.kit, c.id), c.kit.NewEmployee(t, c.id)
	before, now, later := c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id), c.kit.NewCompanyRole(t, c.id)
	c.kit.NewEmployeeRole(t, c.id, budi, before)
	require.NoError(t, c.giveFrom(sari, budi, now, "2021-01-01"))
	require.NoError(t, c.giveFrom(sari, budi, later, "2040-01-01"))
	require.NoError(t, c.giveFrom(sari, budi, now, "2041-01-01"), "the same person twice")

	for role, people := range map[uuid.UUID]int{before: 0, now: 1, later: 1} {
		require.Equal(t, people, c.peopleWith(role))
		require.ErrorIs(t, c.svc.DeleteCompanyRole(t.Context(), sari, c.id, role), organization.ErrRoleInHistory)
	}
	tree, err := c.svc.Structure(t.Context(), sari, c.id)
	require.NoError(t, err)
	for _, role := range tree.Roles {
		if role.ID == now {
			require.Equal(t, 1, role.PeopleCount)
		}
	}
}

// flow.md, Rights by date: one Account has at most one of both kinds in a Company.
func TestAnEmployeeWithAJabatanGetsNoAccessJabatanInTheSameCompany(t *testing.T) {
	c := newCompany(t)
	sari, account, budi := companyActor(t, c.kit, c.id), c.kit.NewAccount(t), c.kit.NewEmployee(t, c.id)
	c.kit.BindEmployee(t, account, c.id, budi)
	role := c.kit.NewCompanyRole(t, c.id)
	require.NoError(t, c.giveFrom(sari, budi, role, "2040-01-01"))

	require.ErrorIs(t, c.give(sari, account, role, ""), organization.ErrRoleOfEmployee)
	require.Empty(t, c.heldBy(account))
}

// The other order: the Jabatan for access came first. It ends with the first dated one, so no right of it stays, and the
// caller must be able to take it.
func TestADatedJabatanEndsTheAccessJabatanOfTheSameCompany(t *testing.T) {
	c := newCompany(t)
	weak, strong := companyActor(t, c.kit, c.id), companyActor(t, c.kit, c.id, permission.AccountWrite)
	account, budi := c.kit.NewAccount(t), c.kit.NewEmployee(t, c.id)
	c.kit.GiveCompanyRole(t, account, c.id, permission.AccountWrite)
	elsewhere := c.kit.NewCompany(t)
	c.kit.GiveCompanyRole(t, account, elsewhere, permission.AccountRead)
	c.kit.BindEmployee(t, account, c.id, budi)
	access, role := c.heldBy(account)[0], c.kit.NewCompanyRole(t, c.id)

	requireDenied(t, c.giveFrom(weak, budi, role, "2021-01-01"))
	require.Equal(t, []uuid.UUID{access}, c.heldBy(account))
	require.NoError(t, c.giveFrom(strong, budi, role, "2021-01-01"))

	require.Empty(t, c.heldBy(account))
	require.Equal(t, []string{"organization.role_taken"}, c.kit.AuditActions(t, access))
	asAccount(t, c.kit, account, func(ctx context.Context, tx pgx.Tx) error {
		keys, err := c.svc.KeysPerCompany(ctx, tx, account)
		require.Equal(t, map[uuid.UUID][]permission.Key{elsewhere: {permission.AccountRead}}, keys)
		return err
	})
}

// S09: the filter and the policy each hide the rows of another Company.
func TestTheDatedJabatanOfAnotherCompanyIsHidden(t *testing.T) {
	c := newCompany(t)
	ptB := c.kit.NewCompany(t)
	foreign := c.kit.NewEmployee(t, ptB)
	c.kit.NewEmployeeRole(t, ptB, foreign, c.kit.NewCompanyRole(t, ptB))
	for _, pair := range [][2]uuid.UUID{{ptB, c.id}, {c.id, ptB}} {
		require.NoError(t, db.InCompany(t.Context(), c.kit.App, pair[0], func(ctx context.Context, tx pgx.Tx) error {
			found, err := c.svc.EmployeeRolesOf(ctx, tx, pair[1], []uuid.UUID{foreign})
			require.Empty(t, found)
			return err
		}))
	}
	require.ErrorIs(t, c.takeBack(companyActor(t, c.kit, c.id), foreign, uuid.NewV7()), organization.ErrEmployeeRoleNotFound)
}
