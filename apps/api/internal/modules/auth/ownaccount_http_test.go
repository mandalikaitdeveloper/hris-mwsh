package auth_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const (
	hrPasswordPath  = "/hr/account/password"
	myPasswordPath  = "/me/account/password"
	hrEndOthersPath = "/hr/account/sessions/end-others"
	myEndOthersPath = "/me/account/sessions/end-others"

	nextPassword = "Kata sandi pengganti 3"
)

func passwordBody(current, next string) map[string]any {
	return map[string]any{"current_password": current, "password": next}
}

func changePassword(t *testing.T, a *testkit.App, path, token string, body map[string]any) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPut, Path: path, Token: token, Body: body})
}

func endOthers(t *testing.T, a *testkit.App, path, token string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: path, Token: token})
}

// requireAlive asks for the session answer of the app of the token.
func requireAlive(t *testing.T, a *testkit.App, path, token string) {
	t.Helper()
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: path, Token: token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
}

func requireEnded(t *testing.T, a *testkit.App, path, token string) {
	t.Helper()
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: path, Token: token})
	testkit.RequireError(t, res, http.StatusUnauthorized, apierror.CodeUnauthenticated)
}

func requireField(t *testing.T, res testkit.Response, path, code string) {
	t.Helper()
	body := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Len(t, body.Details, 1)
	require.Equal(t, path, body.Details[0].Path)
	require.Equal(t, code, body.Details[0].Code)
}

// AC26, BR20: the session in use stays, and the two others end.
func TestAPasswordChangeEndsTheOtherSessionsOfBothApps(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, path := range map[string]string{"hr app": hrPasswordPath, "employee app": myPasswordPath} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			hr := enroll(t, a, p).session.Token
			phone, tablet := appSession(t, a, p), appSession(t, a, p)
			used, usedSession := hr, hrSessionPath
			if path == myPasswordPath {
				used, usedSession = phone, mySessionPath
			}
			sessionsAndDevice(t, a, p.accountID)
			requireIssued(t, groupHR(t, a, permission.OrganizationSetupGrant).issue(t, a, p.accountID))

			requireDone(t, changePassword(t, a, path, used, passwordBody(goodPassword, nextPassword)))

			requireAlive(t, a, usedSession, used)
			requireEnded(t, a, mySessionPath, tablet)
			if path == hrPasswordPath {
				requireEnded(t, a, mySessionPath, phone)
			} else {
				requireEnded(t, a, hrSessionPath, hr)
			}
			require.Equal(t, 1, liveSessions(t, a, p.accountID))
			require.Zero(t, devicesOf(t, a, p.accountID))
			require.Zero(t, challengesOf(t, a, p.accountID))
			require.Zero(t, openLinks(t, a, p.accountID))
			requireRefused(t, signIn(t, a, p.username, goodPassword))
			requireSignedIn(t, signIn(t, a, p.username, nextPassword))
			// Four end: the two other sign-ins of the test and the two sessions of the fixture.
			require.Equal(t, 1, a.Count(t, `
				SELECT count(*) FROM audit_logs WHERE action = 'auth.password_changed' AND account_id = $1
				AND entity_id = $1 AND (details->>'sessions')::int = 4 AND (details->>'devices')::int = 1
				AND (details->>'links')::int = 1`, p.accountID))
			require.Equal(t, 1, a.Count(t,
				`SELECT count(*) FROM audit_logs WHERE action = 'auth.device_removed' AND account_id = $1`, p.accountID))
		})
	}
}

// A wrong current password is a field error, so the web app keeps the session. A refused change changes nothing.
func TestARefusedPasswordChangeChangesNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	token, other := appSession(t, a, p), appSession(t, a, p)
	before := passwordHashOf(t, a, p.accountID)
	for name, c := range map[string]struct {
		body       map[string]any
		path, code string
	}{
		"wrong current password": {passwordBody(wrongPassword, nextPassword), "current_password", "invalid"},
		// The current password is checked first, so the new one says nothing to a guesser.
		"wrong current and short new": {passwordBody(wrongPassword, "pendek"), "current_password", "invalid"},
		"short without a factor":      {passwordBody(goodPassword, "Kata sandi 14c"), "password", "too_short"},
		"common":                      {passwordBody(goodPassword, "Passwordpassword1!"), "password", "too_common"},
		"the same as before":          {passwordBody(goodPassword, goodPassword), "password", "same_password"},
	} {
		t.Run(name, func(t *testing.T) {
			requireField(t, changePassword(t, a, myPasswordPath, token, c.body), c.path, c.code)

			require.Equal(t, before, passwordHashOf(t, a, p.accountID))
			requireAlive(t, a, mySessionPath, other)
		})
	}
	require.Zero(t, auditCount(t, a, "auth.password_changed"))
}

