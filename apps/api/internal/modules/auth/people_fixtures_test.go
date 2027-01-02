package auth_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type fields = map[string]any

type personProfile struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Username         string    `json:"username"`
	Email            *string   `json:"email"`
	AccessState      string    `json:"access_state"`
	NameFromEmployee bool      `json:"name_from_employee"`
	Version          int       `json:"version"`
}

type heldRole struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type companyPerson struct {
	personProfile
	Role *heldRole `json:"role"`
}

type heldCompanyRole struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
	RoleID      uuid.UUID `json:"role_id"`
	RoleName    string    `json:"role_name"`
}

type heldGroupRole struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	IsSystem bool      `json:"is_system"`
}

type groupPerson struct {
	personProfile
	GroupRole *heldGroupRole    `json:"group_role"`
	Roles     []heldCompanyRole `json:"roles"`
}

type addedPerson struct {
	Account personProfile `json:"account"`
	Link    accessLink    `json:"link"`
}

type changedRole struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Version int       `json:"version"`
}

type personRow struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Username      string    `json:"username"`
	RoleName      *string   `json:"role_name"`
	GroupRoleName *string   `json:"group_role_name"`
	AccessState   string    `json:"access_state"`
}

type peoplePage struct {
	Items []personRow `json:"items"`
	Total int         `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
}

const (
	companyPeople = "/hr/accounts"
	groupPeople   = "/hr/group/accounts"
)

// people is the address of the list in the mode of the caller.
func (c caller) people() string {
	if c.companyID == uuid.Nil() {
		return groupPeople
	}
	return companyPeople
}

func (c caller) send(t *testing.T, a *testkit.App, method, path string, body any) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: method, Path: path, Token: c.session.Token, CompanyID: c.companyID, Body: body})
}

func (c caller) add(t *testing.T, a *testkit.App, body fields) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodPost, c.people(), body)
}

func (c caller) read(t *testing.T, a *testkit.App, id uuid.UUID) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodGet, c.path(id, ""), nil)
}

func (c caller) change(t *testing.T, a *testkit.App, id uuid.UUID, body fields) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodPatch, c.path(id, ""), body)
}

func (c caller) search(t *testing.T, a *testkit.App, body fields) peoplePage {
	t.Helper()
	return decoded[peoplePage](t, c.send(t, a, http.MethodPost, c.people()+"/search", body), http.StatusOK)
}

// rolePath is the address of the Jabatan in the Company, in the mode of the caller.
func (c caller) rolePath(id, companyID uuid.UUID) string {
	if c.companyID == uuid.Nil() {
		return c.path(id, "/companies/"+companyID.String()+"/role")
	}
	return c.path(id, "/role")
}

func (c caller) give(t *testing.T, a *testkit.App, id, companyID uuid.UUID, body fields) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodPut, c.rolePath(id, companyID), body)
}

func (c caller) take(t *testing.T, a *testkit.App, id, companyID uuid.UUID, version int, reason string) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodDelete, c.rolePath(id, companyID)+removal(version, reason), nil)
}

func removal(version int, reason string) string {
	query := url.Values{"version": {strconv.Itoa(version)}}
	if reason != "" {
		query.Set("reason", reason)
	}
	return "?" + query.Encode()
}

func decoded[T any](t *testing.T, res testkit.Response, status int) T {
	t.Helper()
	require.Equal(t, status, res.Status, "body: %s", res.Body)
	return testkit.JSON[T](t, res)
}

// peopleHR may read and change the people of the Company, and holds the other keys too.
func peopleHR(t *testing.T, a *testkit.App, companyID uuid.UUID, keys ...permission.Key) caller {
	t.Helper()
	keys = append(keys, permission.AccountRead, permission.AccountWrite)
	return caller{session: a.HR(t, companyID, keys...), companyID: companyID}
}

func peopleGroup(t *testing.T, a *testkit.App, keys ...permission.Key) caller {
	t.Helper()
	keys = append(keys, permission.AccountSetupRead, permission.AccountSetupWrite)
	return caller{session: a.Group(t, keys...)}
}

// namedRole makes a Jabatan "division · position" with the keys. A position name is unique in a test.
func namedRole(t *testing.T, a *testkit.App, companyID uuid.UUID, division, position string, keys ...permission.Key) uuid.UUID {
	t.Helper()
	id := a.NewCompanyRole(t, companyID, keys...)
	run(t, a.DB, `UPDATE divisions SET name = $2 WHERE id = (SELECT division_id FROM company_roles WHERE id = $1)`, id, division)
	run(t, a.DB, `UPDATE positions SET name = $2 WHERE id = (SELECT position_id FROM company_roles WHERE id = $1)`, id, position)
	return id
}

func hold(t *testing.T, a *testkit.App, accountID, companyID, roleID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, companyID, accountID, roleID)
}

func holdGroup(t *testing.T, a *testkit.App, accountID, roleID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `INSERT INTO account_group_roles (account_id, role_id) VALUES ($1, $2)`, accountID, roleID)
}

// namedHolder makes an Account with a name and a Jabatan.
func namedHolder(t *testing.T, a *testkit.App, name string, companyID, roleID uuid.UUID) uuid.UUID {
	t.Helper()
	id := a.NewAccount(t)
	run(t, a.DB, `UPDATE accounts SET display_name = $2 WHERE id = $1`, id, name)
	hold(t, a, id, companyID, roleID)
	return id
}

func bindEmployee(t *testing.T, a *testkit.App, accountID, companyID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		accountID, companyID, a.NewEmployee(t, companyID))
}

func heldIn(t *testing.T, a *testkit.App, accountID, companyID uuid.UUID) (roles []uuid.UUID) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(),
		`SELECT coalesce(array_agg(role_id), '{}') FROM account_company_roles WHERE company_id = $1 AND account_id = $2`,
		companyID, accountID).Scan(&roles))
	return roles
}

func versionOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT version FROM accounts WHERE id = $1`, accountID)
}

func closeCompany(t *testing.T, a *testkit.App, companyID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `UPDATE companies SET status = 'inactive' WHERE id = $1`, companyID)
}
