package auth_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// The matrix of T02 for this module. Each operation of the contract has one row, and the row runs its cases. A new
// operation takes a row of publicRow or sessionRow, or writes its own.

const contractFile = "../../../openapi.json"

type row func(t *testing.T)

// publicCases are the cases of a public operation (N9).
type publicCases struct {
	success, refusal, invalid, limited, unavailable func(t *testing.T)
}

func publicRow(c publicCases) row {
	return func(t *testing.T) {
		t.Run("success", c.success)
		t.Run("uniform refusal", c.refusal)
		t.Run("422", c.invalid)
		t.Run("429", c.limited)
		t.Run("503 without Redis", c.unavailable)
	}
}

type audience int

const (
	hrAudience audience = iota
	employeeAudience
)

// sessionFor makes a signed-in Account of the audience, with an Employee for the employee app.
func sessionFor(t *testing.T, a *testkit.App, who audience) testkit.Session {
	t.Helper()
	companyID := a.NewCompany(t)
	if who == hrAudience {
		return a.HR(t, companyID)
	}
	return a.Employee(t, companyID, a.NewEmployee(t, companyID))
}

// sessionRow covers an operation of the own Account: success, 401 without a session, 401 with the other audience.
// It has no key, so it has no 403.
func sessionRow(method, path string, who audience, success int) row {
	return func(t *testing.T) {
		a := testkit.NewApp(t)
		call := func(token string) testkit.Response {
			return a.Do(t, testkit.Request{Method: method, Path: path, Token: token})
		}
		t.Run("success", func(t *testing.T) {
			res := call(sessionFor(t, a, who).Token)
			require.Equal(t, success, res.Status, "body: %s", res.Body)
		})
		t.Run("401 without a session", func(t *testing.T) {
			testkit.RequireError(t, call(""), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		})
		t.Run("401 with the other audience", func(t *testing.T) {
			other := sessionFor(t, a, hrAudience+employeeAudience-who)
			testkit.RequireError(t, call(other.Token), http.StatusUnauthorized, apierror.CodeUnauthenticated)
		})
	}
}

func matrix() map[string]row {
	rows := map[string]row{
		"POST " + employeeSignInPath: publicRow(publicCases{
			success:     TestTheRightPasswordOpensAnEmployeeSessionWithoutACode,
			refusal:     TestEveryRefusalHasTheSameAnswer,
			invalid:     TestABadBodyIsRefusedByItsField,
			limited:     TestTenFailuresForOneNameAndClientMakeTheNextOneWait,
			unavailable: TestASignInWithoutALimiterAnswers503,
		}),
		// Sign-out is public and has no limit, so it has its own row: every token gets 204.
		"POST " + signOutPath: func(t *testing.T) {
			t.Run("live token of each audience, twice", TestSignOutEndsTheSessionOfEachAudienceOnce)
			t.Run("dead, malformed, and missing token", TestADeadMalformedOrMissingTokenIsFineAndChangesNothing)
		},
		"GET " + hrSessionPath: sessionRow(http.MethodGet, hrSessionPath, hrAudience, http.StatusOK),
		"GET " + mySessionPath: sessionRow(http.MethodGet, mySessionPath, employeeAudience, http.StatusOK),
		"POST " + hrSignInPath: publicRow(publicCases{
			success:     TestTheRightPasswordAsksForTheCodeAndOpensNoSession,
			refusal:     TestEveryRefusedHRSignInHasTheSameAnswer,
			invalid:     refusedBodies(hrSignInPath, map[string]map[string]any{"name": signInBody("", goodPassword)}),
			limited:     TestTenFailedHRSignInsMakeTheNextOneWait,
			unavailable: withoutRedis(hrSignInPath, signInBody("bds", goodPassword)),
		}),
		"POST " + codePath: publicRow(publicCases{
			success:     TestACodeOpensAnHRSessionWithTheTimeOfThePassword,
			refusal:     unknownChallengeIsRefused(codePath, codeBody("tidak-ada", "123456")),
			invalid:     refusedBodies(codePath, map[string]map[string]any{"code": codeBody("tidak-ada", "1")}),
			limited:     limitedAfterAHundredUnknownChallenges(codePath, codeBody("tidak-ada", "123456")),
			unavailable: withoutRedis(codePath, codeBody("tidak-ada", "123456")),
		}),
		"POST " + setupPath: publicRow(publicCases{
			success:     TestASecondSetupCallReplacesTheUnconfirmedSecret,
			refusal:     unknownChallengeIsRefused(setupPath, challengeBody("tidak-ada")),
			invalid:     refusedBodies(setupPath, map[string]map[string]any{"challenge": challengeBody("")}),
			limited:     limitedAfterAHundredUnknownChallenges(setupPath, challengeBody("tidak-ada")),
			unavailable: withoutRedis(setupPath, challengeBody("tidak-ada")),
		}),
		"POST " + confirmPath: publicRow(publicCases{
			success:     TestTheFirstHRSignInOpensOnlyTheSetupAndEndsWithASessionAndTenCodes,
			refusal:     unknownChallengeIsRefused(confirmPath, codeBody("tidak-ada", "123456")),
			invalid:     refusedBodies(confirmPath, map[string]map[string]any{"code": codeBody("tidak-ada", "1")}),
			limited:     limitedAfterAHundredUnknownChallenges(confirmPath, codeBody("tidak-ada", "123456")),
			unavailable: withoutRedis(confirmPath, codeBody("tidak-ada", "123456")),
		}),
		"POST " + recoveryCodesPath: func(t *testing.T) {
			t.Run("success", TestARightCodeReplacesTheRecoveryCodesAndTheOldOnesStop)
			t.Run("401 without a session, 401 with the other audience, 422", recoveryCodesAccess)
			t.Run("429", TestTenWrongCodesStopTheNewRecoveryCodes)
			t.Run("503 without Redis", TestNewRecoveryCodesWithoutALimiterAnswer503)
		},
		"GET " + devicesPath: sessionRow(http.MethodGet, devicesPath, hrAudience, http.StatusOK),
		"DELETE " + devicesPath + "/{id}": func(t *testing.T) {
			t.Run("success and 404 for another Account", TestTheOwnDevicesAreListedAndARemovedOneAsksForTheCodeAgain)
			t.Run("401 without a session, 401 with the other audience, 404, 422", deleteDeviceAccess)
		},
		"PUT " + hrPasswordPath:   passwordRow(hrPasswordPath, hrAudience),
		"PUT " + myPasswordPath:   passwordRow(myPasswordPath, employeeAudience),
		"POST " + hrEndOthersPath: sessionRow(http.MethodPost, hrEndOthersPath, hrAudience, http.StatusNoContent),
		"POST " + myEndOthersPath: sessionRow(http.MethodPost, myEndOthersPath, employeeAudience, http.StatusNoContent),
		"POST " + hrHandoffPath:   handoffIssueRow(hrHandoffPath, hrAudience),
		"POST " + myHandoffPath:   handoffIssueRow(myHandoffPath, employeeAudience),
		"POST " + employeeHandoffPath: publicRow(publicCases{
			success:     TestAnHRSessionOpensTheEmployeeAppWithoutAPassword,
			refusal:     TestAHandoffKeyWorksOnceAndOnlyForItsAppAndForOneMinute,
			invalid:     refusedBodies(employeeHandoffPath, map[string]map[string]any{"key": keyBody("")}),
			limited:     limitedAfterAHundredUnknownKeys(employeeHandoffPath),
			unavailable: withoutRedis(employeeHandoffPath, keyBody("tidak-ada")),
		}),
		"POST " + enterHandoffPath: publicRow(publicCases{
			success:     TestAYoungPasswordOpensTheHRAppWithTheCodeAlone,
			refusal:     TestAKeyForTheHRAppDiesWithItsSessionAndTheRole,
			invalid:     refusedBodies(enterHandoffPath, map[string]map[string]any{"key": keyBody("")}),
			limited:     limitedAfterAHundredUnknownKeys(enterHandoffPath),
			unavailable: withoutRedis(enterHandoffPath, keyBody("tidak-ada")),
		}),
	}
	maps.Copy(rows, accessRows())
	maps.Copy(rows, peopleRows())
	return rows
}

// passwordRow is the row of the own password of one app.
func passwordRow(path string, who audience) row {
	return func(t *testing.T) {
		t.Run("success", TestAPasswordChangeEndsTheOtherSessionsOfBothApps)
		t.Run("401 without a session, 401 with the other audience, 422", ownPasswordAccess(path, who))
		t.Run("429", TestTenWrongCurrentPasswordsMakeTheNextChangeWait)
		t.Run("503 without Redis", TestAPasswordChangeWithoutALimiterAnswers503)
	}
}

type contract struct {
	Paths map[string]map[string]struct {
		Tags []string `json:"tags"`
	} `json:"paths"`
}

func contractOperations(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(contractFile)
	require.NoError(t, err)
	var document contract
	require.NoError(t, json.Unmarshal(raw, &document))
	var found []string
	for path, item := range document.Paths {
		for method, operation := range item {
			if slices.Contains(operation.Tags, "auth") {
				found = append(found, strings.ToUpper(method)+" "+path)
			}
		}
	}
	return found
}

func TestEveryOperationOfTheContractHasItsMatrixRow(t *testing.T) {
	rows := matrix()
	declared := make([]string, 0, len(rows))
	for name := range rows {
		declared = append(declared, name)
	}

	require.ElementsMatch(t, contractOperations(t), declared)
}

func TestTheMatrixOfTheAuthOperations(t *testing.T) {
	for name, run := range matrix() {
		t.Run(name, run)
	}
}

// The matrix reads the file, so the file must be the contract of the code (H07).
func TestTheCommittedContractIsTheOneOfTheCode(t *testing.T) {
	built, err := app.New(app.Deps{})
	require.NoError(t, err)
	want, err := json.Marshal(built.API.OpenAPI())
	require.NoError(t, err)
	got, err := os.ReadFile(contractFile)
	require.NoError(t, err)

	require.JSONEq(t, string(want), string(got))
}
