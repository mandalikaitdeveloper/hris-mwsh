package auth_test

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// AC4.
func TestTheRightPasswordAsksForTheCodeAndOpensNoSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	enroll(t, a, p)
	before := sessionsOf(t, a, p.accountID)

	step := startHR(t, a, p)

	require.Equal(t, "code", step.Next)
	require.Equal(t, before, sessionsOf(t, a, p.accountID))
	testkit.RequireError(t, a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: step.Challenge}),
		http.StatusUnauthorized, apierror.CodeUnauthenticated)
	sum := sha256.Sum256([]byte(step.Challenge))
	var kind string
	var life time.Duration
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT kind, expires_at - created_at FROM sign_in_challenges WHERE token_hash = $1 AND account_id = $2`,
		sum[:], p.accountID).Scan(&kind, &life))
	require.Equal(t, "code", kind)
	require.InDelta(t, float64(10*time.Minute), float64(life), float64(time.Second))
}

// AC6.
func TestTheFirstHRSignInOpensOnlyTheSetupAndEndsWithASessionAndTenCodes(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	step := startHR(t, a, p)
	require.Equal(t, "setup", step.Next)
	require.Zero(t, sessionsOf(t, a, p.accountID))
	requireRefused(t, post(t, a, codePath, codeBody(step.Challenge, "123456")))

	factor := setUp(t, a, step.Challenge)
	require.Regexp(t, `^[A-Z2-7]{32}$`, factor.Secret)
	require.True(t, strings.HasPrefix(factor.OtpauthURL, "otpauth://totp/HRIS:"+strings.ToUpper(p.username)+"?"), factor.OtpauthURL)
	require.Contains(t, factor.OtpauthURL, "secret="+factor.Secret)
	done := confirmSetup(t, a, step.Challenge, factor.Secret)

	require.Len(t, done.RecoveryCodes, 10)
	require.Len(t, uniqueOf(done.RecoveryCodes), 10)
	require.WithinDuration(t, time.Now().Add(12*time.Hour), *done.ExpiresAt, time.Minute)
	require.WithinDuration(t, time.Now().Add(30*time.Minute), done.IdleEndsAt, time.Minute)
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: done.Token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, 10, a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, p.accountID))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM second_factors
		WHERE account_id = $1 AND confirmed_at IS NOT NULL AND last_step IS NOT NULL AND position($2::bytea in secret) = 0`,
		p.accountID, []byte(factor.Secret)))

	require.Equal(t, []string{"auth.second_factor_set"}, a.AuditActions(t, p.accountID))
	var session uuid.UUID
	var details string
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT entity_id, details::text FROM audit_logs WHERE action = 'auth.sign_in' AND account_id = $1`,
		p.accountID).Scan(&session, &details))
	require.JSONEq(t, `{"audience":"hr","way":"code"}`, details)
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM sessions WHERE id = $1 AND audience = 'hr'`, session))
}

func uniqueOf(values []string) map[string]bool {
	found := map[string]bool{}
	for _, value := range values {
		found[value] = true
	}
	return found
}

func TestASecondSetupCallReplacesTheUnconfirmedSecret(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	challenge := startHR(t, a, p).Challenge
	first := setUp(t, a, challenge)

	second := setUp(t, a, challenge)

	require.NotEqual(t, first.Secret, second.Secret)
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM second_factors WHERE account_id = $1`, p.accountID))
	if codeNow(t, first.Secret) != codeNow(t, second.Secret) {
		requireRefused(t, post(t, a, confirmPath, codeBody(challenge, codeNow(t, first.Secret))))
	}
	require.Len(t, confirmSetup(t, a, challenge, second.Secret).RecoveryCodes, 10)
}

// A setup challenge of an Account with a confirmed factor would replace the factor of the owner.
func TestASetupChallengeDoesNothingAfterTheFactorIsConfirmed(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	early, late := startHR(t, a, p).Challenge, startHR(t, a, p).Challenge
	secret := setUp(t, a, early).Secret
	confirmSetup(t, a, early, secret)
	forgetStep(t, a, p.accountID)
	stored := factorRow(t, a, p.accountID)

	requireRefused(t, post(t, a, setupPath, challengeBody(late)))
	requireRefused(t, post(t, a, confirmPath, codeBody(late, codeNow(t, secret))))
	requireRefused(t, post(t, a, codePath, codeBody(late, codeNow(t, secret))))

	require.Equal(t, stored, factorRow(t, a, p.accountID))
	require.Equal(t, 1, sessionsOf(t, a, p.accountID))
	require.Equal(t, 1, auditCount(t, a, "auth.second_factor_set"))
}

func factorRow(t *testing.T, a *testkit.App, accountID uuid.UUID) (row string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT encode(secret, 'hex') || ' ' || confirmed_at::text || ' ' ||
		       (SELECT string_agg(encode(code_hash, 'hex'), ',' ORDER BY code_hash) FROM recovery_codes WHERE account_id = $1)
		FROM second_factors WHERE account_id = $1`, accountID).Scan(&row))
	return row
}

