package auth_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// AC21, BR12, BR15: the answer of the issue is the only place that holds the token.
func TestAnIssuedLinkShowsItsTokenOnce(t *testing.T) {
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	employeeID := a.NewEmployee(t, companyID)
	run(t, a.DB, `UPDATE employees SET phone = '6281234567890' WHERE id = $1`, employeeID)
	target := a.NewAccount(t)
	run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		target, companyID, employeeID)
	hr := companyHR(t, a, companyID)

	before := requireState(t, hr.state(t, a, target))
	require.Equal(t, accessState{State: "no_password"}, before)

	link := requireIssued(t, hr.issue(t, a, target))
	require.Equal(t, "activate", link.Purpose)
	require.WithinDuration(t, time.Now().Add(24*time.Hour), link.ExpiresAt, time.Minute)
	require.NotNil(t, link.Phone)
	require.Equal(t, "6281234567890", *link.Phone)

	res := hr.state(t, a, target)
	after := requireState(t, res)
	require.Equal(t, "no_password", after.State)
	require.NotNil(t, after.LinkPurpose)
	require.Equal(t, "activate", *after.LinkPurpose)
	require.NotNil(t, after.LinkExpiresAt)
	require.True(t, link.ExpiresAt.Equal(*after.LinkExpiresAt))
	require.NotContains(t, string(res.Body), link.Token)
	require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links WHERE token_hash = convert_to($1, 'UTF8')`, link.Token))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN access_links k ON k.id = l.entity_id
		WHERE l.action = 'auth.link_issued' AND l.account_id = $1 AND l.company_id = $2
		  AND l.details = jsonb_build_object('account_id', $3::uuid, 'purpose', 'activate')`,
		hr.session.AccountID, companyID, target))
}

func TestAnAccountWithAPasswordGetsAResetLinkOfOneHour(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	require.Equal(t, accessState{State: "active"}, requireState(t, hr.state(t, a, p.accountID)))

	link := requireIssued(t, hr.issue(t, a, p.accountID))

	require.Equal(t, "reset", link.Purpose)
	require.WithinDuration(t, time.Now().Add(time.Hour), link.ExpiresAt, time.Minute)
	require.Nil(t, link.Phone)
}

// AC19, BR13: a new link voids each earlier one, an expired one too.
func TestANewLinkVoidsTheEarlierOne(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	first := requireIssued(t, hr.issue(t, a, p.accountID))

	second := requireIssued(t, hr.issue(t, a, p.accountID))

	testkit.RequireError(t, redeem(t, a, first.Token, newPassword), http.StatusNotFound, apierror.CodeNotFound)
	expireLink(t, a, p.accountID, "-1 minute")
	require.Equal(t, accessState{State: "active"}, requireState(t, hr.state(t, a, p.accountID)), "an expired link is not open")
	third := requireIssued(t, hr.issue(t, a, p.accountID))
	require.NotEqual(t, second.Token, third.Token)
	require.Equal(t, 1, openLinks(t, a, p.accountID))
	requireDone(t, redeem(t, a, third.Token, newPassword))
}

func TestVoidEndsTheOpenLink(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	link := requireIssued(t, hr.issue(t, a, p.accountID))

	requireDone(t, hr.void(t, a, p.accountID))

	require.Zero(t, openLinks(t, a, p.accountID))
	require.Equal(t, accessState{State: "active"}, requireState(t, hr.state(t, a, p.accountID)))
	testkit.RequireError(t, redeem(t, a, link.Token, newPassword), http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, 1, auditCount(t, a, "auth.link_voided"))
	testkit.RequireError(t, hr.void(t, a, p.accountID), http.StatusConflict, apierror.CodeInvalidState)
	requireIssued(t, hr.issue(t, a, p.accountID))
	expireLink(t, a, p.accountID, "-1 minute")
	testkit.RequireError(t, hr.void(t, a, p.accountID), http.StatusConflict, apierror.CodeInvalidState)
	require.Equal(t, 1, auditCount(t, a, "auth.link_voided"))
}

func TestAClosedAccountGetsNoLink(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	closeAccount(t, a, p.accountID)

	require.Equal(t, accessState{State: "closed"}, requireState(t, hr.state(t, a, p.accountID)))
	testkit.RequireError(t, hr.issue(t, a, p.accountID), http.StatusConflict, apierror.CodeInvalidState)
	testkit.RequireError(t, hr.void(t, a, p.accountID), http.StatusConflict, apierror.CodeInvalidState)
	require.Zero(t, openLinks(t, a, p.accountID))
}

