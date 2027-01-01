package auth_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

func replaceCodes(t *testing.T, a *testkit.App, token, code string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{
		Method: http.MethodPost, Path: recoveryCodesPath, Token: token, Body: map[string]any{"code": code},
	})
}

func requireWrongCode(t *testing.T, res testkit.Response) {
	t.Helper()
	body := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Len(t, body.Details, 1)
	require.Equal(t, "code", body.Details[0].Path)
}

func TestARightCodeReplacesTheRecoveryCodesAndTheOldOnesStop(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)

	res := replaceCodes(t, a, factor.session.Token, codeNow(t, factor.secret))

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	fresh := testkit.JSON[newCodes](t, res).RecoveryCodes
	require.Len(t, uniqueOf(fresh), 10)
	require.NotEqual(t, factor.recoveryCodes, fresh)
	require.Equal(t, 10, a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, p.accountID))
	requireRefused(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, factor.recoveryCodes[1])))
	requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, fresh[1])))
	require.Equal(t, []string{"auth.second_factor_set", "auth.recovery_codes_replaced"}, a.AuditActions(t, p.accountID))
}

func TestAWrongCodeReplacesNoRecoveryCode(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	before := factorRow(t, a, p.accountID)
	used := codeNow(t, factor.secret)
	requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, used)))

	for name, code := range map[string]string{
		"wrong":           wrongCodeFor(t, factor.secret),
		"used":            used,
		"a recovery code": factor.recoveryCodes[0],
	} {
		t.Run(name, func(t *testing.T) {
			requireWrongCode(t, replaceCodes(t, a, factor.session.Token, code))
		})
	}

	require.Equal(t, before, factorRow(t, a, p.accountID))
	require.Zero(t, auditCount(t, a, "auth.recovery_codes_replaced"))
}

func TestOneCodeTenTimesAtOnceReplacesTheRecoveryCodesOnce(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	code := codeNow(t, factor.secret)

	statuses := whileTheAccountIsLocked(t, a, p.accountID, 10, 10, func(int) int {
		return replaceCodes(t, a, factor.session.Token, code).Status
	})

	require.Equal(t, map[int]int{http.StatusOK: 1, http.StatusUnprocessableEntity: 9}, statuses)
	require.Equal(t, 10, a.Count(t, `SELECT count(*) FROM recovery_codes WHERE account_id = $1`, p.accountID))
	require.Equal(t, 1, auditCount(t, a, "auth.recovery_codes_replaced"))
}

func TestTenWrongCodesStopTheNewRecoveryCodes(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)

	for range 10 {
		requireWrongCode(t, replaceCodes(t, a, factor.session.Token, wrongCodeFor(t, factor.secret)))
	}

	testkit.RequireError(t, replaceCodes(t, a, factor.session.Token, codeNow(t, factor.secret)),
		http.StatusTooManyRequests, apierror.CodeRateLimited)
	// The same counter stands before the code step, so neither way gives more guesses (BR18).
	testkit.RequireError(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, codeNow(t, factor.secret))),
		http.StatusTooManyRequests, apierror.CodeRateLimited)
}

func TestNewRecoveryCodesWithoutALimiterAnswer503(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	session := a.HR(t, a.NewCompany(t))

	testkit.RequireError(t, replaceCodes(t, a, session.Token, "123456"),
		http.StatusServiceUnavailable, apierror.CodeUnavailable)
}

func recoveryCodesAccess(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	testkit.RequireError(t, replaceCodes(t, a, "", "123456"), http.StatusUnauthorized, apierror.CodeUnauthenticated)
	employee := sessionFor(t, a, employeeAudience)
	testkit.RequireError(t, replaceCodes(t, a, employee.Token, "123456"),
		http.StatusUnauthorized, apierror.CodeUnauthenticated)
	// A session without a confirmed factor has no code to show.
	requireWrongCode(t, replaceCodes(t, a, sessionFor(t, a, hrAudience).Token, "123456"))
	res := replaceCodes(t, a, sessionFor(t, a, hrAudience).Token, "")
	testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}