// N2: both confirms wait at the Account row, so they overlap for certain.
func TestTwoSetupsAtTheSameTimeMakeOneFactorAndOneSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	challenges := []string{startHR(t, a, p).Challenge, startHR(t, a, p).Challenge}
	setUp(t, a, challenges[0])
	code := codeNow(t, setUp(t, a, challenges[1]).Secret)

	statuses := whileTheAccountIsLocked(t, a, p.accountID, 2, 2, func(i int) int {
		return post(t, a, confirmPath, codeBody(challenges[i], code)).Status
	})

	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusUnauthorized: 1}, statuses)
	require.Equal(t, 1, sessionsOf(t, a, p.accountID))
	require.Equal(t, 10, a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, p.accountID))
	require.Equal(t, 1, auditCount(t, a, "auth.second_factor_set"))
}

// whileTheAccountIsLocked starts the calls, waits until waiters of them stand at the lock, and lets them go.
func whileTheAccountIsLocked(
	t *testing.T, a *testkit.App, accountID uuid.UUID, count, waiters int, call func(i int) int,
) map[int]int {
	t.Helper()
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, accountID)
	require.NoError(t, err)
	answer := make(chan map[int]int, 1)
	go func() { answer <- statusesOf(count, call) }()

	a.WaitForLockWaiters(t, waiters)
	require.NoError(t, holder.Commit(t.Context()))

	return <-answer
}

func TestACodeOpensAnHRSessionWithTheTimeOfThePassword(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenge := startHR(t, a, p).Challenge
	run(t, a.DB, `UPDATE sign_in_challenges SET password_at = now() - interval '1 hour' WHERE used_at IS NULL`)

	res := post(t, a, codePath, codeBody(challenge, codeNow(t, factor.secret)))

	session := requireSignedIn(t, res)
	sum := sha256.Sum256([]byte(session.Token))
	var id uuid.UUID
	var audience string
	var passwordAge time.Duration
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT id, audience, now() - password_at FROM sessions WHERE token_hash = $1 AND account_id = $2`,
		sum[:], p.accountID).Scan(&id, &audience, &passwordAge))
	require.Equal(t, "hr", audience)
	require.InDelta(t, float64(time.Hour), float64(passwordAge), float64(time.Minute))
	require.Equal(t, []string{"auth.sign_in"}, a.AuditActions(t, id))
	requireRefused(t, post(t, a, codePath, codeBody(challenge, codeNow(t, factor.secret))))
	// A finished sign-in is over, also for a code that was never used.
	requireRefused(t, post(t, a, codePath, codeBody(challenge, factor.recoveryCodes[0])))
}

// AC5.
func TestACodeThatWasUsedIsRefused(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	code := codeNow(t, factor.secret)
	requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, code)))
	before := sessionsOf(t, a, p.accountID)

	requireRefused(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, code)))

	require.Equal(t, before, sessionsOf(t, a, p.accountID))
}

// T07: one code, ten calls. The challenges differ, so only the stored time step stands between them.
func TestOneCodeOnTenChallengesAtOnceMakesOneSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenges := make([]string, 10)
	for i := range challenges {
		challenges[i] = startHR(t, a, p).Challenge
	}
	before := sessionsOf(t, a, p.accountID)
	code := codeNow(t, factor.secret)

	statuses := whileTheAccountIsLocked(t, a, p.accountID, 10, 10, func(i int) int {
		return post(t, a, codePath, codeBody(challenges[i], code)).Status
	})

	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusUnauthorized: 9}, statuses)
	require.Equal(t, before+1, sessionsOf(t, a, p.accountID))
}

func TestOneChallengeTenTimesAtOnceMakesOneSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenge := startHR(t, a, p).Challenge
	before := sessionsOf(t, a, p.accountID)
	code := codeNow(t, factor.secret)

	// Five calls get an attempt of the challenge; the other five end before the lock.
	statuses := whileTheAccountIsLocked(t, a, p.accountID, 10, 5, func(int) int {
		return post(t, a, codePath, codeBody(challenge, code)).Status
	})

	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusUnauthorized: 9}, statuses)
	require.Equal(t, before+1, sessionsOf(t, a, p.accountID))
}

// AC7.
func TestARecoveryCodeWorksOnce(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	// As a person types it from paper.
	typed := strings.ToLower(strings.ReplaceAll(factor.recoveryCodes[0], "-", " "))

	session := requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, typed)))

	requireRefused(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, factor.recoveryCodes[0])))
	require.Equal(t, 9, a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, p.accountID))
	sum := sha256.Sum256([]byte(session.Token))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN sessions s ON s.id = l.entity_id
		WHERE s.token_hash = $1 AND l.action = 'auth.sign_in' AND l.details->>'way' = 'recovery_code'`, sum[:]))
}

