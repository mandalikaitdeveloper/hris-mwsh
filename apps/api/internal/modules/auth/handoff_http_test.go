package auth_test

import (
	"context"
	"crypto/sha256"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

const (
	hrHandoffPath       = "/hr/session/handoff"
	myHandoffPath       = "/me/session/handoff"
	employeeHandoffPath = "/auth/employee/handoff"
	enterHandoffPath    = "/auth/hr/handoff"
)

type handoffKey struct {
	Key string `json:"key"`
}

type handoffStep struct {
	Next          string `json:"next"`
	Challenge     string `json:"challenge"`
	NeedsPassword bool   `json:"needs_password"`
}

// appSession signs in to the employee app with the password, as a phone does.
func appSession(t *testing.T, a *testkit.App, p person) string {
	t.Helper()
	return requireSignedIn(t, signIn(t, a, p.username, goodPassword)).Token
}

func agePassword(t *testing.T, a *testkit.App, accountID uuid.UUID, by string) {
	t.Helper()
	run(t, a.DB, `UPDATE sessions SET password_at = now() - $2::interval WHERE account_id = $1`, accountID, by)
}

func askKey(t *testing.T, a *testkit.App, path, token string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: path, Token: token})
}

func newKey(t *testing.T, a *testkit.App, path, token string) string {
	t.Helper()
	res := askKey(t, a, path, token)
	require.Equal(t, http.StatusCreated, res.Status, "body: %s", res.Body)
	key := testkit.JSON[handoffKey](t, res).Key
	require.NotEmpty(t, key)
	return key
}

func keyBody(key string) map[string]any { return map[string]any{"key": key} }

func enterHR(t *testing.T, a *testkit.App, appToken string) handoffStep {
	t.Helper()
	res := post(t, a, enterHandoffPath, keyBody(newKey(t, a, myHandoffPath, appToken)))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	step := testkit.JSON[handoffStep](t, res)
	require.NotEmpty(t, step.Challenge)
	return step
}

func passwordAgeOf(t *testing.T, a *testkit.App, token string) (age time.Duration) {
	t.Helper()
	sum := sha256.Sum256([]byte(token))
	require.NoError(t, a.Owner.QueryRow(t.Context(),
		`SELECT now() - password_at FROM sessions WHERE token_hash = $1`, sum[:]).Scan(&age))
	return age
}

