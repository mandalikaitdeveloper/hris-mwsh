package auth_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// seenBody is what the guard gave to the handler.
type seenBody struct {
	AccountID  string   `json:"account_id"`
	SessionID  string   `json:"session_id"`
	CompanyID  string   `json:"company_id"`
	EmployeeID string   `json:"employee_id"`
	Keys       []string `json:"keys"`
	Unknown    bool     `json:"unknown"`
}

type seenOutput struct{ Body seenBody }

const unknownKey permission.Key = "zz:unknown"

func look(ctx context.Context, _ *struct{}) (*seenOutput, error) {
	a := actor.From(ctx)
	body := seenBody{AccountID: a.AccountID.String(), SessionID: a.SessionID.String(), CompanyID: a.CompanyID.String(), Keys: []string{}}
	if a.EmployeeID != nil {
		body.EmployeeID = a.EmployeeID.String()
	}
	for _, key := range append(permission.All(permission.Company), permission.All(permission.Group)...) {
		if a.Require(key) == nil {
			body.Keys = append(body.Keys, string(key))
		}
	}
	body.Unknown = a.Require(unknownKey) == nil
	return &seenOutput{Body: body}, nil
}

const (
	sessionPath = "/hr/account/probe" // the own Account: no key, the Company optional
	keyedPath   = "/hr/accounts"
	groupPath   = "/hr/group/accounts"
	mePath      = "/me/profile"
)

// newProbes registers one operation in each guarded group.
func newProbes(t *testing.T) *testkit.App {
	t.Helper()
	a := testkit.NewApp(t)
	for _, probe := range []struct {
		api  huma.API
		path string
		key  any
	}{
		{a.Routes.Account, "/account/probe", nil},
		{a.Routes.HR, "/accounts", permission.AccountAccess},
		{a.Routes.Group, "/accounts", permission.AccountSetupAccess},
		{a.Routes.Me, "/profile", nil},
	} {
		op := huma.Operation{OperationID: "probe-" + uuid.New().String(), Method: http.MethodGet, Path: probe.path}
		if probe.key != nil {
			op.Extensions = map[string]any{actor.KeyExtension: probe.key}
		}
		huma.Register(probe.api, op, look)
	}
	return a
}

func call(t *testing.T, a *testkit.App, path string, session testkit.Session, companyID uuid.UUID) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodGet, Path: path, Token: session.Token, CompanyID: companyID})
}

func ok(t *testing.T, res testkit.Response) seenBody {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[seenBody](t, res)
}

func refused(t *testing.T, res testkit.Response) {
	t.Helper()
	testkit.RequireError(t, res, http.StatusUnauthorized, apierror.CodeUnauthenticated)
}

func hidden(t *testing.T, res testkit.Response) {
	t.Helper()
	testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
}

func keyNames(keys ...permission.Key) []string {
	names := []string{}
	for _, key := range keys {
		names = append(names, string(key))
	}
	return names
}

// AB1.
func TestASessionOfOneAppNeverOpensTheOther(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)
	a.GiveGroupRole(t, hr.AccountID, permission.AccountSetupAccess)
	worker := a.Employee(t, companyID, a.NewEmployee(t, companyID))

	for _, path := range []string{sessionPath, keyedPath, groupPath} {
		refused(t, call(t, a, path, worker, companyID))
	}
	refused(t, call(t, a, mePath, hr, companyID))

	ok(t, call(t, a, keyedPath, hr, companyID))
	ok(t, call(t, a, mePath, worker, companyID))
}

func TestAnUnknownOrRevokedTokenIsRefused(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)

	ok(t, call(t, a, keyedPath, hr, companyID))
	refused(t, call(t, a, keyedPath, testkit.Session{Token: "token-contoh"}, companyID))
	move(t, a, hr, `UPDATE sessions SET revoked_at = now() WHERE id = $1`)
	refused(t, call(t, a, keyedPath, hr, companyID))
}

func move(t *testing.T, a *testkit.App, session testkit.Session, sql string) {
	t.Helper()
	_, err := a.Owner.Exec(t.Context(), sql, session.SessionID)
	require.NoError(t, err)
}

func TestAClosedAccountIsRefusedEverywhere(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)
	worker := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	_, err := a.Owner.Exec(t.Context(), `UPDATE accounts SET status = 'closed'`)
	require.NoError(t, err)

	refused(t, call(t, a, keyedPath, hr, companyID))
	refused(t, call(t, a, sessionPath, hr, uuid.Nil()))
	refused(t, call(t, a, mePath, worker, uuid.Nil()))
}

// AC9.
func TestAnHRSessionEndsAtItsFixedEndAlthoughItIsUsed(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)

	move(t, a, hr, `UPDATE sessions SET created_at = now() - interval '11 hours 59 minutes',
		last_seen_at = now() - interval '19 minutes', expires_at = now() + interval '1 minute' WHERE id = $1`)
	ok(t, call(t, a, keyedPath, hr, companyID))
	move(t, a, hr, `UPDATE sessions SET last_seen_at = now() - interval '19 minutes',
		created_at = now() - interval '12 hours 1 minute', expires_at = now() - interval '1 minute' WHERE id = $1`)
	refused(t, call(t, a, keyedPath, hr, companyID))
}

