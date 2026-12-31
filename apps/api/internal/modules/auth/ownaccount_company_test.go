package auth_test

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// The HR app sends the Company that it works in with every request. The group of the own Account accepts that
// header, and its changes run without a Company. So each operation of the group that changes data has a row here,
// which sends the header.

// ownChange prepares one call of the person, who has a session and a second factor.
type ownChange func(t *testing.T, a *testkit.App, p person, factor enrolled) (request testkit.Request, success int)

func ownChanges() map[string]ownChange {
	return map[string]ownChange{
		"POST " + hrHandoffPath: func(_ *testing.T, _ *testkit.App, _ person, factor enrolled) (testkit.Request, int) {
			return testkit.Request{Method: http.MethodPost, Path: hrHandoffPath, Token: factor.session.Token}, http.StatusCreated
		},
		"POST " + recoveryCodesPath: func(t *testing.T, _ *testkit.App, _ person, factor enrolled) (testkit.Request, int) {
			return testkit.Request{
				Method: http.MethodPost, Path: recoveryCodesPath, Token: factor.session.Token,
				Body: map[string]any{"code": codeNow(t, factor.secret)},
			}, http.StatusOK
		},
		"DELETE " + devicesPath + "/{id}": func(t *testing.T, a *testkit.App, p person, factor enrolled) (testkit.Request, int) {
			token := trustDevice(t, a, p, factor).session.Token
			id := devices(t, a, token)[0].ID.String()
			return testkit.Request{Method: http.MethodDelete, Path: devicesPath + "/" + id, Token: token}, http.StatusNoContent
		},
		"PUT " + hrPasswordPath: func(_ *testing.T, _ *testkit.App, _ person, factor enrolled) (testkit.Request, int) {
			return testkit.Request{
				Method: http.MethodPut, Path: hrPasswordPath, Token: factor.session.Token,
				Body: passwordBody(goodPassword, nextPassword),
			}, http.StatusNoContent
		},
		"POST " + hrEndOthersPath: func(_ *testing.T, _ *testkit.App, _ person, factor enrolled) (testkit.Request, int) {
			return testkit.Request{Method: http.MethodPost, Path: hrEndOthersPath, Token: factor.session.Token}, http.StatusNoContent
		},
	}
}

// ownAccountChangesOfTheContract lists the operations of the group of the own Account (ADR 0022) that change data,
// of every module.
func ownAccountChangesOfTheContract(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(contractFile)
	require.NoError(t, err)
	var document contract
	require.NoError(t, json.Unmarshal(raw, &document))
	var found []string
	for path, item := range document.Paths {
		if path != hrSessionPath && !strings.HasPrefix(path, hrSessionPath+"/") && !strings.HasPrefix(path, "/hr/account/") {
			continue
		}
		for method := range item {
			if method != "get" {
				found = append(found, strings.ToUpper(method)+" "+path)
			}
		}
	}
	return found
}

func TestEveryChangeOfTheOwnAccountHasItsCompanyHeaderRow(t *testing.T) {
	rows := ownChanges()
	declared := make([]string, 0, len(rows))
	for name := range rows {
		declared = append(declared, name)
	}

	require.ElementsMatch(t, ownAccountChangesOfTheContract(t), declared)
}

func TestEveryChangeOfTheOwnAccountWorksWithTheHeaderOfACompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, prepare := range ownChanges() {
		t.Run(name, func(t *testing.T) {
			p := newHRPerson(t, a)
			factor := enroll(t, a, p)
			request, success := prepare(t, a, p, factor)
			request.CompanyID = p.companyID

			res := a.Do(t, request)

			require.Equal(t, success, res.Status, "body: %s", res.Body)
		})
	}
}
