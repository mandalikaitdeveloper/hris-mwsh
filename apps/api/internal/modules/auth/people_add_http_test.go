package auth_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func accountsOf(t *testing.T, a *testkit.App) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM accounts`)
}

// AC7, BR7, BR16: the rights for people alone finish the task, and the structure stays closed.
func TestAC7ThePeopleRightsAloneAddAPerson(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	staff := namedRole(t, a, companyID, "Gudang", "Staff", permission.AccountRead)
	namedRole(t, a, companyID, "HR", "Manager", permission.OrganizationGrant) // more than the actor holds
	sari := peopleHR(t, a, companyID)

	type choices struct {
		Items []struct {
			ID    uuid.UUID `json:"id"`
			Label string    `json:"label"`
			Hint  string    `json:"hint"`
		} `json:"items"`
	}
	options := decoded[choices](t, sari.send(t, a, http.MethodGet, "/hr/organization/roles/options", nil), http.StatusOK)
	// The own Jabatan and "Gudang · Staff". The one with more rights is no choice.
	options.Items = slices.DeleteFunc(options.Items, func(one struct {
		ID    uuid.UUID `json:"id"`
		Label string    `json:"label"`
		Hint  string    `json:"hint"`
	},
	) bool {
		require.NotEqual(t, "HR · Manager", one.Label)
		return one.Label != "Gudang · Staff"
	})
	require.Len(t, options.Items, 1)
	added := decoded[addedPerson](t, sari.add(t, a, fields{
		"name": " Budi Santoso ", "email": "Budi@Contoh.Test", "role_id": options.Items[0].ID,
	}), http.StatusCreated)

	email := "budi@contoh.test"
	require.Equal(t, personProfile{
		ID: added.Account.ID, Name: "Budi Santoso", Username: "bus", Email: &email, AccessState: "no_password", Version: 1,
	}, added.Account)
	require.Equal(t, "activate", added.Link.Purpose)
	require.NotEmpty(t, added.Link.Token)
	require.Equal(t, []uuid.UUID{staff}, heldIn(t, a, added.Account.ID, companyID))
	require.Equal(t, 1, openLinks(t, a, added.Account.ID))
	testkit.RequireError(t, sari.send(t, a, http.MethodGet, "/hr/organization", nil), http.StatusForbidden, apierror.CodePermissionDenied)

	// S02, S28: each entry belongs to the Company, and none holds the name, the email, or the token.
	require.Equal(t, []string{"auth.account_added"}, a.AuditActions(t, added.Account.ID))
	require.Equal(t, 3, a.Count(t, `SELECT count(*) FROM audit_logs WHERE company_id = $1 AND account_id = $2
		AND action IN ('auth.account_added', 'auth.link_issued', 'organization.role_given')`, companyID, sari.session.AccountID))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM audit_logs l WHERE l::text ~* 'budi|contoh' OR strpos(l::text, $1) > 0`, added.Link.Token))
}

// AC16, BR16: one Account and one link, and both Companies open after the sign-in.
func TestAC16TheGroupAddsAPersonWithAJabatanInTwoCompanies(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := newNamedCompany(t, a, "PT A", "active"), newNamedCompany(t, a, "PT B", "active")
	roleA := namedRole(t, a, ptA, "HR", "Manager", permission.AccountRead)
	roleB := namedRole(t, a, ptB, "HR", "Lead", permission.AccountRead)
	groupRole := a.NewGroupRole(t, permission.AccountSetupRead)
	rina := peopleGroup(t, a, permission.OrganizationSetupGrant)
	before := accountsOf(t, a)

	added := decoded[addedPerson](t, rina.add(t, a, fields{
		"name":  "Sari Wulandari",
		"roles": []fields{{"company_id": ptA, "role_id": roleA}, {"company_id": ptB, "role_id": roleB}}, "group_role_id": groupRole,
		"reason": "first_setup",
	}), http.StatusCreated)

	require.Equal(t, before+1, accountsOf(t, a))
	require.Equal(t, 1, openLinks(t, a, added.Account.ID))
	require.Nil(t, added.Account.Email)
	for action, count := range map[string]int{"auth.account_added": 1, "auth.link_issued": 1, "organization.group_role_given": 1} {
		require.Equal(t, count, a.Count(t, `SELECT count(*) FROM audit_logs WHERE action = $1 AND company_id IS NULL`, action), action)
	}
	require.Equal(t, 2, a.Count(t, `SELECT count(DISTINCT company_id) FROM audit_logs WHERE action = 'organization.role_given'`))

	requireDone(t, redeem(t, a, added.Link.Token, newPassword))
	step := decoded[hrStep](t, post(t, a, hrSignInPath, signInBody(added.Account.Username, newPassword)), http.StatusOK)
	session := confirmSetup(t, a, step.Challenge, setUp(t, a, step.Challenge).Secret)
	found := getHRSession(t, a, session.Token, ptB)
	require.Len(t, found.Companies, 2)
	require.Equal(t, []string{string(permission.AccountRead)}, found.CompanyKeys)
	require.Equal(t, []string{string(permission.AccountSetupRead)}, found.GroupKeys)
}