func TestAPasswordWithASecondFactorMayHaveEightCharacters(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	token := enroll(t, a, p).session.Token

	requireDone(t, changePassword(t, a, hrPasswordPath, token, passwordBody(goodPassword, "Sandi 88")))
}

// BR18: ten wrong current passwords of one Account make the next call wait, also with the right one.
func TestTenWrongCurrentPasswordsMakeTheNextChangeWait(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p, other := newPerson(t, a), newPerson(t, a)
	token := appSession(t, a, p)
	for range 10 {
		requireField(t, changePassword(t, a, myPasswordPath, token, passwordBody(wrongPassword, nextPassword)),
			"current_password", "invalid")
	}

	res := changePassword(t, a, myPasswordPath, token, passwordBody(goodPassword, nextPassword))

	testkit.RequireError(t, res, http.StatusTooManyRequests, apierror.CodeRateLimited)
	requireDone(t, changePassword(t, a, myPasswordPath, appSession(t, a, other), passwordBody(goodPassword, nextPassword)))
}

func TestARightCurrentPasswordCountsInNoLimitOfTheChange(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	token := appSession(t, a, p)
	for range 12 {
		requireField(t, changePassword(t, a, myPasswordPath, token, passwordBody(goodPassword, goodPassword)),
			"password", "same_password")
	}
}

func TestAPasswordChangeWithoutALimiterAnswers503(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	session := sessionFor(t, a, employeeAudience)

	res := changePassword(t, a, myPasswordPath, session.Token, passwordBody(goodPassword, nextPassword))

	require.Equal(t, http.StatusServiceUnavailable, res.Status, "body: %s", res.Body)
}

// D12, T07: ten changes at once from one session with the same current password have one winner.
func TestTenPasswordChangesAtOnceHaveOneWinner(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	token := appSession(t, a, p)

	statuses := whileTheAccountIsLocked(t, a, p.accountID, 10, 2, func(int) int {
		return changePassword(t, a, myPasswordPath, token, passwordBody(goodPassword, nextPassword)).Status
	})

	require.Equal(t, map[int]int{http.StatusNoContent: 1, http.StatusUnprocessableEntity: 9}, statuses)
	require.Equal(t, 1, auditCount(t, a, "auth.password_changed"))
}

// A session that HR ended while a change of the own Account waits for the Account row changes nothing.
func TestASessionThatEndsDuringAnOwnAccountChangeChangesNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, prepare := range map[string]func(*testing.T, person, enrolled) (testkit.Request, string){
		"password change": func(_ *testing.T, _ person, factor enrolled) (testkit.Request, string) {
			return testkit.Request{
				Method: http.MethodPut, Path: hrPasswordPath, Token: factor.session.Token,
				Body: passwordBody(goodPassword, nextPassword),
			}, "auth.password_changed"
		},
		"new recovery codes": func(t *testing.T, _ person, factor enrolled) (testkit.Request, string) {
			return testkit.Request{
				Method: http.MethodPost, Path: recoveryCodesPath, Token: factor.session.Token,
				Body: map[string]any{"code": codeNow(t, factor.secret)},
			}, "auth.recovery_codes_replaced"
		},
		"removal of a device": func(t *testing.T, p person, factor enrolled) (testkit.Request, string) {
			token := trustDevice(t, a, p, factor).session.Token
			id := devices(t, a, token)[0].ID.String()
			return testkit.Request{Method: http.MethodDelete, Path: devicesPath + "/" + id, Token: token}, "auth.device_removed"
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			factor := enroll(t, a, p)
			request, action := prepare(t, p, factor)
			before := ownStateOf(t, a, p.accountID)
			holder, err := a.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
			_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, p.accountID)
			require.NoError(t, err)
			answer := make(chan testkit.Response, 1)
			go func() { answer <- a.Do(t, request) }()
			a.WaitForLockWaiters(t, 1)
			_, err = holder.Exec(t.Context(), `UPDATE sessions SET revoked_at = now() WHERE account_id = $1`, p.accountID)
			require.NoError(t, err)
			require.NoError(t, holder.Commit(t.Context()))

			testkit.RequireError(t, <-answer, http.StatusUnauthorized, apierror.CodeUnauthenticated)

			require.Equal(t, before, ownStateOf(t, a, p.accountID))
			require.Zero(t, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = $1 AND account_id = $2`, action, p.accountID))
		})
	}
}

// ownStateOf is what the changes of the own Account write: the password, the recovery codes, the used time step, and
// the trusted devices.
func ownStateOf(t *testing.T, a *testkit.App, accountID uuid.UUID) (state string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT concat_ws('|',
			(SELECT password_hash FROM accounts WHERE id = $1),
			(SELECT string_agg(encode(code_hash, 'hex'), ',' ORDER BY code_hash) FROM recovery_codes WHERE account_id = $1),
			(SELECT last_step FROM second_factors WHERE account_id = $1),
			(SELECT count(*) FROM trusted_devices WHERE account_id = $1))`, accountID).Scan(&state))
	return state
}

