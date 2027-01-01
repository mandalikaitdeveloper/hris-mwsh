package auth_test

import (
	"context"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type companyChoice struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	LogoURL *string   `json:"logo_url"`
}

type hrSession struct {
	AccountID   uuid.UUID       `json:"account_id"`
	Name        string          `json:"name"`
	Username    string          `json:"username"`
	ExpiresAt   *time.Time      `json:"expires_at"`
	IdleEndsAt  time.Time       `json:"idle_ends_at"`
	Companies   []companyChoice `json:"companies"`
	GroupKeys   []string        `json:"group_keys"`
	CompanyKeys []string        `json:"company_keys"`
	References  []string        `json:"references"`
	GroupRefs   []string        `json:"group_references"`
	GroupName   *string         `json:"group_name"`
	// A pointer tells a missing field from false.
	EmployeeAppOpen *bool `json:"employee_app_open"`
}

type mySession struct {
	AccountID   uuid.UUID  `json:"account_id"`
	Name        string     `json:"name"`
	CompanyName string     `json:"company_name"`
	ExpiresAt   *time.Time `json:"expires_at"`
	IdleEndsAt  time.Time  `json:"idle_ends_at"`
	HRAppOpen   bool       `json:"hr_app_open"`
}

func newNamedCompany(t *testing.T, a *testkit.App, name, status string) uuid.UUID {
	t.Helper()
	id := a.NewCompany(t)
	run(t, a.DB, `UPDATE companies SET name = $2, status = $3 WHERE id = $1`, id, name, status)
	return id
}

func getHRSession(t *testing.T, a *testkit.App, token string, companyID uuid.UUID) hrSession {
	t.Helper()
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: token, CompanyID: companyID})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[hrSession](t, res)
}

func getMySession(t *testing.T, a *testkit.App, token string) mySession {
	t.Helper()
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: mySessionPath, Token: token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[mySession](t, res)
}

func TestTheHRSessionNamesTheCompaniesAndTheKeys(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	beta := newNamedCompany(t, a, "PT Contoh Beta", "active")
	alfa := newNamedCompany(t, a, "PT Contoh Alfa", "active")
	closed := newNamedCompany(t, a, "PT Contoh Tutup", "inactive")
	newNamedCompany(t, a, "PT Contoh Lain", "active")
	session := a.HR(t, beta, permission.AccountAccess)
	a.GiveCompanyRole(t, session.AccountID, alfa, permission.AccountAccess)
	// A Jabatan without a right opens nothing, so its Company is not in the list (BR12 of organization).
	a.GiveCompanyRole(t, session.AccountID, newNamedCompany(t, a, "PT Contoh Kosong", "active"))
	a.GiveCompanyRole(t, session.AccountID, closed, permission.AccountAccess)
	a.GiveGroupRole(t, session.AccountID, permission.AccountSetupAccess)
	run(t, a.DB, `UPDATE accounts SET display_name = 'Contoh Operator' WHERE id = $1`, session.AccountID)

	without := getHRSession(t, a, session.Token, uuid.Nil())
	inBeta := getHRSession(t, a, session.Token, beta)

	require.Equal(t, session.AccountID, without.AccountID)
	require.Equal(t, "Contoh Operator", without.Name)
	require.Equal(t, usernameOf(t, a, session.AccountID), without.Username)
	require.Equal(t, []companyChoice{{ID: alfa, Name: "PT Contoh Alfa"}, {ID: beta, Name: "PT Contoh Beta"}}, without.Companies)
	require.Equal(t, []string{string(permission.AccountSetupAccess)}, without.GroupKeys)
	require.Equal(t, []string{}, without.CompanyKeys)
	require.NotNil(t, without.ExpiresAt)
	require.WithinDuration(t, time.Now().Add(12*time.Hour), *without.ExpiresAt, time.Minute)
	require.WithinDuration(t, time.Now().Add(30*time.Minute), without.IdleEndsAt, time.Minute)
	require.Equal(t, []string{string(permission.AccountAccess)}, inBeta.CompanyKeys)
	require.Equal(t, without.GroupKeys, inBeta.GroupKeys)
}

func TestTheSystemRoleSeesEveryActiveCompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	alfa := newNamedCompany(t, a, "PT Contoh Alfa", "active")
	newNamedCompany(t, a, "PT Contoh Tutup", "inactive")
	session := a.System(t)

	found := getHRSession(t, a, session.Token, alfa)

	require.Equal(t, []companyChoice{{ID: alfa, Name: "PT Contoh Alfa"}}, found.Companies)
	require.Len(t, found.GroupKeys, len(permission.All(permission.Group)))
	require.Len(t, found.CompanyKeys, len(permission.All(permission.Company)))
	require.Equal(t, []string{"company_role"}, found.References)
	require.Equal(t, []string{"company", "company_role", "group_role"}, found.GroupRefs)
}