// AC11, BR8, BR9.
func TestAnHRSessionOpensTheEmployeeAppWithoutAPassword(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	agePassword(t, a, p.accountID, "2 hours")
	key := newKey(t, a, hrHandoffPath, factor.session.Token)
	sum := sha256.Sum256([]byte(key))
	var life time.Duration
	var target string
	require.NoError(t, a.Owner.QueryRow(t.Context(),
		`SELECT expires_at - created_at, audience FROM handoff_keys WHERE token_hash = $1`, sum[:]).Scan(&life, &target))
	require.InDelta(t, float64(time.Minute), float64(life), float64(time.Second))
	require.Equal(t, "employee", target)

	session := requireSignedIn(t, post(t, a, employeeHandoffPath, keyBody(key)))

	require.Nil(t, session.ExpiresAt)
	require.InDelta(t, float64(2*time.Hour), float64(passwordAgeOf(t, a, session.Token)), float64(time.Minute))
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: mySessionPath, Token: session.Token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_in' AND account_id = $1
		AND details->>'way' = 'handoff' AND details->>'audience' = 'employee'`, p.accountID))
}

// AB9, D12.
func TestAHandoffKeyWorksOnceAndOnlyForItsAppAndForOneMinute(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	hr := enroll(t, a, p).session.Token
	key := newKey(t, a, hrHandoffPath, hr)

	requireRefused(t, post(t, a, enterHandoffPath, keyBody(key)))
	requireSignedIn(t, post(t, a, employeeHandoffPath, keyBody(key)))
	requireRefused(t, post(t, a, employeeHandoffPath, keyBody(key)))

	late := newKey(t, a, hrHandoffPath, hr)
	run(t, a.DB, `UPDATE handoff_keys SET expires_at = now() - interval '1 second' WHERE used_at IS NULL`)
	requireRefused(t, post(t, a, employeeHandoffPath, keyBody(late)))
	requireRefused(t, post(t, a, employeeHandoffPath, keyBody("tidak-ada")))
}

func TestOneKeyTenTimesAtOnceMakesOneSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	hr := enroll(t, a, p).session.Token
	key := newKey(t, a, hrHandoffPath, hr)
	before := sessionsOf(t, a, p.accountID)

	statuses := whileTheAccountIsLocked(t, a, p.accountID, 10, 10, func(int) int {
		return post(t, a, employeeHandoffPath, keyBody(key)).Status
	})

	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusUnauthorized: 9}, statuses)
	require.Equal(t, before+1, sessionsOf(t, a, p.accountID))
}

// A key lives only as long as the session that made it, and as the right to open the other app.
func TestAKeyDiesWithItsSessionAndWithTheRightToTheOtherApp(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, change := range map[string]string{
		"signed out":     `UPDATE sessions SET revoked_at = now() WHERE account_id = $1`,
		"idle too long":  `UPDATE sessions SET last_seen_at = now() - interval '31 minutes' WHERE account_id = $1`,
		"past its end":   `UPDATE sessions SET expires_at = created_at + interval '1 microsecond' WHERE account_id = $1`,
		"account closed": `UPDATE accounts SET status = 'closed' WHERE id = $1`,
		"employee inactive": `UPDATE employee_periods SET last_day = '2020-01-31', end_reason = 'resigned', ends_at = now()
			WHERE employee_id = (SELECT employee_id FROM account_employees WHERE account_id = $1)`,
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			key := newKey(t, a, hrHandoffPath, enroll(t, a, p).session.Token)
			before := sessionsOf(t, a, p.accountID)
			run(t, a.DB, change, p.accountID)

			requireRefused(t, post(t, a, employeeHandoffPath, keyBody(key)))

			require.Equal(t, before, sessionsOf(t, a, p.accountID))
		})
	}
}

func TestAKeyForTheHRAppDiesWithItsSessionAndTheRole(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, change := range map[string]string{
		"signed out":    `UPDATE sessions SET revoked_at = now() WHERE account_id = $1`,
		"role taken":    `DELETE FROM account_company_roles WHERE account_id = $1`,
		"idle too long": `UPDATE sessions SET last_seen_at = now() - interval '31 days' WHERE account_id = $1`,
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			key := newKey(t, a, myHandoffPath, appSession(t, a, p))
			run(t, a.DB, change, p.accountID)

			requireRefused(t, post(t, a, enterHandoffPath, keyBody(key)))

			require.Zero(t, challengesOf(t, a, p.accountID))
		})
	}
}

// AC12: the password of the employee app is young, so the code is enough.
func TestAYoungPasswordOpensTheHRAppWithTheCodeAlone(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	phone := appSession(t, a, p)
	agePassword(t, a, p.accountID, "2 hours")

	step := enterHR(t, a, phone)

	require.Equal(t, "code", step.Next)
	require.False(t, step.NeedsPassword)
	session := requireSignedIn(t, post(t, a, codePath, codeBody(step.Challenge, codeNow(t, factor.secret))))
	require.InDelta(t, float64(2*time.Hour), float64(passwordAgeOf(t, a, session.Token)), float64(time.Minute))
}

// AC13, AB2: after eight hours the finder of an unlocked phone needs the password too.
func TestAnOldPasswordIsAskedAgainWithTheCode(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	phone := appSession(t, a, p)
	agePassword(t, a, p.accountID, "9 hours")
	step := enterHR(t, a, phone)
	require.True(t, step.NeedsPassword)
	before := sessionsOf(t, a, p.accountID)

	requireRefused(t, post(t, a, codePath, codeBody(step.Challenge, codeNow(t, factor.secret))))
	requireRefused(t, post(t, a, codePath,
		map[string]any{"challenge": step.Challenge, "code": codeNow(t, factor.secret), "password": wrongPassword}))
	requireRefused(t, post(t, a, codePath,
		map[string]any{"challenge": step.Challenge, "password": goodPassword}))
	require.Equal(t, before, sessionsOf(t, a, p.accountID))

	session := requireSignedIn(t, post(t, a, codePath,
		map[string]any{"challenge": step.Challenge, "code": codeNow(t, factor.secret), "password": goodPassword}))

	require.InDelta(t, 0, float64(passwordAgeOf(t, a, session.Token)), float64(time.Minute))
}

// The age of 8 hours is the edge of BR9.
func TestThePasswordIsAskedFromEightHoursOn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	enroll(t, a, p)
	phone := appSession(t, a, p)

	agePassword(t, a, p.accountID, "7 hours 59 minutes")
	require.False(t, enterHR(t, a, phone).NeedsPassword)
	agePassword(t, a, p.accountID, "8 hours 1 minute")
	require.True(t, enterHR(t, a, phone).NeedsPassword)
}

// A setup always needs a fresh password, also when the password is young.
func TestASetupFromTheEmployeeAppNeedsThePassword(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	step := enterHR(t, a, appSession(t, a, p))
	require.Equal(t, "setup", step.Next)
	require.True(t, step.NeedsPassword)
	secret := setUp(t, a, step.Challenge).Secret

	requireRefused(t, post(t, a, confirmPath, codeBody(step.Challenge, codeNow(t, secret))))
	require.Equal(t, 1, sessionsOf(t, a, p.accountID))
	body := codeBody(step.Challenge, codeNow(t, secret))
	body["password"] = goodPassword
	res := post(t, a, confirmPath, body)

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	done := testkit.JSON[setupDone](t, res)
	require.Len(t, done.RecoveryCodes, 10)
	require.InDelta(t, 0, float64(passwordAgeOf(t, a, done.Token)), float64(time.Minute))
}

// AC32, BR24: the key and the device alone open nothing; the password alone finishes it.
func TestAHandoffOnATrustedDeviceStillNeedsSomethingTyped(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	sari, rina := newHRPerson(t, a), newHRPerson(t, a)
	laptop := trustDevice(t, a, sari, enroll(t, a, sari))
	theirs := trustDevice(t, a, rina, enroll(t, a, rina))
	phone := appSession(t, a, sari)
	agePassword(t, a, sari.accountID, "2 hours")
	step := enterHR(t, a, phone)
	before := sessionsOf(t, a, sari.accountID)

	for name, body := range map[string]map[string]any{
		"neither":                    {},
		"device alone":               {"device_token": laptop.device},
		"password without a device":  {"password": goodPassword},
		"wrong password with device": {"password": wrongPassword, "device_token": laptop.device},
		"device of another Account":  {"password": goodPassword, "device_token": theirs.device},
	} {
		t.Run(name, func(t *testing.T) {
			body["challenge"] = enterHR(t, a, phone).Challenge
			requireRefused(t, post(t, a, codePath, body))
		})
	}
	require.Equal(t, before, sessionsOf(t, a, sari.accountID))

	session := requireSignedIn(t, post(t, a, codePath,
		map[string]any{"challenge": step.Challenge, "password": goodPassword, "device_token": laptop.device}))

	require.InDelta(t, 0, float64(passwordAgeOf(t, a, session.Token)), float64(time.Minute))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_in' AND account_id = $1
		AND details->>'way' = 'trusted_device'`, sari.accountID))
}

