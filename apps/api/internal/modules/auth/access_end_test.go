package auth_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const factorResetEnding = "/second-factor/reset"

func resetter(t *testing.T, a *testkit.App, keys ...permission.Key) caller {
	t.Helper()
	keys = append(keys, permission.AccountSetupResetFactor)
	return caller{session: a.Group(t, keys...)}
}

func (c caller) reset(t *testing.T, a *testkit.App, target uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, a, http.MethodPost, c.path(target, factorResetEnding))
}

func factorsOf(t *testing.T, a *testkit.App, accountID uuid.UUID) (factors, codes int) {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM second_factors WHERE account_id = $1`, accountID),
		a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, accountID)
}

// AC28, BR22: the sessions end, and the next HR sign-in opens the setup.
func TestAResetOfTheFactorEndsTheSessionsAndAsksForTheSetupAgain(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	device := trustDevice(t, a, p, factor)
	phone := appSession(t, a, p)
	started := startHR(t, a, p)
	require.Equal(t, "code", started.Next)
	group := resetter(t, a)

	requireDone(t, group.reset(t, a, p.accountID))

	requireEnded(t, a, hrSessionPath, factor.session.Token)
	requireEnded(t, a, mySessionPath, phone)
	stored, codes := factorsOf(t, a, p.accountID)
	require.Zero(t, stored)
	require.Zero(t, codes)
	require.Zero(t, devicesOf(t, a, p.accountID))
	require.Zero(t, challengesOf(t, a, p.accountID))
	res := post(t, a, hrSignInPath, map[string]any{"name": p.username, "password": goodPassword, "device_token": device.device})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "setup", testkit.JSON[hrEntry](t, res).Next)
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.second_factor_reset' AND entity_id = $1
		AND account_id <> $1`, p.accountID))
	require.Equal(t, 1, a.Count(t,
		`SELECT count(*) FROM audit_logs WHERE action = 'auth.device_removed' AND details->>'account_id' = $1::text`,
		p.accountID))
}

func TestAResetOfTheFactorIsRefusedForTheOwnAccountAndForHROfACompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	enroll(t, a, p)
	self := resetter(t, a)

	testkit.RequireError(t, self.reset(t, a, sessionAccount(t, a, self.session.Token)),
		http.StatusForbidden, apierror.CodePermissionDenied)
	hrOfCompany := companyHR(t, a, p.companyID)
	res := a.Do(t, testkit.Request{
		Method: http.MethodPost, Path: "/hr/group/accounts/" + p.accountID.String() + factorResetEnding,
		Token: hrOfCompany.session.Token,
	})

	testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
	stored, _ := factorsOf(t, a, p.accountID)
	require.Equal(t, 1, stored)
}

// AB11: a holder of the reset key without the system role cannot reset a holder of the system role.
func TestOnlyASystemHolderResetsTheFactorOfASystemHolder(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	rudi := newPerson(t, a)
	giveSystemRole(t, a, rudi.accountID)
	enroll(t, a, rudi)

	testkit.RequireError(t, resetter(t, a).reset(t, a, rudi.accountID), http.StatusForbidden, apierror.CodePermissionDenied)

	stored, _ := factorsOf(t, a, rudi.accountID)
	require.Equal(t, 1, stored)
	system := caller{session: a.System(t)}
	requireDone(t, system.reset(t, a, rudi.accountID))
}

func sessionAccount(t *testing.T, a *testkit.App, token string) (id uuid.UUID) {
	t.Helper()
	sum := sha256.Sum256([]byte(token))
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT account_id FROM sessions WHERE token_hash = $1`, sum[:]).Scan(&id))
	return id
}

// closeByService runs CloseAccount as the later employee module does: in its own transaction.
func closeByService(ctx context.Context, a *testkit.App, accountID uuid.UUID) error {
	svc := auth.New(auth.Deps{Pool: a.App, Organization: organization.New(organization.Deps{})})
	return db.InTx(ctx, a.App, func(ctx context.Context, tx pgx.Tx) error {
		return svc.CloseAccount(ctx, tx, actor.System(uuid.Nil()), accountID)
	})
}

func statusOf(t *testing.T, a *testkit.App, accountID uuid.UUID) (status string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT status FROM accounts WHERE id = $1`, accountID).Scan(&status))
	return status
}

func requireInvalidState(t *testing.T, err error) {
	t.Helper()
	body, ok := errorBodyOf(err)
	require.True(t, ok, "error: %v", err)
	require.Equal(t, apierror.CodeInvalidState, body.Code)
}

