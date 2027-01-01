package auth_test

import (
	"context"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

const (
	employeeSignInPath = "/auth/employee/sign-in"
	signOutPath        = "/auth/sign-out"
	hrSessionPath      = "/hr/session"
	mySessionPath      = "/me/session"

	goodPassword  = "Kata sandi yang panjang 1"
	wrongPassword = "kata sandi yang keliru 2"

	// refusalText is one text for every wrong name, password, or missing right (BR17).
	refusalText = "Data masuk tidak sesuai. Periksa lalu coba lagi."
)

type signedIn struct {
	Token      string     `json:"token"`
	ExpiresAt  *time.Time `json:"expires_at"`
	IdleEndsAt time.Time  `json:"idle_ends_at"`
}

// person is an active Employee with an Account that has a password.
type person struct {
	accountID, companyID, employeeID uuid.UUID
	username                         string
}

func setPassword(t *testing.T, a *testkit.App, accountID uuid.UUID, hash string) {
	t.Helper()
	run(t, a.DB, `UPDATE accounts SET password_hash = $2 WHERE id = $1`, accountID, hash)
}

func passwordHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := auth.HashPassword(context.Background(), password)
	require.NoError(t, err)
	return hash
}

func usernameOf(t *testing.T, a *testkit.App, accountID uuid.UUID) (name string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT username FROM accounts WHERE id = $1`, accountID).Scan(&name))
	return name
}

func newPerson(t *testing.T, a *testkit.App) person {
	t.Helper()
	companyID := a.NewCompany(t)
	employeeID := a.NewEmployee(t, companyID)
	accountID := a.NewAccount(t)
	run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		accountID, companyID, employeeID)
	setPassword(t, a, accountID, passwordHash(t, goodPassword))
	return person{accountID: accountID, companyID: companyID, employeeID: employeeID, username: usernameOf(t, a, accountID)}
}

// from names the client as the web server does (ADR 0010).
func from(address string) http.Header {
	return http.Header{"X-Client-Ip": {address}, "X-Web-Server-Secret": {testkit.WebServerSecret}}
}

func signInBody(name, password string) map[string]any {
	return map[string]any{"name": name, "password": password}
}

func signIn(t *testing.T, a *testkit.App, name, password string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: employeeSignInPath, Body: signInBody(name, password)})
}

func signInFrom(t *testing.T, a *testkit.App, address, name, password string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{
		Method: http.MethodPost, Path: employeeSignInPath, Header: from(address), Body: signInBody(name, password),
	})
}

func requireSignedIn(t *testing.T, res testkit.Response) signedIn {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	session := testkit.JSON[signedIn](t, res)
	require.NotEmpty(t, session.Token)
	return session
}

func requireRefused(t *testing.T, res testkit.Response) {
	t.Helper()
	body := testkit.RequireError(t, res, http.StatusUnauthorized, apierror.CodeInvalidCredentials)
	require.Equal(t, refusalText, body.Message)
	require.Empty(t, body.Details)
}

func sessionsOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM sessions WHERE account_id = $1`, accountID)
}

func auditCount(t *testing.T, a *testkit.App, action string) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = $1`, action)
}
