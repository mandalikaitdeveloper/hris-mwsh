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
	}
	maps.Copy(rows, accessRows())
	return rows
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