// BR18: a password at the code step counts like a code, over every started sign-in.
func TestTenWrongPasswordsAtTheCodeStepMakeTheNextOneWait(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	phone := appSession(t, a, p)
	agePassword(t, a, p.accountID, "9 hours")
	steps := []handoffStep{enterHR(t, a, phone), enterHR(t, a, phone), enterHR(t, a, phone)}
	guess := func(challenge, password string) testkit.Response {
		return post(t, a, codePath,
			map[string]any{"challenge": challenge, "code": codeNow(t, factor.secret), "password": password})
	}
	for _, step := range steps[:2] {
		for range 5 {
			requireRefused(t, guess(step.Challenge, wrongPassword))
		}
	}

	testkit.RequireError(t, guess(steps[2].Challenge, goodPassword), http.StatusTooManyRequests, apierror.CodeRateLimited)
}

func TestAnAccountWithoutTheOtherAppGetsNoKey(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	noRole := newPerson(t, a)
	testkit.RequireError(t, askKey(t, a, myHandoffPath, appSession(t, a, noRole)),
		http.StatusForbidden, apierror.CodePermissionDenied)

	noEmployee := a.HR(t, a.NewCompany(t))
	testkit.RequireError(t, askKey(t, a, hrHandoffPath, noEmployee.Token),
		http.StatusForbidden, apierror.CodePermissionDenied)

	inactive := newHRPerson(t, a)
	session := enroll(t, a, inactive).session.Token
	a.EndEmployment(t, inactive.employeeID)
	testkit.RequireError(t, askKey(t, a, hrHandoffPath, session), http.StatusForbidden, apierror.CodePermissionDenied)

	require.Zero(t, a.Count(t, `SELECT count(*) FROM handoff_keys`))
}