// BR9, BR18, S14: a refusal leaves nothing behind, also not the Jabatan of the first Company.
func TestARefusedAddLeavesNothing(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	empty, strong := a.NewCompanyRole(t, ptA), a.NewCompanyRole(t, ptA, permission.OrganizationGrant)
	strongB, emptyB := a.NewCompanyRole(t, ptB, permission.AccountRead), a.NewCompanyRole(t, ptB)
	closed := a.NewCompany(t)
	closedRole := a.NewCompanyRole(t, closed)
	closeCompany(t, a, closed)
	higher := a.NewGroupRole(t, permission.GroupRoleGrant)
	var system uuid.UUID
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT id FROM group_roles WHERE is_system`).Scan(&system))
	sari, helper, rina := peopleHR(t, a, ptA), peopleGroup(t, a), peopleGroup(t, a, permission.OrganizationSetupGrant)
	role := func(companyID, roleID uuid.UUID) fields { return fields{"company_id": companyID, "role_id": roleID} }
	accounts, entries := accountsOf(t, a), a.Count(t, `SELECT count(*) FROM audit_logs`)

	for name, test := range map[string]struct {
		who    caller
		body   fields
		status int
		code   apierror.Code
		path   string
	}{
		"rights that a Company admin lacks":   {sari, fields{"role_id": strong}, 403, apierror.CodePermissionDenied, ""},
		"a Jabatan of another Company":        {sari, fields{"role_id": emptyB}, 404, apierror.CodeNotFound, ""},
		"an unknown Jabatan":                  {sari, fields{"role_id": uuid.NewV7()}, 404, apierror.CodeNotFound, ""},
		"no Jabatan at all":                   {sari, fields{"role_id": uuid.Nil()}, 404, apierror.CodeNotFound, ""},
		"without the right to give":           {helper, fields{"roles": []fields{role(ptA, empty), role(ptB, strongB)}, "reason": "other"}, 403, apierror.CodePermissionDenied, ""},
		"without a reason":                    {rina, fields{"roles": []fields{role(ptA, empty), role(ptB, strongB)}}, 422, apierror.CodeValidationFailed, "reason"},
		"an inactive Company":                 {rina, fields{"roles": []fields{role(ptA, empty), role(closed, closedRole)}}, 404, apierror.CodeNotFound, ""},
		"an unknown Company":                  {rina, fields{"roles": []fields{role(uuid.NewV7(), empty)}}, 404, apierror.CodeNotFound, ""},
		"the nil Company":                     {rina, fields{"roles": []fields{role(uuid.Nil(), empty)}}, 404, apierror.CodeNotFound, ""},
		"a Jabatan under the wrong Company":   {rina, fields{"roles": []fields{role(ptA, emptyB)}}, 404, apierror.CodeNotFound, ""},
		"a Group role with a higher right":    {rina, fields{"roles": []fields{role(ptA, empty)}, "group_role_id": higher, "reason": "other"}, 403, apierror.CodePermissionDenied, ""},
		"the system role":                     {rina, fields{"roles": []fields{}, "group_role_id": system, "reason": "other"}, 409, apierror.CodeSystemRole, ""},
		"an unknown Group role":               {rina, fields{"roles": []fields{}, "group_role_id": uuid.NewV7(), "reason": "other"}, 404, apierror.CodeNotFound, ""},
		"the nil Group role":                  {rina, fields{"roles": []fields{}, "group_role_id": uuid.Nil(), "reason": "other"}, 404, apierror.CodeNotFound, ""},
		"neither a Jabatan nor a Group role":  {rina, fields{"roles": []fields{}}, 422, apierror.CodeValidationFailed, "roles"},
		"one Company twice":                   {rina, fields{"roles": []fields{role(ptA, empty), role(ptA, empty)}}, 422, apierror.CodeValidationFailed, "roles"},
		"a field of the server, Company mode": {sari, fields{"role_id": empty, "username": "abc"}, 422, apierror.CodeValidationFailed, "username"},
		"a field of the server, Group mode":   {rina, fields{"roles": []fields{role(ptA, empty)}, "status": "active"}, 422, apierror.CodeValidationFailed, "status"},
	} {
		t.Run(name, func(t *testing.T) {
			test.body["name"] = "Budi Santoso"
			found := testkit.RequireError(t, test.who.add(t, a, test.body), test.status, test.code)
			if test.path != "" {
				require.Equal(t, test.path, found.Details[0].Path)
			}
			require.Equal(t, accounts, accountsOf(t, a))
			require.Equal(t, entries, a.Count(t, `SELECT count(*) FROM audit_logs`))
			require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links`))
		})
	}
	// A Jabatan without rights needs neither the right to give nor a reason.
	decoded[addedPerson](t, helper.add(t, a, fields{"name": "Budi Santoso", "roles": []fields{role(ptA, empty), role(ptB, emptyB)}}), http.StatusCreated)
}