// S27: the web app shows a choice of another module only when the session lists its reference.
func TestTheHRSessionListsTheReferencesThatTheKeysOpen(t *testing.T) {
	cases := []struct {
		name                  string
		companyKey, groupKey  permission.Key
		references, groupRefs []string
	}{
		{name: "a Group key gives its own references only", companyKey: permission.AccountAccess, groupKey: permission.AccountSetupRead,
			references: []string{}, groupRefs: []string{"company", "company_role"}},
		{name: "a Company key opens no Group reference", companyKey: permission.AccountRead,
			references: []string{"company_role"}, groupRefs: []string{}},
		{name: "keys without a reference", companyKey: permission.AccountAccess, groupKey: permission.AccountSetupAccess,
			references: []string{}, groupRefs: []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			a := testkit.NewApp(t)
			companyID := a.NewCompany(t)
			session := a.HR(t, companyID, tc.companyKey)
			if tc.groupKey != "" {
				a.GiveGroupRole(t, session.AccountID, tc.groupKey)
			}

			without := getHRSession(t, a, session.Token, uuid.Nil())
			require.Equal(t, []string{}, without.References, "no claimed Company")
			require.Equal(t, tc.groupRefs, without.GroupRefs)

			inCompany := getHRSession(t, a, session.Token, companyID)
			require.Equal(t, tc.references, inCompany.References)
			require.Equal(t, tc.groupRefs, inCompany.GroupRefs)
		})
	}
}

func TestTheHRSessionNamesTheGroupAfterTheFirstSave(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	session := a.HR(t, a.NewCompany(t))

	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: session.Token})
	require.Contains(t, string(res.Body), `"group_name":null`, "the field is there before the first save")

	run(t, a.DB, `INSERT INTO group_profile (name) VALUES ('Grup Contoh')`)
	found := getHRSession(t, a, session.Token, uuid.Nil())
	require.NotNil(t, found.GroupName)
	require.Equal(t, "Grup Contoh", *found.GroupName)
}

func TestTheHRSessionHoldsTheLogoOfEachCompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithFileStorage(filestore.NewFake()))
	with, without := newNamedCompany(t, a, "PT Contoh Alfa", "active"), newNamedCompany(t, a, "PT Contoh Beta", "active")
	run(t, a.DB, `UPDATE companies SET logo_key = 'logo/contoh' WHERE id = $1`, with)
	session := a.HR(t, with, permission.AccountAccess)
	a.GiveCompanyRole(t, session.AccountID, without, permission.AccountAccess)

	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: session.Token})

	require.Contains(t, string(res.Body), `"logo_url":null`, "the field is there without a logo")
	found := testkit.JSON[hrSession](t, res).Companies
	require.Len(t, found, 2)
	require.NotNil(t, found[0].LogoURL)
	require.Contains(t, *found[0].LogoURL, "logo/contoh")
	require.Nil(t, found[1].LogoURL)
}

// The name of the Employee wins over the display name.
func TestTheNameToShowComesFromTheEmployeeFirst(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	bare := a.HR(t, companyID)
	bound := a.HR(t, companyID)
	employeeID := a.NewEmployee(t, companyID)
	run(t, a.DB, `UPDATE employees SET name = 'Contoh Karyawan' WHERE id = $1`, employeeID)
	run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		bound.AccountID, companyID, employeeID)
	run(t, a.DB, `UPDATE accounts SET display_name = 'Contoh Tampilan' WHERE id = $1`, bound.AccountID)

	run(t, a.DB, `UPDATE accounts SET display_name = 'Contoh Tanpa Karyawan' WHERE id = $1`, bare.AccountID)

	require.Equal(t, "Contoh Tanpa Karyawan", getHRSession(t, a, bare.Token, uuid.Nil()).Name)
	require.Equal(t, "Contoh Karyawan", getHRSession(t, a, bound.Token, uuid.Nil()).Name)
}

func TestTheHRSessionOfAForeignCompanyIsNotFound(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	session := a.HR(t, a.NewCompany(t))

	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: session.Token, CompanyID: a.NewCompany(t)})

	testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
}