// AB6.
func TestFiveWrongCodesEndTheStartedSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenge := startHR(t, a, p).Challenge
	before := sessionsOf(t, a, p.accountID)
	enrolmentAttempts := attemptsOf(t, a, p.accountID)

	for range 5 {
		requireRefused(t, post(t, a, codePath, codeBody(challenge, wrongCodeFor(t, factor.secret))))
	}

	requireRefused(t, post(t, a, codePath, codeBody(challenge, codeNow(t, factor.secret))))
	requireRefused(t, post(t, a, codePath, codeBody(challenge, factor.recoveryCodes[0])))
	require.Equal(t, enrolmentAttempts+5, attemptsOf(t, a, p.accountID))
	require.Equal(t, before, sessionsOf(t, a, p.accountID))
	requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, codeNow(t, factor.secret))))
}

func TestAWrongSetupCodeCountsToo(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	challenge := startHR(t, a, p).Challenge
	secret := setUp(t, a, challenge).Secret

	for range 5 {
		requireRefused(t, post(t, a, confirmPath, codeBody(challenge, wrongCodeFor(t, secret))))
	}

	requireRefused(t, post(t, a, confirmPath, codeBody(challenge, codeNow(t, secret))))
	requireRefused(t, post(t, a, setupPath, challengeBody(challenge)))
	require.Zero(t, sessionsOf(t, a, p.accountID))
}

// A fault after the check must not give the attempt back, else a fault would open unlimited guesses.
func TestAnAttemptStaysCountedWhenTheStepFails(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	enroll(t, a, p)
	challenge := startHR(t, a, p).Challenge
	before := attemptsOf(t, a, p.accountID)
	run(t, a.DB, `UPDATE second_factors SET secret = '\x01' WHERE account_id = $1`, p.accountID)

	testkit.RequireError(t, post(t, a, codePath, codeBody(challenge, "123456")),
		http.StatusInternalServerError, apierror.CodeInternal)

	require.Equal(t, before+1, attemptsOf(t, a, p.accountID))
}

// BR18: many challenges must not give unlimited codes.
func TestTenWrongCodesOfOneAccountAndClientMakeTheNextOneWait(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenges := []string{startHR(t, a, p).Challenge, startHR(t, a, p).Challenge, startHR(t, a, p).Challenge}
	const office, home = "192.0.2.10", "192.0.2.20"
	for _, challenge := range challenges[:2] {
		for range 5 {
			requireRefused(t, postFrom(t, a, office, codePath, codeBody(challenge, wrongCodeFor(t, factor.secret))))
		}
	}

	testkit.RequireError(t, postFrom(t, a, office, codePath, codeBody(challenges[2], codeNow(t, factor.secret))),
		http.StatusTooManyRequests, apierror.CodeRateLimited)

	requireSignedIn(t, postFrom(t, a, home, codePath, codeBody(challenges[2], codeNow(t, factor.secret))))
}

