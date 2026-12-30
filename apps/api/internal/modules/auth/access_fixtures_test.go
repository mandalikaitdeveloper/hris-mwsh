package auth_test

import (
	"crypto/sha256"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const redeemPath = "/auth/links/redeem"

// caller is a signed-in actor of the HR app on one of the two routes. A Group caller has no Company.
type caller struct {
	session   testkit.Session
	companyID uuid.UUID
}

func (c caller) path(target uuid.UUID, ending string) string {
	prefix := "/hr/accounts/"
	if c.companyID == uuid.Nil() {
		prefix = "/hr/group/accounts/"
	}
	return prefix + target.String() + ending
}

func (c caller) do(t *testing.T, a *testkit.App, method, path string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: method, Path: path, Token: c.session.Token, CompanyID: c.companyID})
}

func (c caller) state(t *testing.T, a *testkit.App, target uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, a, http.MethodGet, c.path(target, "/access"))
}

func (c caller) issue(t *testing.T, a *testkit.App, target uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, a, http.MethodPost, c.path(target, "/access-link"))
}

func (c caller) void(t *testing.T, a *testkit.App, target uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, a, http.MethodPost, c.path(target, "/access-link/void"))
}

func (c caller) end(t *testing.T, a *testkit.App, target uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, a, http.MethodPost, c.path(target, "/sessions/end"))
}

func (c caller) changes() map[string]func(*testing.T, *testkit.App, uuid.UUID) testkit.Response {
	return map[string]func(*testing.T, *testkit.App, uuid.UUID) testkit.Response{
		"issue": c.issue, "void": c.void, "end sessions": c.end,
	}
}

func companyHR(t *testing.T, a *testkit.App, companyID uuid.UUID, keys ...permission.Key) caller {
	t.Helper()
	keys = append(keys, permission.AccountAccess)
	return caller{session: a.HR(t, companyID, keys...), companyID: companyID}
}

func groupHR(t *testing.T, a *testkit.App, keys ...permission.Key) caller {
	t.Helper()
	keys = append(keys, permission.AccountSetupAccess)
	return caller{session: a.Group(t, keys...)}
}

type accessLink struct {
	Token     string    `json:"token"`
	Purpose   string    `json:"purpose"`
	ExpiresAt time.Time `json:"expires_at"`
	Phone     *string   `json:"phone"`
}

type accessState struct {
	State         string     `json:"state"`
	LinkPurpose   *string    `json:"link_purpose"`
	LinkExpiresAt *time.Time `json:"link_expires_at"`
}

func requireIssued(t *testing.T, res testkit.Response) accessLink {
	t.Helper()
	require.Equal(t, http.StatusCreated, res.Status, "body: %s", res.Body)
	link := testkit.JSON[accessLink](t, res)
	require.NotEmpty(t, link.Token)
	return link
}

func requireState(t *testing.T, res testkit.Response) accessState {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[accessState](t, res)
}

func requireDone(t *testing.T, res testkit.Response) {
	t.Helper()
	require.Equal(t, http.StatusNoContent, res.Status, "body: %s", res.Body)
	require.Empty(t, res.Body)
}

func redeemBody(token, password string) map[string]any {
	return map[string]any{"token": token, "password": password}
}

func redeem(t *testing.T, a *testkit.App, token, password string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: redeemPath, Body: redeemBody(token, password)})
}

func openLinks(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM access_links WHERE account_id = $1 AND used_at IS NULL AND voided_at IS NULL`, accountID)
}

func liveSessions(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM sessions WHERE account_id = $1 AND revoked_at IS NULL`, accountID)
}

func devicesOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM trusted_devices WHERE account_id = $1`, accountID)
}

// sessionsAndDevice gives the Account a session of each audience, one trusted device, and one sign-in that waits
// for its code.
func sessionsAndDevice(t *testing.T, a *testkit.App, accountID uuid.UUID) {
	t.Helper()
	for _, audience := range []string{"hr", "employee"} {
		hash := sha256.Sum256([]byte(uuid.New().String()))
		run(t, a.DB, `
			INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
			VALUES ($1, $2, $3, $4, now(), now() + interval '1 hour')`, uuid.NewV7(), accountID, audience, hash[:])
	}
	hash := sha256.Sum256([]byte(uuid.New().String()))
	run(t, a.DB, `
		INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
		VALUES ($1, $2, $3, 'Peramban', now() + interval '30 days')`, uuid.NewV7(), accountID, hash[:])
	challenge := sha256.Sum256([]byte(uuid.New().String()))
	run(t, a.DB, `
		INSERT INTO sign_in_challenges (id, account_id, token_hash, kind, password_at, expires_at)
		VALUES ($1, $2, $3, 'code', now(), now() + interval '10 minutes')`, uuid.NewV7(), accountID, challenge[:])
}

func challengesOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM sign_in_challenges WHERE account_id = $1`, accountID)
}

func giveSystemRole(t *testing.T, a *testkit.App, accountID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM roles WHERE is_system`, accountID)
}

func closeAccount(t *testing.T, a *testkit.App, accountID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `UPDATE accounts SET status = 'closed' WHERE id = $1`, accountID)
}

// expireLink moves the end of the open link of the Account.
func expireLink(t *testing.T, a *testkit.App, accountID uuid.UUID, fromNow string) {
	t.Helper()
	run(t, a.DB, `
		UPDATE access_links SET expires_at = now() + $2::interval
		WHERE account_id = $1 AND used_at IS NULL AND voided_at IS NULL`, accountID, fromNow)
}
