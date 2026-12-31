package auth_test

import (
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type companyChoice struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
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
}

type mySession struct {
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
	a.GiveCompanyRole(t, session.AccountID, alfa)
	a.GiveCompanyRole(t, session.AccountID, closed, permission.AccountAccess)
	a.GiveGroupRole(t, session.AccountID, permission.AccountSetupAccess)
	run(t, a.DB, `UPDATE accounts SET display_name = 'Contoh Operator' WHERE id = $1`, session.AccountID)

	without := getHRSession(t, a, session.Token, uuid.Nil())
	inBeta := getHRSession(t, a, session.Token, beta)

	require.Equal(t, session.AccountID, without.AccountID)
	require.Equal(t, "Contoh Operator", without.Name)
	require.Equal(t, usernameOf(t, a, session.AccountID), without.Username)
	require.Equal(t, []companyChoice{{alfa, "PT Contoh Alfa"}, {beta, "PT Contoh Beta"}}, without.Companies)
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

	require.Equal(t, []companyChoice{{alfa, "PT Contoh Alfa"}}, found.Companies)
	require.Len(t, found.GroupKeys, len(permission.All(permission.Group)))
	require.Len(t, found.CompanyKeys, len(permission.All(permission.Company)))
}

// The name of the Employee wins over the display name; without both, the username stays.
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

	require.Equal(t, usernameOf(t, a, bare.AccountID), getHRSession(t, a, bare.Token, uuid.Nil()).Name)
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

	a.GiveCompanyRole(t, session.AccountID, companyID)
	require.True(t, getMySession(t, a, session.Token).HRAppOpen)
}

func TestAGroupRoleAloneAlsoOpensTheHRApp(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	session := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	a.GiveGroupRole(t, session.AccountID)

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
