package auth_test

import (
	"net/http"
	"strings"
	"testing"
	"uuid"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// accessRows is the part of the matrix (T02) for the access of another Account: success, 401 without a session,
// 401 with the other audience, 403 without the key, and 404.
func accessRows() map[string]row {
	rows := map[string]row{
		"POST " + redeemPath: publicRow(publicCases{
			success:     TestARedeemedLinkSetsThePasswordAndEndsEverySession,
			refusal:     TestEveryDeadLinkHasTheSameAnswer,
			invalid:     TestABadRedeemBodyIsRefused,
			limited:     TestTheTwentyFirstRedeemOfOneClientWaits,
			unavailable: TestARedeemWithoutALimiterAnswers503,
		}),
	}
	for _, prefix := range []string{"/hr/accounts/{id}", "/hr/group/accounts/{id}"} {
		actors := companyActors
		if strings.HasPrefix(prefix, "/hr/group/") {
			actors = groupActors
		}
		rows["GET "+prefix+"/access"] = keyedRow(http.MethodGet, "/access", actors, http.StatusOK)
		rows["POST "+prefix+"/access-link"] = keyedRow(http.MethodPost, "/access-link", actors, http.StatusCreated)
		rows["POST "+prefix+"/access-link/void"] = keyedRow(http.MethodPost, "/access-link/void", actors, http.StatusNoContent)
		rows["POST "+prefix+"/sessions/end"] = keyedRow(http.MethodPost, "/sessions/end", actors, http.StatusNoContent)
	}
	reset := "POST /hr/group/accounts/{id}" + factorResetEnding
	rows[reset] = keyedRow(http.MethodPost, factorResetEnding, resetActors, http.StatusNoContent)
	return rows
}

func resetActors(t *testing.T, a *testkit.App, _ uuid.UUID) (allowed, without caller) {
	t.Helper()
	// The access key alone does not open the reset.
	return resetter(t, a), groupHR(t, a)
}

// actorsOf makes the two actors of one route: with the key and without it.
type actorsOf func(t *testing.T, a *testkit.App, companyID uuid.UUID) (allowed, without caller)

func companyActors(t *testing.T, a *testkit.App, companyID uuid.UUID) (allowed, without caller) {
	t.Helper()
	return companyHR(t, a, companyID), caller{session: a.HR(t, companyID), companyID: companyID}
}

func groupActors(t *testing.T, a *testkit.App, _ uuid.UUID) (allowed, without caller) {
	t.Helper()
	return groupHR(t, a), caller{session: a.Group(t)}
}

func keyedRow(method, ending string, actors actorsOf, success int) row {
	return func(t *testing.T) {
		a := testkit.NewApp(t)
		p := newPerson(t, a)
		allowed, without := actors(t, a, p.companyID)
		if ending == "/access-link/void" {
			requireIssued(t, allowed.issue(t, a, p.accountID))
		}
		call := func(c caller, token string, target uuid.UUID) testkit.Response {
			return a.Do(t, testkit.Request{Method: method, Path: allowed.path(target, ending), Token: token, CompanyID: c.companyID})
		}
		t.Run("401 without a session", func(t *testing.T) {
			testkit.RequireError(t, call(allowed, "", p.accountID), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		})
		t.Run("401 with the other audience", func(t *testing.T) {
			other := sessionFor(t, a, employeeAudience)
			testkit.RequireError(t, call(allowed, other.Token, p.accountID), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		})
		t.Run("403 without the key", func(t *testing.T) {
			testkit.RequireError(t, call(without, without.session.Token, p.accountID), http.StatusForbidden, apierror.CodePermissionDenied)
		})
		t.Run("404", func(t *testing.T) {
			testkit.RequireError(t, call(allowed, allowed.session.Token, uuid.NewV7()), http.StatusNotFound, apierror.CodeNotFound)
		})
		t.Run("success", func(t *testing.T) {
			res := call(allowed, allowed.session.Token, p.accountID)
			if res.Status != success {
				t.Fatalf("status %d, want %d: %s", res.Status, success, res.Body)
			}
		})
	}
}