func TestParallelWrongCodesDoNotPassTheAccountLimit(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenges := make([]string, 6)
	for i := range challenges {
		challenges[i] = startHR(t, a, p).Challenge
	}
	wrong := wrongCodeFor(t, factor.secret)

	statuses := statusesOf(30, func(i int) int {
		return post(t, a, codePath, codeBody(challenges[i%6], wrong)).Status
	})

	require.Equal(t, 20, statuses[http.StatusTooManyRequests], "statuses: %v", statuses)
	require.Equal(t, 10, statuses[http.StatusUnauthorized], "statuses: %v", statuses)
}

// AC14, AB7: every reason has one answer, and no challenge starts.
func TestEveryRefusedHRSignInHasTheSameAnswer(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	noRole := newPerson(t, a)
	wrong := newHRPerson(t, a)
	closed := newHRPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET status = 'closed' WHERE id = $1`, closed.accountID)
	noPassword := newHRPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, noPassword.accountID)

	for name, call := range map[string][2]string{
		"no role":          {noRole.username, goodPassword},
		"wrong password":   {wrong.username, wrongPassword},
		"unknown username": {"zzz", goodPassword},
		"closed account":   {closed.username, goodPassword},
		"no password yet":  {noPassword.username, goodPassword},
	} {
		t.Run(name, func(t *testing.T) {
			requireRefused(t, post(t, a, hrSignInPath, signInBody(call[0], call[1])))
		})
	}
	require.Zero(t, a.Count(t, `SELECT count(*) FROM sign_in_challenges`))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM sessions`))
}

func TestAGroupRoleAloneOpensTheHRSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	a.GiveGroupRole(t, p.accountID, permission.AccountSetupAccess)

	require.Equal(t, "setup", startHR(t, a, p).Next)
}

// AC39: the system role changes no rule of the sign-in.
func TestTheSystemRoleNeedsTheCodeToo(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	run(t, a.DB, `INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM group_roles WHERE is_system`,
		p.accountID)
	require.Equal(t, "setup", startHR(t, a, p).Next)
	enroll(t, a, p)
	before := sessionsOf(t, a, p.accountID)

	require.Equal(t, "code", startHR(t, a, p).Next)

	require.Equal(t, before, sessionsOf(t, a, p.accountID))
}