func TestMySessionNamesThePersonAndWhetherTheHRAppIsOpen(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := newNamedCompany(t, a, "PT Contoh Alfa", "active")
	employeeID := a.NewEmployee(t, companyID)
	session := a.Employee(t, companyID, employeeID)

	found := getMySession(t, a, session.Token)

	require.Equal(t, "Contoh Satu", found.Name)
	require.Equal(t, "PT Contoh Alfa", found.CompanyName)
	require.Nil(t, found.ExpiresAt)
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), found.IdleEndsAt, time.Minute)
	require.False(t, found.HRAppOpen)

	a.GiveCompanyRole(t, session.AccountID, companyID, permission.AccountAccess)
	require.True(t, getMySession(t, a, session.Token).HRAppOpen)
}

// AB16, S05: the employee app tells its other tabs that another person signed in, so the answer names the Account
// of the session and no other one.
func TestAB16MySessionNamesTheAccountOfTheSession(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	first := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	second := a.Employee(t, companyID, a.NewEmployee(t, companyID))

	require.Equal(t, first.AccountID, getMySession(t, a, first.Token).AccountID)
	require.Equal(t, second.AccountID, getMySession(t, a, second.Token).AccountID)
}

func TestAGroupRoleAloneAlsoOpensTheHRApp(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	session := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	a.GiveGroupRole(t, session.AccountID, permission.AccountSetupAccess)

	require.True(t, getMySession(t, a, session.Token).HRAppOpen)
}

// ADR 0019: a normal read answers with the moved idle end; a background read moves nothing.
func TestTheAnswerHoldsTheIdleEndThatThisReadLeaves(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	session := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	run(t, a.DB, `UPDATE sessions SET last_seen_at = now() - interval '10 days' WHERE id = $1`, session.SessionID)

	res := a.Do(t, testkit.Request{
		Method: http.MethodGet, Path: mySessionPath, Token: session.Token,
		Header: http.Header{"X-Background-Read": {"true"}},
	})
	background := testkit.JSON[mySession](t, res)
	normal := getMySession(t, a, session.Token)

	require.WithinDuration(t, time.Now().Add(20*24*time.Hour), background.IdleEndsAt, time.Minute)
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), normal.IdleEndsAt, time.Minute)
}

// AC49, BR35: the HR app offers the employee app only to an Account with an active Employee in an active Company.
func TestAC49TheHRSessionTellsWhetherTheEmployeeAppIsOpen(t *testing.T) {
	cases := []struct {
		name     string
		bind     bool
		inactive string
		open     bool
	}{
		{name: "with an Employee", bind: true, open: true},
		{name: "without an Employee"},
		{name: "with an inactive Employee", bind: true, inactive: "employees"},
		{name: "with an Employee of an inactive Company", bind: true, inactive: "companies"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			a := testkit.NewApp(t)
			// The role is in another Company, so an inactive Company of the Employee leaves the HR session alive.
			roleCompany, home := a.NewCompany(t), a.NewCompany(t)
			session := a.HR(t, roleCompany)
			if tc.bind {
				employeeID := a.NewEmployee(t, home)
				run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
					session.AccountID, home, employeeID)
				switch tc.inactive {
				case "employees":
					run(t, a.DB, `UPDATE employees SET status = 'inactive' WHERE id = $1`, employeeID)
				case "companies":
					run(t, a.DB, `UPDATE companies SET status = 'inactive' WHERE id = $1`, home)
				}
			}

			for _, companyID := range []uuid.UUID{uuid.Nil(), roleCompany} {
				found := getHRSession(t, a, session.Token, companyID)

				require.NotNil(t, found.EmployeeAppOpen)
				require.Equal(t, tc.open, *found.EmployeeAppOpen)
			}
		})
	}
}

// T09, AC49: the field costs no query per Company.
func TestTheStatementsOfTheHRSessionDoNotGrowWithTheCompanies(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	service := auth.New(auth.Deps{Pool: a.App, Companies: company.New(company.Deps{}), Employees: employee.New(), Organization: organization.New(organization.Deps{})})
	count := func(companies int) int64 {
		home := a.NewCompany(t)
		session := a.HR(t, home, permission.AccountAccess)
		run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
			session.AccountID, home, a.NewEmployee(t, home))
		for range companies - 1 {
			a.GiveCompanyRole(t, session.AccountID, a.NewCompany(t), permission.AccountAccess)
		}
		caller := actor.Actor{AccountID: session.AccountID, SessionID: session.SessionID, Audience: actor.AudienceHR}
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			found, err := service.HRSession(ctx, caller)
			require.NoError(t, err)
			require.Len(t, found.Companies, companies)
		})
	}

	require.Equal(t, count(1), count(20))
}
