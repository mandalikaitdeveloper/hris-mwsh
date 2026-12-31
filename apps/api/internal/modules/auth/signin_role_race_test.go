package auth_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/testkit"
)

// whileTheRoleGoesAway sends the request while another transaction holds the Account row, takes the role of the
// Account there, and commits. So the role goes away after the cheap checks of the request and before its lock.
func whileTheRoleGoesAway(t *testing.T, a *testkit.App, accountID uuid.UUID, request testkit.Request) testkit.Response {
	t.Helper()
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, accountID)
	require.NoError(t, err)
	answer := make(chan testkit.Response, 1)
	go func() { answer <- a.Do(t, request) }()
	a.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `DELETE FROM account_company_roles WHERE account_id = $1`, accountID)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))
	return <-answer
}

// signInState is what a sign-in to the HR app writes for the Account.
func signInState(t *testing.T, a *testkit.App, accountID uuid.UUID) (state string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT concat_ws('|',
			(SELECT count(*) FROM sessions WHERE account_id = $1),
			(SELECT count(*) FROM sign_in_challenges WHERE account_id = $1),
			(SELECT count(*) FROM sign_in_challenges WHERE account_id = $1 AND used_at IS NOT NULL),
			(SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_in' AND account_id = $1),
			(SELECT count(*) FROM second_factors WHERE account_id = $1),
			(SELECT count(*) FROM second_factors WHERE account_id = $1 AND confirmed_at IS NOT NULL),
			(SELECT password_hash FROM accounts WHERE id = $1),
			(SELECT count(*) FROM handoff_keys h JOIN sessions s ON s.id = h.session_id
				WHERE s.account_id = $1 AND h.used_at IS NOT NULL))`, accountID).Scan(&state))
	return state
}

func postRequest(path string, body map[string]any) testkit.Request {
	return testkit.Request{Method: http.MethodPost, Path: path, Body: body}
}

// BR10, D14: a role that goes away while a step of the HR sign-in waits for the Account row opens nothing.
func TestARoleThatGoesAwayDuringAnHRSignInOpensNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, prepare := range map[string]func(*testing.T, person) testkit.Request{
		"password step": func(t *testing.T, p person) testkit.Request {
			enroll(t, a, p)
			return postRequest(hrSignInPath, signInBody(p.username, goodPassword))
		},
		"trusted device with an old hash": func(t *testing.T, p person) testkit.Request {
			device := trustDevice(t, a, p, enroll(t, a, p)).device
			setPassword(t, a, p.accountID, auth.OldPasswordHash(goodPassword))
			body := signInBody(p.username, goodPassword)
			body["device_token"] = device
			return postRequest(hrSignInPath, body)
		},
		"code step": func(t *testing.T, p person) testkit.Request {
			factor := enroll(t, a, p)
			return postRequest(codePath, codeBody(startHR(t, a, p).Challenge, codeNow(t, factor.secret)))
		},
		"setup step": func(t *testing.T, p person) testkit.Request {
			return postRequest(setupPath, challengeBody(startHR(t, a, p).Challenge))
		},
		"confirm step": func(t *testing.T, p person) testkit.Request {
			challenge := startHR(t, a, p).Challenge
			secret := setUp(t, a, challenge).Secret
			return postRequest(confirmPath, codeBody(challenge, codeNow(t, secret)))
		},
		"handoff from the employee app": func(t *testing.T, p person) testkit.Request {
			enroll(t, a, p)
			return postRequest(enterHandoffPath, keyBody(newKey(t, a, myHandoffPath, appSession(t, a, p))))
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			request := prepare(t, p)
			before := signInState(t, a, p.accountID)

			requireRefused(t, whileTheRoleGoesAway(t, a, p.accountID, request))

			require.Equal(t, before, signInState(t, a, p.accountID))
		})
	}
}