// AC10, the HR app.
func TestAnHRSessionEndsAfter30MinutesWithoutUse(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)

	move(t, a, hr, `UPDATE sessions SET last_seen_at = now() - interval '29 minutes' WHERE id = $1`)
	ok(t, call(t, a, keyedPath, hr, companyID))
	move(t, a, hr, `UPDATE sessions SET last_seen_at = now() - interval '31 minutes' WHERE id = $1`)
	refused(t, call(t, a, keyedPath, hr, companyID))
}

// AC10, the employee app.
func TestAnEmployeeSessionLivesWhileItIsUsedAndEndsAfter30DaysWithout(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	worker := a.Employee(t, companyID, a.NewEmployee(t, companyID))

	move(t, a, worker, `UPDATE sessions SET created_at = now() - interval '400 days',
		last_seen_at = now() - interval '1 day' WHERE id = $1`)
	ok(t, call(t, a, mePath, worker, uuid.Nil()))

	// The read above moved the idle time; 29 days later the session still lives.
	move(t, a, worker, `UPDATE sessions SET last_seen_at = now() - interval '29 days' WHERE id = $1`)
	background := testkit.Request{
		Method: http.MethodGet, Path: mePath, Token: worker.Token, Header: http.Header{"X-Background-Read": {"true"}},
	}
	require.Equal(t, http.StatusOK, a.Do(t, background).Status)
	require.Equal(t, 1, a.Count(t,
		`SELECT count(*) FROM sessions WHERE last_seen_at < now() - interval '28 days'`), "a background read is no use")

	move(t, a, worker, `UPDATE sessions SET last_seen_at = now() - interval '30 days 1 minute' WHERE id = $1`)
	require.Equal(t, http.StatusUnauthorized, a.Do(t, background).Status)
	refused(t, call(t, a, mePath, worker, uuid.Nil()))
}

// S31.
func TestAReadThatAPersonAskedForMovesTheIdleTime(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)
	move(t, a, hr, `UPDATE sessions SET last_seen_at = now() - interval '10 minutes' WHERE id = $1`)

	ok(t, call(t, a, keyedPath, hr, companyID))

	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM sessions WHERE last_seen_at > now() - interval '1 minute'`))
}

// AC16 and AC17.
func TestACompanyWithoutARoleIsNotFound(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	sari := a.HR(t, ptA, permission.AccountAccess)
	groupOnly := a.Group(t, permission.AccountSetupAccess)

	ok(t, call(t, a, keyedPath, sari, ptA))
	hidden(t, call(t, a, keyedPath, sari, ptB))
	hidden(t, call(t, a, sessionPath, sari, ptB))
	hidden(t, call(t, a, keyedPath, sari, uuid.NewV7()))
	hidden(t, call(t, a, keyedPath, groupOnly, ptA))
	hidden(t, call(t, a, sessionPath, groupOnly, ptA))
}

func TestAnInactiveCompanyIsNotFoundForEverybody(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	hr := a.HR(t, companyID, permission.AccountAccess)
	system := a.System(t)
	_, err := a.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive'`)
	require.NoError(t, err)

	hidden(t, call(t, a, keyedPath, hr, companyID))
	hidden(t, call(t, a, keyedPath, system, companyID))
}

func TestOneRoleGivesKeysInItsCompanyOnly(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	sari := a.HR(t, ptA, permission.AccountAccess)
	a.GiveCompanyRole(t, sari.AccountID, ptB) // a role without keys

	require.Equal(t, keyNames(permission.AccountAccess), ok(t, call(t, a, sessionPath, sari, ptA)).Keys)
	require.Empty(t, ok(t, call(t, a, sessionPath, sari, ptB)).Keys)
	testkit.RequireError(t, call(t, a, keyedPath, sari, ptB), http.StatusForbidden, apierror.CodePermissionDenied)
}

// An unknown key, and a key of the other scope, give nothing.
func TestOnlyAKeyOfTheRegistryAndOfItsScopeCounts(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	sari := a.HR(t, companyID, unknownKey, permission.AccountSetupAccess)
	a.GiveGroupRole(t, sari.AccountID, unknownKey, permission.AccountAccess)

	inCompany := ok(t, call(t, a, sessionPath, sari, companyID))
	inGroup := ok(t, call(t, a, sessionPath, sari, uuid.Nil()))

	require.Empty(t, inCompany.Keys)
	require.False(t, inCompany.Unknown)
	require.Empty(t, inGroup.Keys)
	require.False(t, inGroup.Unknown)
}

func TestTheGroupModeGivesTheKeysOfTheGroupRole(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	sari := a.HR(t, companyID, permission.AccountAccess)
	a.GiveGroupRole(t, sari.AccountID, permission.AccountSetupAccess)

	seen := ok(t, call(t, a, groupPath, sari, uuid.Nil()))

	require.Equal(t, keyNames(permission.AccountSetupAccess), seen.Keys)
	require.Equal(t, uuid.Nil().String(), seen.CompanyID)
}