func TestAWrongNameOrEmailIsRefusedAtItsField(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, sari := a.NewCompanyRole(t, companyID), peopleHR(t, a, companyID)
	person := namedHolder(t, a, "Budi", companyID, a.NewCompanyRole(t, companyID))

	for name, test := range map[string]struct {
		field string
		value any
	}{
		"empty name":            {"name", ""},
		"a name of spaces":      {"name", "   "},
		"a long name":           {"name", strings.Repeat("a", 201)},
		"a name with a control": {"name", "Budi\nSantoso"},
		"a name with a zero":    {"name", "Budi\x00"},
		"no address":            {"email", "budi"},
		"a name in the address": {"email", "Budi <budi@contoh.test>"},
		"other letters":         {"email", "büdi@contoh.test"},
		"a long address":        {"email", strings.Repeat("a", 250) + "@contoh.test"},
	} {
		t.Run(name, func(t *testing.T) {
			added := fields{"name": "Budi", "role_id": role}
			added[test.field] = test.value
			for _, res := range []testkit.Response{
				sari.add(t, a, added), sari.change(t, a, person, fields{test.field: test.value, "version": 1}),
			} {
				found := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
				require.Equal(t, test.field, found.Details[0].Path)
			}
		})
	}
	require.Equal(t, 1, versionOf(t, a, person))
}

// BR17, S15: the refusal tells nothing about the other person.
func TestATakenEmailIsRefusedAtItsFieldAndNamesNobody(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), newNamedCompany(t, a, "PT Rahasia", "active")
	other := namedHolder(t, a, "Rina Kusuma", ptB, a.NewCompanyRole(t, ptB))
	run(t, a.DB, `UPDATE accounts SET email = 'rina@contoh.test' WHERE id = $1`, other)
	role, sari := a.NewCompanyRole(t, ptA), peopleHR(t, a, ptA)
	person := namedHolder(t, a, "Budi", ptA, role)
	accounts := accountsOf(t, a)

	for _, res := range []testkit.Response{
		sari.add(t, a, fields{"name": "Budi", "email": "RINA@contoh.test", "role_id": role}),
		sari.change(t, a, person, fields{"email": "Rina@contoh.test", "version": 1}),
	} {
		found := testkit.RequireError(t, res, http.StatusConflict, apierror.CodeEmailTaken)
		require.Equal(t, "email", found.Details[0].Path)
		require.Equal(t, "taken", found.Details[0].Code)
		require.NotContains(t, strings.ToLower(string(res.Body)), "rina")
		require.NotContains(t, string(res.Body), "Rahasia")
	}
	require.Equal(t, accounts, accountsOf(t, a))
	require.Equal(t, 1, versionOf(t, a, person))
}

// BR21 of auth, T07: ten people with one name get ten usernames.
func TestTenParallelAddsOfOneNameGetTenUsernames(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, sari := a.NewCompanyRole(t, companyID), peopleHR(t, a, companyID)

	statuses := statusesOf(10, func(int) int { return sari.add(t, a, fields{"name": "Budi Santoso", "role_id": role}).Status })

	require.Equal(t, map[int]int{http.StatusCreated: 10}, statuses)
	require.Equal(t, 10, a.Count(t, `SELECT count(DISTINCT username) FROM accounts WHERE display_name = 'Budi Santoso'`))
}

