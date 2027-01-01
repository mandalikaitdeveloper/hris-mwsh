package auth_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

func signOut(t *testing.T, a *testkit.App, token string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: signOutPath, Token: token})
}

func requireSignedOut(t *testing.T, res testkit.Response) {
	t.Helper()
	require.Equal(t, http.StatusNoContent, res.Status, "body: %s", res.Body)
	require.Empty(t, res.Body)
}

func TestSignOutEndsTheSessionOfEachAudienceOnce(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	for audience, session := range map[string]testkit.Session{
		"hr":       a.HR(t, companyID),
		"employee": a.Employee(t, companyID, a.NewEmployee(t, companyID)),
	} {
		t.Run(audience, func(t *testing.T) {
			requireSignedOut(t, signOut(t, a, session.Token))
			requireSignedOut(t, signOut(t, a, session.Token))

			require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM sessions WHERE id = $1 AND revoked_at IS NOT NULL`, session.SessionID))
			require.Equal(t, []string{"auth.sign_out"}, a.AuditActions(t, session.SessionID))
			require.Equal(t, 1, a.Count(t, `
				SELECT count(*) FROM audit_logs
				WHERE entity_id = $1 AND account_id = $2 AND session_id = $1 AND details = jsonb_build_object('audience', $3::text)`,
				session.SessionID, session.AccountID, audience))
		})
	}
}

func TestASignedOutTokenOpensNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	session := requireSignedIn(t, signIn(t, a, p.username, goodPassword))
	me := testkit.Request{Method: http.MethodGet, Path: mySessionPath, Token: session.Token}
	require.Equal(t, http.StatusOK, a.Do(t, me).Status)

	requireSignedOut(t, signOut(t, a, session.Token))

	testkit.RequireError(t, a.Do(t, me), http.StatusUnauthorized, apierror.CodeUnauthenticated)
}

func TestADeadMalformedOrMissingTokenIsFineAndChangesNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	idle := a.HR(t, companyID)
	run(t, a.DB, `UPDATE sessions SET last_seen_at = now() - interval '31 minutes' WHERE id = $1`, idle.SessionID)
	expired := a.HR(t, companyID)
	run(t, a.DB, `UPDATE sessions SET created_at = now() - interval '13 hours', expires_at = now() - interval '1 hour' WHERE id = $1`,
		expired.SessionID)
	unused := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	run(t, a.DB, `UPDATE sessions SET last_seen_at = now() - interval '31 days' WHERE id = $1`, unused.SessionID)

	for name, header := range map[string]http.Header{
		"missing":   nil,
		"unknown":   {"Authorization": {"Bearer tidak-dikenal"}},
		"no scheme": {"Authorization": {idle.Token}},
		"empty":     {"Authorization": {"Bearer "}},
		"too long":  {"Authorization": {"Bearer " + strings.Repeat("x", 4096)}},
		"idle":      {"Authorization": {"Bearer " + idle.Token}},
		"expired":   {"Authorization": {"Bearer " + expired.Token}},
		"unused":    {"Authorization": {"Bearer " + unused.Token}},
	} {
		t.Run(name, func(t *testing.T) {
			requireSignedOut(t, a.Do(t, testkit.Request{Method: http.MethodPost, Path: signOutPath, Header: header}))
		})
	}
	require.Zero(t, a.Count(t, `SELECT count(*) FROM sessions WHERE revoked_at IS NOT NULL`))
	require.Zero(t, auditCount(t, a, "auth.sign_out"))
}

// A sign-out must work when Redis is down, so it has no rate limit.
func TestSignOutWorksWithoutRedis(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	session := a.HR(t, a.NewCompany(t))

	requireSignedOut(t, signOut(t, a, session.Token))

	require.Equal(t, []string{"auth.sign_out"}, a.AuditActions(t, session.SessionID))
}

// The row of the Account is held until several calls wait for it, so they overlap for certain (T07).
func TestParallelSignOutsWriteOneEntry(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	session := a.HR(t, a.NewCompany(t))
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, session.AccountID)
	require.NoError(t, err)
	var group sync.WaitGroup
	statuses := make(chan int, 10)
	for range 10 {
		group.Go(func() { statuses <- signOut(t, a, session.Token).Status })
	}

	a.WaitForLockWaiters(t, 5)
	require.NoError(t, holder.Commit(t.Context()))
	group.Wait()
	close(statuses)

	for status := range statuses {
		require.Equal(t, http.StatusNoContent, status)
	}
	require.Equal(t, []string{"auth.sign_out"}, a.AuditActions(t, session.SessionID))
}
