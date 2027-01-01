package auth_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// One Account holds a Group role and is an Employee of one Company: this person sets up every Company and clocks in
// for one. Each rule has its own test elsewhere. The tests of this file prove the rules together.

const ownCompanyPath = "/hr/company"

// groupManager has a Group role, an Employee in the home Company, and no Jabatan. Both sessions come from a real
// sign-in of the same Account.
type groupManager struct {
	person
	hr, employee testkit.Session
	other        uuid.UUID // a Company without an Employee and without a Jabatan of the person
}

func groupManagerKeys() []permission.Key {
	return []permission.Key{permission.AccountSetupAccess, permission.CompanySetupRead, permission.OrganizationSetupRead}
}

func newGroupManager(t *testing.T, a *testkit.App) groupManager {
	t.Helper()
	p := newPerson(t, a)
	run(t, a.DB, `UPDATE companies SET name = 'PT Contoh Alfa' WHERE id = $1`, p.companyID)
	a.GiveGroupRole(t, p.accountID, groupManagerKeys()...)
	hr := enroll(t, a, p).session
	employee := requireSignedIn(t, signIn(t, a, p.username, goodPassword))
	return groupManager{
		person:   p,
		hr:       testkit.Session{Token: hr.Token, AccountID: p.accountID},
		employee: testkit.Session{Token: employee.Token, AccountID: p.accountID},
		other:    newNamedCompany(t, a, "PT Contoh Beta", "active"),
	}
}

// requireHome checks that the answer of the probe names the person, the Employee, and the home Company, with no key.
func (m groupManager) requireHome(t *testing.T, seen seenBody) {
	t.Helper()
	require.Equal(t, m.accountID.String(), seen.AccountID)
	require.Equal(t, m.employeeID.String(), seen.EmployeeID)
	require.Equal(t, m.companyID.String(), seen.CompanyID)
	require.Empty(t, seen.Keys)
}

func groupCompanyPath(companyID uuid.UUID) string { return "/hr/group/companies/" + companyID.String() }

type namedCompany struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// companyIn reads the two fields of a Company profile that these tests compare.
func companyIn(t *testing.T, res testkit.Response) namedCompany {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	var found namedCompany
	require.NoError(t, json.Unmarshal(res.Body, &found))
	return found
}

// BR10, ADR 0008: the keys of the Group role work in the Group mode, for a Company that the person has no tie with.
func TestAGroupManagerWithAnEmployeeSetsUpAnotherCompany(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)

	seen := ok(t, call(t, a, groupPath, m.hr, uuid.Nil()))
	require.Equal(t, m.accountID.String(), seen.AccountID)
	require.ElementsMatch(t, keyNames(groupManagerKeys()...), seen.Keys)
	require.Equal(t, uuid.Nil().String(), seen.CompanyID)
	require.Empty(t, seen.EmployeeID)

	found := companyIn(t, call(t, a, groupCompanyPath(m.other), m.hr, uuid.Nil()))
	require.Equal(t, namedCompany{ID: m.other, Name: "PT Contoh Beta"}, found)
	structure := call(t, a, groupCompanyPath(m.other)+"/organization", m.hr, uuid.Nil())
	require.Equal(t, http.StatusOK, structure.Status, "body: %s", structure.Body)
}

// S09, BR11 of organization: a Group role is no Jabatan, so the Company mode stays closed.
func TestAGroupManagerWithoutAJabatanDoesNotOpenTheCompany(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)

	hidden(t, call(t, a, ownCompanyPath, m.hr, m.other))
	hidden(t, call(t, a, keyedPath, m.hr, m.other))
	hidden(t, call(t, a, hrSessionPath, m.hr, m.other))

	require.Empty(t, getHRSession(t, a, m.hr.Token, uuid.Nil()).Companies)
}

// S05, S20: the employee session takes the Company from its Employee, whatever Company the client names.
func TestTheEmployeeSessionOfAGroupManagerStaysInTheOwnCompany(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)

	t.Run("no Company named", func(t *testing.T) {
		m.requireHome(t, ok(t, call(t, a, mePath, m.employee, uuid.Nil())))
	})
	t.Run("another Company in the header", func(t *testing.T) {
		m.requireHome(t, ok(t, call(t, a, mePath, m.employee, m.other)))

		mine := decoded[mySession](t, call(t, a, mySessionPath, m.employee, m.other), http.StatusOK)
		require.Equal(t, m.accountID, mine.AccountID)
		require.Equal(t, "PT Contoh Alfa", mine.CompanyName)
	})
	// The HR app also names a Company in the parameter company_id. No /me operation declares it, so the API refuses it.
	t.Run("another Company in the query", func(t *testing.T) {
		for _, path := range []string{mePath, mySessionPath} {
			res := call(t, a, path+"?company_id="+m.other.String(), m.employee, uuid.Nil())
			testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		}
	})
}

// AB1, S20: the two sessions of one Account stay apart, so the Group rights never reach the employee app.
func TestTheTwoSessionsOfAGroupManagerNeverOpenTheOtherApp(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)

	for _, path := range []string{groupPath, groupCompanyPath(m.other), hrSessionPath} {
		t.Run("employee token on "+path, func(t *testing.T) {
			refused(t, call(t, a, path, m.employee, uuid.Nil()))
		})
	}
	for name, companyID := range map[string]uuid.UUID{"home": m.companyID, "other": m.other} {
		t.Run("employee token in the Company mode: "+name, func(t *testing.T) {
			refused(t, call(t, a, ownCompanyPath, m.employee, companyID))
		})
	}
	for _, path := range []string{mePath, mySessionPath} {
		t.Run("hr token on "+path, func(t *testing.T) {
			refused(t, call(t, a, path, m.hr, uuid.Nil()))
		})
	}

	// Both tokens are live, so each 401 above comes from the audience.
	ok(t, call(t, a, groupPath, m.hr, uuid.Nil()))
	ok(t, call(t, a, mePath, m.employee, uuid.Nil()))
}

// BR2: one Account has at most one Employee, in the whole Group.
func TestTheDatabaseRefusesASecondEmployeeOfAGroupManager(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)

	for name, companyID := range map[string]uuid.UUID{"home": m.companyID, "other": m.other} {
		t.Run(name, func(t *testing.T) {
			_, err := a.Owner.Exec(t.Context(),
				`INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
				m.accountID, companyID, a.NewEmployee(t, companyID))

			require.True(t, db.IsConstraint(err, "account_employees_pk"), "error: %v", err)
		})
	}

	m.requireHome(t, ok(t, call(t, a, mePath, m.employee, uuid.Nil())))
}

// BR10, S05: a Jabatan opens its Company in the HR app and moves nothing in the employee app.
func TestAJabatanElsewhereDoesNotMoveTheEmployeeSessionOfAGroupManager(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	m := newGroupManager(t, a)
	hidden(t, call(t, a, ownCompanyPath, m.hr, m.other))

	a.GiveCompanyRole(t, m.accountID, m.other, permission.CompanyRead)

	t.Run("the HR session opens the Company", func(t *testing.T) {
		found := companyIn(t, call(t, a, ownCompanyPath, m.hr, m.other))
		require.Equal(t, namedCompany{ID: m.other, Name: "PT Contoh Beta"}, found)
	})
	t.Run("the employee session stays at home", func(t *testing.T) {
		for _, named := range []uuid.UUID{uuid.Nil(), m.other} {
			m.requireHome(t, ok(t, call(t, a, mePath, m.employee, named)))
		}
		require.Equal(t, "PT Contoh Alfa", getMySession(t, a, m.employee.Token).CompanyName)
	})
}