// The own-account group needs no key, and without a Company it needs no role either.
func TestTheOwnAccountGroupNeedsNoKey(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	sari := a.HR(t, companyID)
	groupOnly := a.Group(t)

	seen := ok(t, call(t, a, sessionPath, sari, companyID))
	require.Equal(t, companyID.String(), seen.CompanyID)
	require.Equal(t, sari.AccountID.String(), seen.AccountID)
	require.Equal(t, sari.SessionID.String(), seen.SessionID)
	ok(t, call(t, a, sessionPath, sari, uuid.Nil()))
	ok(t, call(t, a, sessionPath, groupOnly, uuid.Nil()))
}

// AC37 and AC38: the system role takes every key from the registry, without a row for any key or Company.
func TestTheSystemRoleHoldsEveryKeyInEveryActiveCompany(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	ptA := a.NewCompany(t)
	rudi := a.System(t)
	a.GiveCompanyRole(t, rudi.AccountID, ptA) // a role without keys changes nothing
	ptB := a.NewCompany(t)                    // made after the role was given

	for _, companyID := range []uuid.UUID{ptA, ptB} {
		require.Equal(t, keyNames(permission.All(permission.Company)...), ok(t, call(t, a, sessionPath, rudi, companyID)).Keys)
	}
	require.Equal(t, keyNames(permission.All(permission.Group)...), ok(t, call(t, a, sessionPath, rudi, uuid.Nil())).Keys)
	require.Zero(t, a.Count(t, `SELECT count(*) FROM group_role_keys k JOIN group_roles r ON r.id = k.role_id WHERE r.is_system`))
}

func TestAMeRequestTakesThePersonAndTheCompanyFromTheSession(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	employeeID := a.NewEmployee(t, ptA)
	worker := a.Employee(t, ptA, employeeID)

	seen := ok(t, call(t, a, mePath, worker, ptB)) // the header is ignored

	require.Equal(t, employeeID.String(), seen.EmployeeID)
	require.Equal(t, ptA.String(), seen.CompanyID)
	require.Empty(t, seen.Keys)
}

func TestAMeRequestNeedsAnActiveEmployeeInAnActiveCompany(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	employeeID := a.NewEmployee(t, companyID)
	worker := a.Employee(t, companyID, employeeID)
	exec := func(sql string) {
		_, err := a.Owner.Exec(t.Context(), sql)
		require.NoError(t, err)
	}

	ok(t, call(t, a, mePath, worker, uuid.Nil()))
	a.EndEmployment(t, employeeID)
	refused(t, call(t, a, mePath, worker, uuid.Nil()))
	exec(`UPDATE employee_periods SET last_day = NULL, end_reason = NULL, ends_at = NULL`)
	exec(`UPDATE companies SET status = 'inactive'`)
	refused(t, call(t, a, mePath, worker, uuid.Nil()))
}

func TestAnEmployeeSessionWithoutAnEmployeeIsRefused(t *testing.T) {
	parallel(t)
	a := newProbes(t)
	companyID := a.NewCompany(t)
	worker := a.Employee(t, companyID, a.NewEmployee(t, companyID))
	_, err := a.Owner.Exec(t.Context(), `DELETE FROM account_employees`)
	require.NoError(t, err)

	refused(t, call(t, a, mePath, worker, uuid.Nil()))
}

// T09: the guard runs on every request, so its statements do not grow with the rights of the Account.
func TestTheStatementsOfARequestDoNotGrowWithTheRights(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	service := auth.New(auth.Deps{Pool: a.App, Companies: company.New(company.Deps{}), EmployeeFacts: employee.FactsOf, Organization: organization.New(organization.Deps{})})
	companyID := a.NewCompany(t)
	many := make([]permission.Key, 20)
	for i := range many {
		many[i] = permission.Key("contoh:" + string(rune('a'+i)))
	}
	count := func(session testkit.Session, audience actor.Audience, claimed *uuid.UUID) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			_, err := service.Authenticate(ctx, actor.Credentials{Token: session.Token, Audience: audience, CompanyID: claimed})
			require.NoError(t, err)
		})
	}

	// Session, idle time, Company, Group role, and Company role, each transaction with its BEGIN and COMMIT.
	require.Equal(t, int64(10), count(a.HR(t, companyID, permission.AccountAccess), actor.AudienceHR, &companyID))
	require.Equal(t, int64(10), count(a.HR(t, companyID, many...), actor.AudienceHR, &companyID))
	// Session, idle time, bound Employee, Company, and Employee.
	require.Equal(t, int64(13), count(a.Employee(t, companyID, a.NewEmployee(t, companyID)), actor.AudienceEmployee, nil))
}

func TestAnUnknownAudienceIsRefused(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	service := auth.New(auth.Deps{Pool: a.App, Companies: company.New(company.Deps{}), EmployeeFacts: employee.FactsOf, Organization: organization.New(organization.Deps{})})
	hr := a.HR(t, a.NewCompany(t))

	_, err := service.Authenticate(t.Context(), actor.Credentials{Token: hr.Token, Audience: "other"})

	require.Equal(t, apierror.Unauthenticated(), err)
}
