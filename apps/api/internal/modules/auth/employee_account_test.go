package auth_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// employment runs the functions for the module employee as that module does: in its own transaction of the Company, after
// the lock of the system role.
type employment struct {
	app       *testkit.App
	rights    *organization.Service
	svc       *auth.Service
	companyID uuid.UUID
	caller    actor.Actor
}

func newEmployment(t *testing.T, a *testkit.App, companyID uuid.UUID) employment {
	t.Helper()
	rights := organization.New(organization.Deps{Pool: a.App})
	return employment{
		app: a, rights: rights, companyID: companyID, caller: actor.Actor{AccountID: a.NewAccount(t), CompanyID: companyID},
		svc: auth.New(auth.Deps{Pool: a.App, Organization: rights, EmployeeFacts: employee.FactsOf}),
	}
}

func (e employment) in(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return db.InCompany(ctx, e.app.App, e.companyID, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := e.rights.LockSystemRole(ctx, tx); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// open makes an Account for the Employee and binds it.
func (e employment) open(ctx context.Context, name string, employeeID uuid.UUID) (id uuid.UUID, err error) {
	err = e.in(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if id, err = e.svc.OpenEmployeeAccount(ctx, tx, e.caller, e.companyID, name); err != nil {
			return err
		}
		return e.svc.BindEmployee(ctx, tx, auth.EmployeeBinding{AccountID: id, CompanyID: e.companyID, EmployeeID: employeeID})
	})
	return id, err
}

func (e employment) planClose(ctx context.Context, accountID uuid.UUID, at time.Time) error {
	return e.in(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return e.svc.PlanAccountClose(ctx, tx, e.caller, accountID, at)
	})
}