func TestHREndsEverySessionOfAPerson(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	sessionsAndDevice(t, a, p.accountID)

	requireDone(t, hr.end(t, a, p.accountID))

	require.Zero(t, liveSessions(t, a, p.accountID))
	require.Zero(t, devicesOf(t, a, p.accountID))
	require.Zero(t, challengesOf(t, a, p.accountID))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs
		WHERE action = 'auth.sessions_ended' AND entity_id = $1 AND account_id = $2 AND company_id = $3
		  AND details = '{"sessions": 2, "devices": 1}'`, p.accountID, hr.session.AccountID, p.companyID))
	requireDone(t, hr.end(t, a, p.accountID))
}

// AB4, S14: the own Account is closed to each of the three changes, on both routes.
func TestNobodyChangesTheAccessOfTheOwnAccount(t *testing.T) {
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)

	for route, actor := range map[string]caller{"company": companyHR(t, a, companyID), "group": groupHR(t, a)} {
		for name, change := range actor.changes() {
			t.Run(route+" "+name, func(t *testing.T) {
				testkit.RequireError(t, change(t, a, actor.session.AccountID), http.StatusForbidden, apierror.CodePermissionDenied)
			})
		}
	}
}

// AB4: a Company actor touches only an Account whose whole right is inside the own right in this Company.
func TestACompanyActorIsRefusedForATargetWithMoreRights(t *testing.T) {
	a := testkit.NewApp(t)
	other := a.NewCompany(t)

	for name, give := range map[string]func(*testing.T, person){
		"a role in another Company": func(t *testing.T, p person) { a.GiveCompanyRole(t, p.accountID, other) },
		"a Group role":              func(t *testing.T, p person) { a.GiveGroupRole(t, p.accountID) },
	} {
		t.Run(name, func(t *testing.T) {
			p := newPerson(t, a)
			give(t, p)
			actor := companyHR(t, a, p.companyID)
			sessionsAndDevice(t, a, p.accountID)

			for change, call := range actor.changes() {
				t.Run(change, func(t *testing.T) {
					testkit.RequireError(t, call(t, a, p.accountID), http.StatusForbidden, apierror.CodePermissionDenied)
				})
			}
			require.Equal(t, 2, liveSessions(t, a, p.accountID))
			require.Zero(t, openLinks(t, a, p.accountID))
		})
	}
}

func TestACompanyActorServesATargetWithTheSameRights(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	a.GiveCompanyRole(t, p.accountID, p.companyID, permission.AccountAccess)
	hr := companyHR(t, a, p.companyID)

	requireIssued(t, hr.issue(t, a, p.accountID))
	requireDone(t, hr.void(t, a, p.accountID))
	requireDone(t, hr.end(t, a, p.accountID))
}

// AB5, S09: an unknown Account and an Account of another Company get the same answer, for each operation.
func TestAnAccountOfAnotherCompanyIsNotFound(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, a.NewCompany(t))
	groupOnly := a.NewAccount(t)
	sessionsAndDevice(t, a, p.accountID)

	operations := hr.changes()
	operations["state"] = hr.state
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			var messages []string
			for _, target := range []uuid.UUID{uuid.NewV7(), p.accountID, groupOnly} {
				body := testkit.RequireError(t, operation(t, a, target), http.StatusNotFound, apierror.CodeNotFound)
				messages = append(messages, body.Message)
			}
			require.Equal(t, messages[0], messages[1])
			require.Equal(t, messages[0], messages[2])
		})
	}
	require.Equal(t, 2, liveSessions(t, a, p.accountID))
	require.Zero(t, openLinks(t, a, p.accountID))
}

// AB11, BR28: only a holder of the system role touches the access of another holder.
func TestOnlyASystemHolderTouchesASystemHolder(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	giveSystemRole(t, a, p.accountID)
	sessionsAndDevice(t, a, p.accountID)

	for route, actor := range map[string]caller{
		"company": companyHR(t, a, p.companyID),
		"group":   groupHR(t, a, permission.AccountSetupResetFactor),
	} {
		for name, change := range actor.changes() {
			t.Run(route+" "+name, func(t *testing.T) {
				testkit.RequireError(t, change(t, a, p.accountID), http.StatusForbidden, apierror.CodePermissionDenied)
			})
		}
	}
	require.Equal(t, 2, liveSessions(t, a, p.accountID))
	require.Zero(t, openLinks(t, a, p.accountID))

	system := caller{session: a.System(t)}
	requireIssued(t, system.issue(t, a, p.accountID))
	requireDone(t, system.void(t, a, p.accountID))
	requireDone(t, system.end(t, a, p.accountID))
}

// The same operations of the Group: the Group keys of the target are compared, in every Company. This person holds a
// right in a Company, so the link also needs the right to give such rights (AB7 of organization).
func TestAGroupActorServesEveryAccountWithinTheGroupKeys(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	a.GiveCompanyRole(t, p.accountID, p.companyID, permission.AccountAccess)
	a.GiveCompanyRole(t, p.accountID, a.NewCompany(t))
	run(t, a.DB, `UPDATE employees SET phone = '6281111111111' WHERE id = $1`, p.employeeID)
	group := groupHR(t, a, permission.OrganizationSetupGrant)

	require.Equal(t, accessState{State: "active"}, requireState(t, group.state(t, a, p.accountID)))
	testkit.RequireError(t, groupHR(t, a).issue(t, a, p.accountID), http.StatusForbidden, apierror.CodePermissionDenied)
	link := requireIssued(t, group.issue(t, a, p.accountID))
	require.NotNil(t, link.Phone)
	require.Equal(t, "6281111111111", *link.Phone)
	requireDone(t, group.void(t, a, p.accountID))
	sessionsAndDevice(t, a, p.accountID)
	requireDone(t, group.end(t, a, p.accountID))
	require.Zero(t, liveSessions(t, a, p.accountID))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.sessions_ended' AND account_id = $1 AND company_id IS NULL`,
		group.session.AccountID))

	without := a.NewAccount(t)
	requireIssued(t, group.issue(t, a, without))

	higher := a.NewAccount(t)
	a.GiveGroupRole(t, higher, permission.AccountSetupResetFactor)
	for name, change := range group.changes() {
		t.Run("more Group keys, "+name, func(t *testing.T) {
			testkit.RequireError(t, change(t, a, higher), http.StatusForbidden, apierror.CodePermissionDenied)
		})
	}
	testkit.RequireError(t, group.issue(t, a, uuid.NewV7()), http.StatusNotFound, apierror.CodeNotFound)
}

