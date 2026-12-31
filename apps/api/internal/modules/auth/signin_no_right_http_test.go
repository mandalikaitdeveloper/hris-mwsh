package auth_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// organization AC12, BR12: a role without a right opens no HR session, with the same answer as a wrong password. The
// employee app works for the same person.
func TestAC12ARoleWithoutARightOpensNoHRSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	for name, give := range map[string]func(t *testing.T, p person){
		"a Jabatan without keys":      func(t *testing.T, p person) { a.GiveCompanyRole(t, p.accountID, p.companyID) },
		"a Jabatan of an unknown key": func(t *testing.T, p person) { a.GiveCompanyRole(t, p.accountID, p.companyID, unknownKey) },
		"a Jabatan of a Group key": func(t *testing.T, p person) {
			a.GiveCompanyRole(t, p.accountID, p.companyID, permission.AccountSetupAccess)
		},
		"a Group role without keys":  func(t *testing.T, p person) { a.GiveGroupRole(t, p.accountID) },
		"a Group role of an old key": func(t *testing.T, p person) { a.GiveGroupRole(t, p.accountID, unknownKey) },
	} {
		t.Run(name, func(t *testing.T) {
			p := newPerson(t, a)
			give(t, p)

			requireRefused(t, post(t, a, hrSignInPath, signInBody(p.username, goodPassword)))

			require.Zero(t, challengesOf(t, a, p.accountID))
			require.Equal(t, http.StatusOK, signIn(t, a, p.username, goodPassword).Status)
			require.False(t, getMySession(t, a, appSession(t, a, p)).HRAppOpen)
			res := a.Do(t, testkit.Request{Method: http.MethodPost, Path: myHandoffPath, Token: appSession(t, a, p)})
			require.Equal(t, http.StatusForbidden, res.Status, "body: %s", res.Body)
		})
	}
}

// One right is enough, also when another role of the person holds none.
func TestOneRightOpensTheHRSignIn(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	a.GiveCompanyRole(t, p.accountID, p.companyID)
	a.GiveCompanyRole(t, p.accountID, a.NewCompany(t), permission.AccountAccess)

	require.Equal(t, "setup", startHR(t, a, p).Next)
}