// BR22, AC24
func TestANewEmployeeHasAnAccountWithoutAPassword(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e, budi := newEmployment(t, a, companyID), a.NewEmployee(t, companyID)

	id, err := e.open(t.Context(), "Budi Santoso", budi)

	require.NoError(t, err)
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM accounts a JOIN account_employees b ON b.account_id = a.id
		WHERE a.id = $1 AND a.display_name = 'Budi Santoso' AND a.password_hash IS NULL AND a.email IS NULL AND a.status = 'active'
			AND b.company_id = $2 AND b.employee_id = $3`, id, companyID, budi))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links`), "HR sends the link later")
	for _, password := range []string{"", goodPassword} {
		require.NotEqual(t, http.StatusOK, signIn(t, a, usernameOf(t, a, id), password).Status)
		require.NotEqual(t, http.StatusOK, post(t, a, hrSignInPath, signInBody(usernameOf(t, a, id), password)).Status)
	}
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'auth.account_added' AND entity_id = $1
		AND company_id = $2 AND account_id = $3`, id, companyID, e.caller.AccountID))
}

func TestAnAccountAndAnEmployeeAreBoundOnce(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e, budi, sari := newEmployment(t, a, companyID), a.NewEmployee(t, companyID), a.NewEmployee(t, companyID)
	id, err := e.open(t.Context(), "Budi Santoso", budi)
	require.NoError(t, err)

	_, err = e.open(t.Context(), "Budi Lain", budi)
	require.ErrorIs(t, err, auth.ErrEmployeeBound)
	require.Zero(t, a.Count(t, `SELECT count(*) FROM accounts WHERE display_name = 'Budi Lain'`), "all or nothing")
	err = e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error {
		return e.svc.BindEmployee(ctx, tx, auth.EmployeeBinding{AccountID: id, CompanyID: companyID, EmployeeID: sari})
	})
	require.ErrorIs(t, err, auth.ErrAccountBound)
}

// ADR 0031: the Jabatan for access in the Company ends before the person becomes an Employee there.
func TestAnAccountWithAnAccessJabatanIsNotBound(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e, budi, guest, other := newEmployment(t, a, companyID), a.NewEmployee(t, companyID), a.NewAccount(t), a.NewAccount(t)
	a.GiveCompanyRole(t, guest, companyID)
	a.GiveCompanyRole(t, other, a.NewCompany(t))
	bind := func(accountID uuid.UUID) error {
		return e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error {
			return e.svc.BindEmployee(ctx, tx, auth.EmployeeBinding{AccountID: accountID, CompanyID: companyID, EmployeeID: budi})
		})
	}

	require.ErrorIs(t, bind(guest), auth.ErrAccessRoleHeld)
	require.Zero(t, a.Count(t, `SELECT count(*) FROM account_employees`))
	require.NoError(t, bind(other), "access in another Company stays")
}

// Each add takes another username, also when they run at once.
func TestParallelNewEmployeesGetDifferentUsernames(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e := newEmployment(t, a, companyID)
	employees := make([]uuid.UUID, 10)
	for i := range employees {
		employees[i] = a.NewEmployee(t, companyID)
	}
	errs := make([]error, len(employees))
	var wg sync.WaitGroup
	for i := range employees {
		wg.Go(func() { _, errs[i] = e.open(t.Context(), "Budi Santoso", employees[i]) })
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, 10, a.Count(t, `SELECT count(DISTINCT username) FROM accounts WHERE display_name = 'Budi Santoso'`))
}

func TestTheAccountTakesTheNewNameOfItsEmployee(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e, budi, moved := newEmployment(t, a, companyID), a.NewEmployee(t, companyID), a.NewEmployee(t, companyID)
	id, err := e.open(t.Context(), "Budi", budi)
	require.NoError(t, err)
	rename := func(employeeID uuid.UUID, name string) error {
		return e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error {
			account, found, err := e.svc.LockEmployeeAccount(ctx, tx, companyID, employeeID)
			if err != nil || !found {
				return err
			}
			return e.svc.RenameEmployeeAccount(ctx, tx, e.caller, account, name)
		})
	}

	require.NoError(t, rename(budi, "Budi Baru"))
	require.NoError(t, rename(budi, "Budi Baru"), "no difference")
	require.NoError(t, rename(moved, "Siapa"), "an Employee without an Account")

	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM accounts WHERE id = $1 AND display_name = 'Budi Baru' AND version = 2`, id))
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'auth.account_changed' AND entity_id = $1
		AND changed = '{name}' AND company_id = $2`, id, companyID))
	var found map[uuid.UUID]auth.EmployeeAccount
	require.NoError(t, e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) (err error) {
		found, err = e.svc.EmployeeAccounts(ctx, tx, companyID, []uuid.UUID{budi, moved})
		return err
	}))
	require.Equal(t, map[uuid.UUID]auth.EmployeeAccount{budi: {ID: id, Username: usernameOf(t, a, id), AccessState: "no_password"}}, found)
}

// BR23, AC25: each way into both apps, one minute before and after the end. The job that closes the Account did not run.
func TestBothAppsCloseAfterTheLastDay(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	e := newEmployment(t, a, p.companyID)
	factor := enroll(t, a, p)
	phone, desk := appSession(t, a, p), factor.session.Token
	status := func(path, token string) int {
		return a.Do(t, testkit.Request{Method: http.MethodGet, Path: path, Token: token}).Status
	}

	require.NoError(t, e.planClose(t.Context(), p.accountID, time.Now().Add(time.Minute)))
	require.Equal(t, http.StatusOK, status(mySessionPath, phone))
	require.Equal(t, http.StatusOK, status(hrSessionPath, desk))
	requireSignedIn(t, signIn(t, a, p.username, goodPassword))
	waiting := startHR(t, a, p)
	link := requireIssued(t, companyHR(t, a, p.companyID).issue(t, a, p.accountID)).Token

	run(t, a.DB, `UPDATE accounts SET closes_at = now() - interval '1 minute' WHERE id = $1`, p.accountID)
	require.Equal(t, "active", statusOf(t, a, p.accountID), "no job ran")
	require.Equal(t, http.StatusUnauthorized, status(mySessionPath, phone))
	require.Equal(t, http.StatusUnauthorized, status(hrSessionPath, desk))
	requireRefused(t, signIn(t, a, p.username, goodPassword))
	requireRefused(t, post(t, a, hrSignInPath, signInBody(p.username, goodPassword)))
	requireRefused(t, post(t, a, codePath, codeBody(waiting.Challenge, codeNow(t, factor.secret))))
	res := post(t, a, redeemPath, map[string]any{"token": link, "password": "Sandi baru yang panjang 7"})
	testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	before := a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_out'`)
	a.Do(t, testkit.Request{Method: http.MethodPost, Path: signOutPath, Token: phone})
	require.Equal(t, before, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_out'`), "a dead session ends nothing")

	// The lists and the page show what the person meets.
	group := groupActor(t, a)
	page, err := e.svc.AccessState(t.Context(), group, p.accountID)
	require.NoError(t, err)
	require.Equal(t, "closed", page.State)
	for access, want := range map[string]int{"closed": 1, "active": 0} {
		found, err := e.svc.SearchGroupAccounts(t.Context(), auth.GroupAccountSearch{AccountSearch: auth.AccountSearch{
			AccountFilter: auth.AccountFilter{Q: p.username, Access: access}, Page: 1, Limit: 20,
		}})
		require.NoError(t, err)
		require.Equal(t, want, found.Total, access)
	}
}