// AB8, S03, S28: the token is in no log line and in no audit row.
func TestTheTokenOfALinkIsInNoLogAndNoAuditRow(t *testing.T) {
	var output bytes.Buffer
	var lock sync.Mutex
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(lockedWriter{&lock, &output}, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)

	link := requireIssued(t, hr.issue(t, a, p.accountID))
	requireDone(t, redeem(t, a, link.Token, newPassword))
	testkit.RequireError(t, redeem(t, a, link.Token, newPassword), http.StatusNotFound, apierror.CodeNotFound)

	lock.Lock()
	logged := output.String()
	lock.Unlock()
	require.NotEmpty(t, logged)
	require.NotContains(t, logged, link.Token)
	require.NotContains(t, logged, newPassword)
	require.Zero(t, a.Count(t, `SELECT count(*) FROM audit_logs a WHERE strpos(to_jsonb(a)::text, $1) > 0`, link.Token))
}

// T07, BR13: parallel issues leave one open link.
func TestParallelIssuesLeaveOneOpenLink(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)

	statuses := parallelWhileLocked(t, a, p.accountID, 8, func() testkit.Response { return hr.issue(t, a, p.accountID) })

	require.Equal(t, map[int]int{http.StatusCreated: 8}, statuses)
	require.Equal(t, 1, openLinks(t, a, p.accountID))
}

// parallelWhileLocked holds the row of the Account, so the calls overlap for certain, and counts their statuses.
func parallelWhileLocked(t *testing.T, a *testkit.App, accountID uuid.UUID, calls int, call func() testkit.Response) map[int]int {
	t.Helper()
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(t.Context()) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, accountID)
	require.NoError(t, err)

	results := make(chan int, calls)
	for range calls {
		go func() { results <- call().Status }()
	}
	a.WaitForLockWaiters(t, 2)
	require.NoError(t, holder.Commit(t.Context()))
	statuses := map[int]int{}
	for range calls {
		statuses[<-results]++
	}
	return statuses
}

// AC39, BR27: the system holder works in one Company at a time, and the change there names Account and Company.
func TestAChangeOfTheSystemHolderInACompanyIsInTheAuditLog(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	system := caller{session: a.System(t), companyID: p.companyID}

	requireIssued(t, system.issue(t, a, p.accountID))

	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.link_issued' AND account_id = $1 AND company_id = $2`,
		system.session.AccountID, p.companyID))
}