func TestEndOthersKeepsTheSessionInUse(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, path := range map[string]string{"hr app": hrEndOthersPath, "employee app": myEndOthersPath} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			hr := enroll(t, a, p).session.Token
			phone, tablet := appSession(t, a, p), appSession(t, a, p)
			used, usedSession := hr, hrSessionPath
			if path == myEndOthersPath {
				used, usedSession = phone, mySessionPath
			}
			bystander := newPerson(t, a)
			foreign := appSession(t, a, bystander)

			requireDone(t, endOthers(t, a, path, used))

			requireAlive(t, a, usedSession, used)
			requireEnded(t, a, mySessionPath, tablet)
			requireAlive(t, a, mySessionPath, foreign)
			require.Equal(t, 1, liveSessions(t, a, p.accountID))
			require.Equal(t, 1, a.Count(t, `
				SELECT count(*) FROM audit_logs WHERE action = 'auth.sessions_ended' AND account_id = $1
				AND entity_id = $1 AND (details->>'sessions')::int = 2`, p.accountID))
		})
	}
}

// AC31, BR23: after the end by HR, and after a password change, a trusted device asks for the code again.
func TestATrustedDeviceAsksForTheCodeAfterAnEndByHRAndAfterAPasswordChange(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, change := range map[string]func(*testing.T, person, trusted) string{
		"ended by HR": func(t *testing.T, p person, _ trusted) string {
			requireDone(t, companyHR(t, a, p.companyID).end(t, a, p.accountID))
			return goodPassword
		},
		"ended by the Group": func(t *testing.T, p person, _ trusted) string {
			requireDone(t, groupHR(t, a).end(t, a, p.accountID))
			return goodPassword
		},
		"password changed": func(t *testing.T, _ person, device trusted) string {
			requireDone(t, changePassword(t, a, hrPasswordPath, device.session.Token, passwordBody(goodPassword, nextPassword)))
			return nextPassword
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			factor := enroll(t, a, p)
			device := trustDevice(t, a, p, factor)

			password := change(t, p, device)

			res := post(t, a, hrSignInPath, map[string]any{
				"name": p.username, "password": password, "device_token": device.device,
			})
			require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
			requireAskedForCode(t, testkit.JSON[hrEntry](t, res))
		})
	}
}

// ownPasswordAccess is the part of the matrix (T02) for the own password: 401, 401 of the other audience, 422.
func ownPasswordAccess(path string, who audience) row {
	return func(t *testing.T) {
		a := testkit.NewApp(t)
		body := passwordBody(goodPassword, nextPassword)
		testkit.RequireError(t, changePassword(t, a, path, "", body), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		other := sessionFor(t, a, hrAudience+employeeAudience-who)
		testkit.RequireError(t, changePassword(t, a, path, other.Token, body), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		own := sessionFor(t, a, who)
		res := changePassword(t, a, path, own.Token, passwordBody("", ""))
		testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	}
}

func TestTheOwnPasswordIsInNoLogAndNoAuditRow(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	token := appSession(t, a, p)
	logs := captureLog(t)

	requireField(t, changePassword(t, a, myPasswordPath, token, passwordBody(wrongPassword, nextPassword)),
		"current_password", "invalid")
	requireDone(t, changePassword(t, a, myPasswordPath, token, passwordBody(goodPassword, nextPassword)))

	for _, secret := range []string{goodPassword, wrongPassword, nextPassword, token} {
		require.NotContains(t, logs(), secret)
		require.Zero(t, a.Count(t, `SELECT count(*) FROM audit_logs WHERE details::text LIKE '%' || $1 || '%'`, secret))
	}
}

// D14: a reset of the factor that runs first leaves the longer shortest length (BR16).
func TestAFactorThatGoesAwayDuringAPasswordChangeRefusesAShortPassword(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	token := enroll(t, a, p).session.Token
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, p.accountID)
	require.NoError(t, err)
	answer := make(chan testkit.Response, 1)
	go func() {
		answer <- changePassword(t, a, hrPasswordPath, token, passwordBody(goodPassword, "Sandi 88"))
	}()
	a.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `DELETE FROM second_factors WHERE account_id = $1`, p.accountID)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	requireField(t, <-answer, "password", "too_short")
}
