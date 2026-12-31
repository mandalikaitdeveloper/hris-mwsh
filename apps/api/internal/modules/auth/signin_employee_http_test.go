package auth_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// AC8, AC1 (the employee app; the HR app follows with its sign-in).
func TestTheRightPasswordOpensAnEmployeeSessionWithoutACode(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)

	session := requireSignedIn(t, signIn(t, a, p.username, goodPassword))

	require.Nil(t, session.ExpiresAt, "an employee session has no fixed end")
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), session.IdleEndsAt, time.Minute)
	var id uuid.UUID
	var audience string
	var passwordAge time.Duration
	sum := sha256.Sum256([]byte(session.Token))
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT id, audience, now() - password_at FROM sessions WHERE token_hash = $1 AND account_id = $2`,
		sum[:], p.accountID).Scan(&id, &audience, &passwordAge))
	require.Equal(t, "employee", audience)
	require.Less(t, passwordAge, time.Minute)

	require.Equal(t, []string{"auth.sign_in"}, a.AuditActions(t, id))
	var account, entry uuid.UUID
	var details string
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT account_id, session_id, details::text FROM audit_logs WHERE entity_id = $1`, id).Scan(&account, &entry, &details))
	require.Equal(t, p.accountID, account)
	require.Equal(t, id, entry)
	require.JSONEq(t, `{"audience":"employee","way":"password"}`, details)
}

// AC3, AC36.
func TestTheNameIsAUsernameOrAnEmailInAnyCase(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET email = 'sari@contoh.id' WHERE id = $1`, p.accountID)

	for _, name := range []string{strings.ToUpper(p.username), "Sari@Contoh.ID", "  sari@contoh.id  "} {
		requireSignedIn(t, signIn(t, a, name, goodPassword))
	}
	require.Equal(t, 3, sessionsOf(t, a, p.accountID))
}

// AC15, AC23, AB7: every reason has one answer.
func TestEveryRefusalHasTheSameAnswer(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	known := newPerson(t, a)
	closed := newPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET status = 'closed' WHERE id = $1`, closed.accountID)
	noPassword := newPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, noPassword.accountID)
	leftEmployee := newPerson(t, a)
	run(t, a.DB, `UPDATE employees SET status = 'inactive' WHERE id = $1`, leftEmployee.employeeID)
	closedCompany := newPerson(t, a)
	run(t, a.DB, `UPDATE companies SET status = 'inactive' WHERE id = $1`, closedCompany.companyID)
	// An HR Account without an Employee (AC15).
	hrOnly := a.HR(t, a.NewCompany(t)).AccountID
	setPassword(t, a, hrOnly, passwordHash(t, goodPassword))

	for name, call := range map[string][2]string{
		"wrong password":    {known.username, wrongPassword},
		"unknown username":  {"zzz", goodPassword},
		"unknown email":     {"nobody@contoh.id", goodPassword},
		"not a name":        {"sari budi", goodPassword},
		"closed account":    {closed.username, goodPassword},
		"no password yet":   {noPassword.username, goodPassword},
		"employee inactive": {leftEmployee.username, goodPassword},
		"company inactive":  {closedCompany.username, goodPassword},
		"no employee":       {usernameOf(t, a, hrOnly), goodPassword},
	} {
		t.Run(name, func(t *testing.T) {
			requireRefused(t, signIn(t, a, call[0], call[1]))
		})
	}
	require.Zero(t, auditCount(t, a, "auth.sign_in"))
	for _, accountID := range []uuid.UUID{known.accountID, closed.accountID, noPassword.accountID, leftEmployee.accountID, closedCompany.accountID} {
		require.Zero(t, sessionsOf(t, a, accountID))
	}
}

// AB7: an unknown name costs the same password work as a known one.
func TestAnUnknownNameCostsTheSameWorkAsAKnownOne(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	fastest := func(name string) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			requireRefused(t, signIn(t, a, name, wrongPassword))
			best = min(best, time.Since(start))
		}
		return best
	}

	known, unknown := fastest(p.username), fastest("zzz")

	require.Greater(t, unknown, known/2, "known %s, unknown %s", known, unknown)
}