// BR23: "Tutup sekarang" ends the next request, and the job does the same for a planned end.
func TestCloseNowEndsTheNextRequest(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	e := newEmployment(t, a, p.companyID)
	phone := appSession(t, a, p)
	closeNow := func() error {
		return e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error { return e.svc.CloseAccount(ctx, tx, e.caller, p.accountID) })
	}
	// A planned end that has passed is no closed Account yet: the sessions and the link still wait for their end.
	require.NoError(t, e.planClose(t.Context(), p.accountID, time.Now().Add(-time.Minute)))

	require.NoError(t, closeNow())

	requireEnded(t, a, mySessionPath, phone)
	require.Equal(t, "closed", statusOf(t, a, p.accountID))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM sessions WHERE account_id = $1 AND revoked_at IS NULL`, p.accountID))
	require.NoError(t, closeNow())
	require.Equal(t, 1, auditCount(t, a, "auth.account_closed"))
}

// BR28 of auth: a holder whose Account closes soon is no holder who stays.
func TestAPlannedCloseKeepsALastingHolderOfTheSystemRole(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	e := newEmployment(t, a, companyID)
	first, second := a.System(t).AccountID, a.System(t).AccountID
	soon := time.Now().Add(time.Hour)

	require.NoError(t, e.planClose(t.Context(), first, soon))
	requireInvalidState(t, e.planClose(t.Context(), second, soon))
	requireInvalidState(t, e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error { return e.svc.CloseAccount(ctx, tx, e.caller, second) }))
	require.NoError(t, e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error { return e.svc.CancelAccountClose(ctx, tx, e.caller, first) }))
	require.NoError(t, e.planClose(t.Context(), second, soon))
}

// T07: two holders, ten planned closes, and one holder stays.
func TestParallelPlannedClosesLeaveOneHolder(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	e := newEmployment(t, a, a.NewCompany(t))
	holders := []uuid.UUID{a.System(t).AccountID, a.System(t).AccountID}
	soon := time.Now().Add(time.Hour)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() { _ = e.planClose(t.Context(), holders[i%2], soon) }) // the refusals are the point
	}
	wg.Wait()

	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM accounts WHERE closes_at IS NOT NULL`))
}