// AC25, BR19: the close ends both apps at once, and no new session starts.
func TestAClosedAccountByCloseAccountLosesBothApps(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	trustDevice(t, a, p, factor)
	phone := appSession(t, a, p)
	startHR(t, a, p)
	requireIssued(t, groupHR(t, a, permission.OrganizationSetupGrant).issue(t, a, p.accountID))

	require.NoError(t, closeByService(t.Context(), a, p.accountID))

	require.Equal(t, "closed", statusOf(t, a, p.accountID))
	requireEnded(t, a, hrSessionPath, factor.session.Token)
	requireEnded(t, a, mySessionPath, phone)
	requireRefused(t, signIn(t, a, p.username, goodPassword))
	requireRefused(t, post(t, a, hrSignInPath, signInBody(p.username, goodPassword)))
	require.Zero(t, liveSessions(t, a, p.accountID))
	require.Zero(t, devicesOf(t, a, p.accountID))
	require.Zero(t, challengesOf(t, a, p.accountID))
	require.Zero(t, openLinks(t, a, p.accountID))
	require.Equal(t, 1, auditCount(t, a, "auth.account_closed"))
	require.Equal(t, 1, auditCount(t, a, "auth.device_removed"))

	// A second close changes nothing and writes nothing.
	require.NoError(t, closeByService(t.Context(), a, p.accountID))
	require.Equal(t, 1, auditCount(t, a, "auth.account_closed"))
}

func TestCloseAccountOfAnUnknownAccountIsNotFound(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)

	body, ok := errorBodyOf(closeByService(t.Context(), a, uuid.NewV7()))

	require.True(t, ok)
	require.Equal(t, apierror.CodeNotFound, body.Code)
}

// AC40, BR28.
func TestTheLastSystemHolderCannotBeClosed(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	rudi, second := newPerson(t, a), newPerson(t, a)
	giveSystemRole(t, a, rudi.accountID)
	token := appSession(t, a, rudi)

	requireInvalidState(t, closeByService(t.Context(), a, rudi.accountID))

	require.Equal(t, "active", statusOf(t, a, rudi.accountID))
	requireAlive(t, a, mySessionPath, token)
	require.Zero(t, auditCount(t, a, "auth.account_closed"))
	// A closed holder does not count.
	giveSystemRole(t, a, second.accountID)
	closeAccount(t, a, second.accountID)
	requireInvalidState(t, closeByService(t.Context(), a, rudi.accountID))
	run(t, a.DB, `UPDATE accounts SET status = 'active' WHERE id = $1`, second.accountID)

	require.NoError(t, closeByService(t.Context(), a, rudi.accountID))
}

// AB12, D14: the last two holders close at the same time, in real parallel transactions. One is refused.
func TestOfTheLastTwoSystemHoldersOnlyOneCloses(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	holders := []uuid.UUID{newPerson(t, a).accountID, newPerson(t, a).accountID}
	for _, id := range holders {
		giveSystemRole(t, a, id)
	}
	lock, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = lock.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = lock.Exec(t.Context(), `SELECT 1 FROM group_roles WHERE is_system FOR UPDATE`)
	require.NoError(t, err)
	results := make(chan error, len(holders))
	for _, id := range holders {
		go func() { results <- closeByService(context.WithoutCancel(t.Context()), a, id) }()
	}
	a.WaitForLockWaiters(t, len(holders))
	require.NoError(t, lock.Commit(t.Context()))

	first, last := <-results, <-results

	if first != nil {
		first, last = last, first
	}
	require.NoError(t, first)
	requireInvalidState(t, last)
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM account_group_roles r JOIN group_roles ro ON ro.id = r.role_id AND ro.is_system
		JOIN accounts ac ON ac.id = r.account_id AND ac.status = 'active'`))
}

// N2: a close waits for the role row before it touches the Account.
func TestACloseTakesTheRoleRowBeforeTheAccountRow(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	lock, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = lock.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = lock.Exec(t.Context(), `SELECT 1 FROM group_roles WHERE is_system FOR UPDATE`)
	require.NoError(t, err)
	result := make(chan error, 1)
	go func() { result <- closeByService(context.WithoutCancel(t.Context()), a, p.accountID) }()
	a.WaitForLockWaiters(t, 1)

	_, err = lock.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE NOWAIT`, p.accountID)

	require.NoError(t, err, "the close holds the Account row while it waits for the role row")
	require.NoError(t, lock.Commit(t.Context()))
	require.NoError(t, <-result)
}

func errorBodyOf(err error) (*apierror.ErrorBody, bool) {
	return errors.AsType[*apierror.ErrorBody](err)
}