func TestAnOldPasswordHashIsReplacedAtTheHRSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	setPassword(t, a, p.accountID, auth.OldPasswordHash(goodPassword))

	startHR(t, a, p)

	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM accounts WHERE id = $1 AND password_hash LIKE '%$m=65536,t=3,p=4$%'`, p.accountID))
}

// N2: the challenge is made under the lock of the Account row, so a change that runs first refuses it.
func TestAChangeThatWinsTheAccountRowRefusesTheRunningHRSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `UPDATE accounts SET password_hash = 'changed' WHERE id = $1`, p.accountID)
	require.NoError(t, err)
	answer := make(chan testkit.Response, 1)
	go func() { answer <- post(t, a, hrSignInPath, signInBody(p.username, goodPassword)) }()

	a.WaitForLockWaiters(t, 1)
	require.NoError(t, holder.Commit(t.Context()))

	requireRefused(t, <-answer)
	require.Zero(t, challengesOf(t, a, p.accountID))
}

// A challenge that waited meets the Account as it is now.
func TestAStartedSignInDoesNotOutliveItsConditions(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, change := range map[string]string{
		"account closed":  `UPDATE accounts SET status = 'closed' WHERE id = $1`,
		"role taken away": `DELETE FROM account_company_roles WHERE account_id = $1`,
		"expired": `UPDATE sign_in_challenges SET expires_at = now() - interval '1 second'
		            WHERE account_id = $1 AND used_at IS NULL`,
		"needs the password": `UPDATE sign_in_challenges SET needs_password = true WHERE account_id = $1 AND used_at IS NULL`,
	} {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			factor := enroll(t, a, p)
			challenge := startHR(t, a, p).Challenge
			before := sessionsOf(t, a, p.accountID)
			run(t, a.DB, change, p.accountID)

			requireRefused(t, post(t, a, codePath, codeBody(challenge, codeNow(t, factor.secret))))

			require.Equal(t, before, sessionsOf(t, a, p.accountID))
		})
	}
}

func TestAnExpiredSetupChallengeGivesNoSecret(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	challenge := startHR(t, a, p).Challenge
	run(t, a.DB, `UPDATE sign_in_challenges SET expires_at = now() - interval '1 second'`)

	requireRefused(t, post(t, a, setupPath, challengeBody(challenge)))

	require.Zero(t, a.Count(t, `SELECT count(*) FROM second_factors`))
}

// Ten failures of the password step count in the same limit as those of the employee app (BR18).
func TestTenFailedHRSignInsMakeTheNextOneWait(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)

	for range 10 {
		requireRefused(t, post(t, a, hrSignInPath, signInBody(p.username, wrongPassword)))
	}

	testkit.RequireError(t, post(t, a, hrSignInPath, signInBody(p.username, goodPassword)),
		http.StatusTooManyRequests, apierror.CodeRateLimited)
	require.Zero(t, challengesOf(t, a, p.accountID))
}

// limitedAfterAHundredUnknownChallenges fills the limit of the client, which every step of a sign-in shares.
func limitedAfterAHundredUnknownChallenges(path string, body map[string]any) func(t *testing.T) {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t)

		statuses := statusesOf(100, func(i int) int {
			other := map[string]any{}
			for key, value := range body {
				other[key] = value
			}
			other["challenge"] = "tidak-ada-" + strconv.Itoa(i)
			return post(t, a, path, other).Status
		})

		require.Equal(t, map[int]int{http.StatusUnauthorized: 100}, statuses)
		testkit.RequireError(t, post(t, a, path, body), http.StatusTooManyRequests, apierror.CodeRateLimited)
	}
}

func withoutRedis(path string, body map[string]any) func(t *testing.T) {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t, testkit.WithRedisDown())

		testkit.RequireError(t, post(t, a, path, body), http.StatusServiceUnavailable, apierror.CodeUnavailable)

		require.Zero(t, a.Count(t, `SELECT count(*) FROM sessions`))
		require.Zero(t, a.Count(t, `SELECT count(*) FROM sign_in_challenges`))
	}
}

// refusedBodies checks that each wrong field is named.
func refusedBodies(path string, bodies map[string]map[string]any) func(t *testing.T) {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t)
		for field, body := range bodies {
			res := post(t, a, path, body)
			answer := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.NotEmpty(t, answer.Details)
			require.Equal(t, field, answer.Details[0].Path, "body: %s", res.Body)
		}
	}
}

func unknownChallengeIsRefused(path string, body map[string]any) func(t *testing.T) {
	return func(t *testing.T) {
		parallel(t)
		a := testkit.NewApp(t)

		requireRefused(t, post(t, a, path, body))
	}
}

// S03, S28, S30: the log and the audit rows hold no secret, code, challenge, or otpauth address.
func TestTheHRSignInLogsNoSecretValue(t *testing.T) {
	logged := captureLog(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	first := startHR(t, a, p).Challenge
	factor := setUp(t, a, first)
	setupCode := codeNow(t, factor.Secret)
	done := confirmSetup(t, a, first, factor.Secret)
	forgetStep(t, a, p.accountID)
	second := startHR(t, a, p).Challenge
	wrong := wrongCodeFor(t, factor.Secret)
	requireRefused(t, post(t, a, codePath, codeBody(second, wrong)))
	session := requireSignedIn(t, post(t, a, codePath, codeBody(second, done.RecoveryCodes[0])))

	var audit string
	require.NoError(t, a.Owner.QueryRow(t.Context(),
		`SELECT coalesce(string_agg(action || changed::text || details::text, ' '), '') FROM audit_logs`).Scan(&audit))
	require.Contains(t, logged(), `"msg":"sign-in attempt"`)
	require.Contains(t, logged(), `"audience":"hr"`)
	require.Contains(t, logged(), `"outcome":"invalid_credentials"`)
	secrets := []string{
		goodPassword, first, second, factor.Secret, factor.OtpauthURL, "otpauth", setupCode, wrong,
		done.Token, session.Token,
	}
	for _, secret := range append(secrets, done.RecoveryCodes...) {
		require.NotContains(t, logged(), `"`+secret+`"`)
		require.NotContains(t, audit, secret)
		if len(secret) > 10 {
			require.NotContains(t, logged(), secret)
		}
	}
}