func TestAPlannedCloseIsTakenBack(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	e := newEmployment(t, a, p.companyID)
	phone := appSession(t, a, p)
	take := func() error {
		return e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error {
			return e.svc.CancelAccountClose(ctx, tx, e.caller, p.accountID)
		})
	}
	require.NoError(t, e.planClose(t.Context(), p.accountID, time.Now().Add(time.Hour)))

	require.NoError(t, take())
	require.NoError(t, take(), "nothing is planned")

	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM accounts WHERE id = $1 AND closes_at IS NULL AND status = 'active'`, p.accountID))
	require.Equal(t, http.StatusOK, a.Do(t, testkit.Request{Method: http.MethodGet, Path: mySessionPath, Token: phone}).Status)
	require.Equal(t, []string{"auth.account_close_planned", "auth.account_close_cancelled"}, a.AuditActions(t, p.accountID))

	// An end that has passed is no plan: only a return opens the Account again.
	require.NoError(t, e.planClose(t.Context(), p.accountID, time.Now().Add(-time.Minute)))
	requireInvalidState(t, take())
}

// flow.md of employee, take back a person: the Account opens without the old password, and nothing old opens it.
func TestAReopenedAccountNeedsANewLink(t *testing.T) {
	parallel(t)
	for name, closed := range map[string]bool{"closed by the job": true, "the job did not run yet": false} {
		t.Run(name, func(t *testing.T) {
			a := testkit.NewApp(t)
			p := newPerson(t, a)
			e := newEmployment(t, a, p.companyID)
			phone := appSession(t, a, p)
			require.NoError(t, e.planClose(t.Context(), p.accountID, time.Now().Add(-time.Minute)))
			if closed {
				require.NoError(t, e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error { return e.svc.CloseAccount(ctx, tx, e.caller, p.accountID) }))
			}
			reopen := func() error {
				return e.in(t.Context(), func(ctx context.Context, tx pgx.Tx) error { return e.svc.ReopenAccount(ctx, tx, e.caller, p.accountID) })
			}

			require.NoError(t, reopen())

			require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM accounts WHERE id = $1 AND status = 'active' AND closes_at IS NULL
				AND password_hash IS NULL`, p.accountID))
			requireEnded(t, a, mySessionPath, phone)
			requireRefused(t, signIn(t, a, p.username, goodPassword))
			requireInvalidState(t, reopen())
			require.Equal(t, 1, auditCount(t, a, "auth.account_reopened"))
		})
	}
}

// The period decides whether the employee app is open. Before the first day it is closed (README of employee).
func TestTheEmployeeAppFollowsThePeriod(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	phone := appSession(t, a, p)
	status := func() int {
		return a.Do(t, testkit.Request{Method: http.MethodGet, Path: mySessionPath, Token: phone}).Status
	}
	for _, step := range []struct {
		change string
		status int
	}{
		{`starts_at = now() + interval '1 minute'`, http.StatusUnauthorized},
		{`starts_at = now() - interval '1 minute'`, http.StatusOK},
		{`last_day = '2040-01-31', end_reason = 'resigned', ends_at = now() + interval '1 minute'`, http.StatusOK},
		{`ends_at = now() - interval '1 minute'`, http.StatusUnauthorized},
	} {
		run(t, a.DB, `UPDATE employee_periods SET `+step.change+` WHERE employee_id = $1`, p.employeeID)
		require.Equal(t, step.status, status(), step.change)
	}
	requireRefused(t, signIn(t, a, p.username, goodPassword))
}

// BR19 of employee: HR of a Company issues no link that would open more rights on a later day.
func TestALinkCountsTheLaterJabatanOfTheTarget(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	requireIssued(t, hr.issue(t, a, p.accountID))
	later := a.NewEmployeeRole(t, p.companyID, p.employeeID, a.NewCompanyRole(t, p.companyID, "organization:grant"))
	run(t, a.DB, `UPDATE employee_roles SET starts_at = now() + interval '30 days' WHERE id = $1`, later)

	res := hr.issue(t, a, p.accountID)

	testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
}