// The unique constraint decides: a writer that takes no lock wins the username, and the add tries the next form.
func TestAnAddWhoseUsernameGoesAwayTakesTheNextForm(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, sari := a.NewCompanyRole(t, companyID), peopleHR(t, a, companyID)
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `INSERT INTO accounts (id, username, display_name) VALUES ($1, 'bus', 'Contoh')`, uuid.NewV7())
	require.NoError(t, err)

	answer := make(chan testkit.Response, 1)
	go func() { answer <- sari.add(t, a, fields{"name": "Budi Santoso", "role_id": role}) }()
	a.WaitForLockWaiters(t, 1)
	require.NoError(t, holder.Commit(t.Context()))

	added := decoded[addedPerson](t, <-answer, http.StatusCreated)
	require.NotEqual(t, "bus", added.Account.Username)
	require.Equal(t, "bu", added.Account.Username[:2])
}

// S15
func TestTheThirtyFirstAddOfAnAccountWaits(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, sari := a.NewCompanyRole(t, companyID), peopleHR(t, a, companyID)
	unknown := fields{"name": "Budi", "role_id": uuid.NewV7()}

	for range 30 {
		testkit.RequireError(t, sari.add(t, a, unknown), http.StatusNotFound, apierror.CodeNotFound)
	}
	testkit.RequireError(t, sari.add(t, a, fields{"name": "Budi", "role_id": role}), http.StatusTooManyRequests, apierror.CodeRateLimited)

	other := peopleHR(t, a, companyID)
	decoded[addedPerson](t, other.add(t, a, fields{"name": "Budi", "role_id": role}), http.StatusCreated)
}

// S15, BR17: a changed email gets the same answer about a taken address as an add, so both share one count.
func TestAChangedEmailCountsWithTheAdds(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	for name, test := range map[string]struct {
		who     caller
		unknown fields
	}{
		"Company mode": {peopleHR(t, a, companyID), fields{"name": "Budi", "role_id": uuid.NewV7()}},
		"Group mode": {peopleGroup(t, a), fields{
			"name": "Budi", "roles": []fields{{"company_id": companyID, "role_id": uuid.NewV7()}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			budi := namedHolder(t, a, "Budi", companyID, role)
			address := usernameOf(t, a, budi) + "@contoh.test"
			for range 15 {
				testkit.RequireError(t, test.who.add(t, a, test.unknown), http.StatusNotFound, apierror.CodeNotFound)
				// A refused change counts too.
				res := test.who.change(t, a, budi, fields{"email": address, "version": 9})
				testkit.RequireError(t, res, http.StatusConflict, apierror.CodeStaleVersion)
			}

			change := fields{"email": address, "version": 1}
			testkit.RequireError(t, test.who.change(t, a, budi, change), http.StatusTooManyRequests, apierror.CodeRateLimited)
			testkit.RequireError(t, test.who.add(t, a, test.unknown), http.StatusTooManyRequests, apierror.CodeRateLimited)
			require.Equal(t, 1, versionOf(t, a, budi))

			// A name asks nothing about another person, and another Account has its own count.
			decoded[personProfile](t, test.who.change(t, a, budi, fields{"name": "Budi Santoso", "version": 1}), http.StatusOK)
			change["version"] = 2
			decoded[personProfile](t, peopleHR(t, a, companyID).change(t, a, budi, change), http.StatusOK)
		})
	}
}

func TestAChangedEmailWithoutALimiterAnswers503(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	for name, who := range map[string]caller{"Company mode": peopleHR(t, a, companyID), "Group mode": peopleGroup(t, a)} {
		t.Run(name, func(t *testing.T) {
			budi := namedHolder(t, a, "Budi", companyID, role)
			res := who.change(t, a, budi, fields{"email": "baru@contoh.test", "version": 1})
			testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
			require.Equal(t, 1, versionOf(t, a, budi))
			decoded[personProfile](t, who.change(t, a, budi, fields{"name": "Budi Santoso", "version": 1}), http.StatusOK)
		})
	}
}

func TestAnAddWithoutALimiterAnswers503(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t, testkit.WithRedisDown())
	companyID := a.NewCompany(t)
	role, sari := a.NewCompanyRole(t, companyID), peopleHR(t, a, companyID)
	accounts := accountsOf(t, a)

	testkit.RequireError(t, sari.add(t, a, fields{"name": "Budi", "role_id": role}), http.StatusServiceUnavailable, apierror.CodeUnavailable)
	require.Equal(t, accounts, accountsOf(t, a))
}