func TestAnOldPasswordHashIsReplacedAtTheSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	setPassword(t, a, p.accountID, auth.OldPasswordHash(goodPassword))

	requireSignedIn(t, signIn(t, a, p.username, goodPassword))

	var stored string
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT password_hash FROM accounts WHERE id = $1`, p.accountID).Scan(&stored))
	require.Contains(t, stored, "$m=65536,t=3,p=4$")
	requireSignedIn(t, signIn(t, a, p.username, goodPassword))
}

// N2: the session is made under the lock of the Account row, so a password change or a close that runs at the same
// time cannot leave a session that was proven with the old password.
func TestAChangeThatWinsTheAccountRowRefusesTheRunningSignIn(t *testing.T) {
	parallel(t)
	for name, change := range map[string]string{
		"password changed": `UPDATE accounts SET password_hash = 'changed' WHERE id = $1`,
		"account closed":   `UPDATE accounts SET status = 'closed' WHERE id = $1`,
	} {
		t.Run(name, func(t *testing.T) {
			a := testkit.NewApp(t)
			p := newPerson(t, a)
			holder, err := a.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
			_, err = holder.Exec(t.Context(), change, p.accountID)
			require.NoError(t, err)
			answer := make(chan testkit.Response, 1)
			go func() { answer <- signIn(t, a, p.username, goodPassword) }()

			a.WaitForLockWaiters(t, 1)
			require.NoError(t, holder.Commit(t.Context()))

			requireRefused(t, <-answer)
			require.Zero(t, sessionsOf(t, a, p.accountID))
		})
	}
}

// AC24, BR18.
func TestTenFailuresForOneNameAndClientMakeTheNextOneWait(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p, other := newPerson(t, a), newPerson(t, a)
	const office, home = "192.0.2.10", "192.0.2.20"

	for range 10 {
		requireRefused(t, signInFrom(t, a, office, p.username, wrongPassword))
	}

	testkit.RequireError(t, signInFrom(t, a, office, p.username, goodPassword), http.StatusTooManyRequests, apierror.CodeRateLimited)
	testkit.RequireError(t, signInFrom(t, a, office, strings.ToUpper(p.username), goodPassword),
		http.StatusTooManyRequests, apierror.CodeRateLimited)
	require.Zero(t, sessionsOf(t, a, p.accountID))
	requireSignedIn(t, signInFrom(t, a, home, p.username, goodPassword))
	requireSignedIn(t, signInFrom(t, a, office, other.username, goodPassword))
}

func TestARightPasswordCountsInNoLimit(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)

	for range 9 {
		requireRefused(t, signIn(t, a, p.username, wrongPassword))
	}
	for range 12 {
		requireSignedIn(t, signIn(t, a, p.username, goodPassword))
	}
	requireRefused(t, signIn(t, a, p.username, wrongPassword))
	testkit.RequireError(t, signIn(t, a, p.username, goodPassword), http.StatusTooManyRequests, apierror.CodeRateLimited)
}

func TestATechnicalFailureCountsInNoLimit(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	setPassword(t, a, p.accountID, "not a password hash")

	for range 12 {
		testkit.RequireError(t, signIn(t, a, p.username, goodPassword), http.StatusInternalServerError, apierror.CodeInternal)
	}
}

func parallelSignIns(t *testing.T, a *testkit.App, count int, name func(i int) string) map[int]int {
	t.Helper()
	var lock sync.Mutex
	var group sync.WaitGroup
	statuses := map[int]int{}
	for i := range count {
		group.Go(func() {
			status := signIn(t, a, name(i), wrongPassword).Status
			lock.Lock()
			defer lock.Unlock()
			statuses[status]++
		})
	}
	group.Wait()
	return statuses
}

func TestParallelAttemptsDoNotPassTheNameLimit(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)

	statuses := parallelSignIns(t, a, 30, func(int) string { return p.username })

	require.Equal(t, map[int]int{http.StatusUnauthorized: 10, http.StatusTooManyRequests: 20}, statuses)
}

// The wide limit is for one address, because many employees share the address of an office.
func TestAHundredFailuresFromOneAddressStopEveryName(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)

	statuses := parallelSignIns(t, a, 100, func(i int) string {
		return "tidak-ada-" + string(rune('a'+i/26)) + string(rune('a'+i%26)) + "@contoh.id"
	})

	require.Equal(t, map[int]int{http.StatusUnauthorized: 100}, statuses)
	testkit.RequireError(t, signIn(t, a, p.username, goodPassword), http.StatusTooManyRequests, apierror.CodeRateLimited)
	requireSignedIn(t, signInFrom(t, a, "192.0.2.30", p.username, goodPassword))
}

func TestASignInWithoutALimiterAnswers503(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	p := newPerson(t, a)

	testkit.RequireError(t, signIn(t, a, p.username, goodPassword), http.StatusServiceUnavailable, apierror.CodeUnavailable)

	require.Zero(t, sessionsOf(t, a, p.accountID))
}

func TestABadBodyIsRefusedByItsField(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)

	for name, test := range map[string]struct {
		body map[string]any
		path string
	}{
		"no password":   {map[string]any{"name": "bds"}, "password"},
		"empty name":    {signInBody("", goodPassword), "name"},
		"long name":     {signInBody(strings.Repeat("a", 255), goodPassword), "name"},
		"long password": {signInBody("bds", strings.Repeat("a", 513)), "password"},
		"unknown field": {map[string]any{"name": "bds", "password": goodPassword, "audience": "hr"}, "audience"},
	} {
		t.Run(name, func(t *testing.T) {
			res := a.Do(t, testkit.Request{Method: http.MethodPost, Path: employeeSignInPath, Body: test.body})

			body := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			paths := make([]string, len(body.Details))
			for i, detail := range body.Details {
				paths[i] = detail.Path
			}
			require.True(t, slices.Contains(paths, test.path), "paths: %v", paths)
		})
	}
}

// S30, S03: each attempt leaves a line, without the typed name, the password, the token, or the full address.
func TestEachAttemptIsLoggedWithoutPersonalValues(t *testing.T) {
	var output bytes.Buffer
	var lock sync.Mutex
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(lockedWriter{&lock, &output}, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	const address = "192.0.2.77"

	requireRefused(t, signInFrom(t, a, address, p.username, wrongPassword))
	session := requireSignedIn(t, signInFrom(t, a, address, p.username, goodPassword))
	requireRefused(t, signInFrom(t, a, address, "rahasia@contoh.id", goodPassword))

	logged := output.String()
	require.Equal(t, 3, strings.Count(logged, `"msg":"sign-in attempt"`), logged)
	require.Contains(t, logged, `"outcome":"success"`)
	require.Contains(t, logged, `"outcome":"invalid_credentials"`)
	require.Contains(t, logged, p.accountID.String())
	require.Contains(t, logged, `"client":"192.0.2.0/24"`)
	for _, secret := range []string{address, goodPassword, wrongPassword, session.Token, "rahasia@contoh.id", `"` + p.username + `"`} {
		require.NotContains(t, logged, secret)
	}
}

type lockedWriter struct {
	lock *sync.Mutex
	to   *bytes.Buffer
}

func (w lockedWriter) Write(p []byte) (int, error) {
	w.lock.Lock()
	defer w.lock.Unlock()
	return w.to.Write(p)
}