// The matrix of T02 for the two operations that make a key.
func handoffIssueRow(path string, who audience) row {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t)
		p := newHRPerson(t, a)
		var token string
		if who == hrAudience {
			token = enroll(t, a, p).session.Token
		} else {
			token = appSession(t, a, p)
		}

		newKey(t, a, path, token)
		testkit.RequireError(t, askKey(t, a, path, ""), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		other := sessionFor(t, a, hrAudience+employeeAudience-who)
		testkit.RequireError(t, askKey(t, a, path, other.Token), http.StatusUnauthorized, apierror.CodeUnauthenticated)
	}
}

// limitedAfterAHundredUnknownKeys fills the limit of the client, which every step of a sign-in shares.
func limitedAfterAHundredUnknownKeys(path string) func(t *testing.T) {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t)

		statuses := statusesOf(100, func(int) int { return post(t, a, path, keyBody("tidak-ada")).Status })

		require.Equal(t, map[int]int{http.StatusUnauthorized: 100}, statuses)
		testkit.RequireError(t, post(t, a, path, keyBody("tidak-ada")),
			http.StatusTooManyRequests, apierror.CodeRateLimited)
	}
}

// S03, S28, S30: neither the log nor the audit rows hold a key, a device token, or a password.
func TestTheHandoffAndTheDeviceLogNoSecretValue(t *testing.T) {
	logged := captureLog(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	laptop := trustDevice(t, a, p, enroll(t, a, p))
	key := newKey(t, a, hrHandoffPath, laptop.session.Token)
	phone := requireSignedIn(t, post(t, a, employeeHandoffPath, keyBody(key))).Token
	enterWithDevice(t, a, p.username, laptop.device)
	back := newKey(t, a, myHandoffPath, phone)
	require.Equal(t, http.StatusOK, post(t, a, enterHandoffPath, keyBody(back)).Status)
	requireRefused(t, post(t, a, enterHandoffPath, keyBody(back)))

	var audit string
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT coalesce(string_agg(details::text, ' '), '') FROM audit_logs`).
		Scan(&audit))
	for _, secret := range []string{laptop.device, key, back, phone, goodPassword, deviceLabel} {
		require.NotContains(t, logged(), secret)
		require.NotContains(t, audit, secret)
	}
}

// N2: a password change that runs first refuses the step that checked the old password.
func TestAPasswordChangeThatWinsTheAccountRowRefusesTheCodeStep(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	phone := appSession(t, a, p)
	agePassword(t, a, p.accountID, "9 hours")
	step := enterHR(t, a, phone)
	before := sessionsOf(t, a, p.accountID)
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `UPDATE accounts SET password_hash = 'changed' WHERE id = $1`, p.accountID)
	require.NoError(t, err)
	body := map[string]any{"challenge": step.Challenge, "code": codeNow(t, factor.secret), "password": goodPassword}
	answer := make(chan testkit.Response, 1)
	go func() { answer <- post(t, a, codePath, body) }()

	a.WaitForLockWaiters(t, 1)
	require.NoError(t, holder.Commit(t.Context()))

	requireRefused(t, <-answer)
	require.Equal(t, before, sessionsOf(t, a, p.accountID))
}

// The key names its app, also when the session that made it would fit another one.
func TestAKeyOpensOnlyTheAppThatItNames(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	key := newKey(t, a, myHandoffPath, appSession(t, a, p))
	run(t, a.DB, `UPDATE handoff_keys SET audience = 'employee'`)

	requireRefused(t, post(t, a, enterHandoffPath, keyBody(key)))

	require.Zero(t, challengesOf(t, a, p.accountID))
}
