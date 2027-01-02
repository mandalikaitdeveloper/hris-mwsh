package auth_test

import (
	"fmt"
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

func namesOf(page peoplePage) []string {
	names := make([]string, len(page.Items))
	for i, row := range page.Items {
		names[i] = row.Name
	}
	return names
}

// watcher reads the people and has a name that sorts last, because the own Account is in the list too.
func watcher(t *testing.T, a *testkit.App, c caller) caller {
	t.Helper()
	run(t, a.DB, `UPDATE accounts SET display_name = 'Zz Pengamat' WHERE id = $1`, c.session.AccountID)
	return c
}

// D05, AC6, AC9: equal names keep one order over the pages, in both modes and in both directions.
func TestThePeoplePageByNumberInTheSortOrder(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	// The names sort the other way than the ids.
	var made []uuid.UUID
	for i := range 6 {
		made = append(made, namedHolder(t, a, []string{"cici", "Budi", "andi"}[i/2], companyID, role))
	}
	byUsername := slices.Clone(made)
	slices.SortFunc(byUsername, func(x, y uuid.UUID) int { return strings.Compare(usernameOf(t, a, x), usernameOf(t, a, y)) })
	up := []uuid.UUID{made[4], made[5], made[2], made[3], made[0], made[1]}

	for name, who := range map[string]caller{
		"Company mode": watcher(t, a, peopleHR(t, a, companyID)), "Group mode": watcher(t, a, peopleGroup(t, a)),
	} {
		for sort, want := range map[string][]uuid.UUID{
			"": up, "name": up, "-name": reversed(up), "username": byUsername, "-username": reversed(byUsername),
		} {
			t.Run(name+" "+sort, func(t *testing.T) {
				body := fields{"limit": 2}
				if sort != "" {
					body["sort"] = sort
				}
				var found []uuid.UUID
				total := who.search(t, a, fields{}).Total
				for number := 1; number <= (total+1)/2; number++ {
					body["page"] = number
					page := who.search(t, a, body)
					require.Equal(t, []int{total, number, 2}, []int{page.Total, page.Page, page.Limit})
					for _, row := range page.Items {
						if slices.Contains(made, row.ID) {
							found = append(found, row.ID)
						}
					}
				}
				require.Equal(t, want, found)
			})
		}
	}
}

func reversed(ids []uuid.UUID) []uuid.UUID {
	out := slices.Clone(ids)
	slices.Reverse(out)
	return out
}

func TestThePeopleShow20RowsByDefaultAndTheTrueTotal(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	for i := range 20 {
		namedHolder(t, a, fmt.Sprintf("Orang %02d", i), companyID, role)
	}
	who := watcher(t, a, peopleHR(t, a, companyID))

	page := who.search(t, a, fields{})
	require.Len(t, page.Items, 20)
	require.Equal(t, []int{21, 1, 20}, []int{page.Total, page.Page, page.Limit})
	require.Equal(t, []string{"Zz Pengamat"}, namesOf(who.search(t, a, fields{"page": 2})))
	// AC10: a page after the last one has the true total.
	after := who.search(t, a, fields{"page": 3})
	require.Equal(t, peoplePage{Items: []personRow{}, Total: 21, Page: 3, Limit: 20}, after)
	// The total follows the filter.
	require.Equal(t, 1, who.search(t, a, fields{"q": "Orang 07", "limit": 1}).Total)
}

// BR17, S05: a Company sees the people with a Jabatan here. A row names no other Company and no Group role.
func TestTheListOfACompanyHoldsItsPeopleOnly(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	manager, lead := namedRole(t, a, ptA, "HR", "Manager"), namedRole(t, a, ptB, "Gudang", "Lead")
	budi := namedHolder(t, a, "Budi", ptA, manager)
	hold(t, a, budi, ptB, lead)
	holdGroup(t, a, budi, a.NewGroupRole(t))
	namedHolder(t, a, "Cici", ptB, lead)
	employeeOnly := a.NewAccount(t)
	bindEmployee(t, a, employeeOnly, ptA)
	sari := watcher(t, a, peopleHR(t, a, ptA))

	page := sari.search(t, a, fields{})

	require.Equal(t, []string{"Budi", "Zz Pengamat"}, namesOf(page))
	role := "HR · Manager"
	require.Equal(t, personRow{ID: budi, Name: "Budi", Username: usernameOf(t, a, budi), RoleName: &role, AccessState: "no_password"}, page.Items[0])
	raw := sari.send(t, a, http.MethodPost, companyPeople+"/search", fields{}).Body
	require.NotContains(t, string(raw), "group_role_name")
	require.NotContains(t, string(raw), "Gudang")
	// The filter by a Company belongs to the Group.
	res := sari.send(t, a, http.MethodPost, companyPeople+"/search", fields{"company_id": ptB})
	testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}

func TestTheGroupFindsPeopleByTextCompanyAndAccess(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB, nobody, closed := a.NewCompany(t), a.NewCompany(t), a.NewCompany(t), a.NewCompany(t)
	closeCompany(t, a, closed)
	budi := namedHolder(t, a, "Budi Santoso", ptA, a.NewCompanyRole(t, ptA))
	hold(t, a, budi, ptB, a.NewCompanyRole(t, ptB))
	setPassword(t, a, budi, "hash")
	rina := namedHolder(t, a, "Rina 100%", ptB, a.NewCompanyRole(t, ptB))
	closeAccount(t, a, rina)
	central := a.NewGroupRole(t)
	run(t, a.DB, `UPDATE group_roles SET name = 'HR Pusat' WHERE id = $1`, central)
	dewi := a.NewAccount(t)
	run(t, a.DB, `UPDATE accounts SET display_name = 'Dewi' WHERE id = $1`, dewi)
	holdGroup(t, a, dewi, central)
	who := watcher(t, a, peopleGroup(t, a))

	for name, test := range map[string]struct {
		body fields
		want []string
	}{
		"everybody":             {fields{}, []string{"Budi Santoso", "Dewi", "Rina 100%", "Zz Pengamat"}},
		"a part of the name":    {fields{"q": " santo "}, []string{"Budi Santoso"}},
		"the username":          {fields{"q": usernameOf(t, a, dewi)}, []string{"Dewi"}},
		"a percent sign":        {fields{"q": "%"}, []string{"Rina 100%"}},
		"nothing":               {fields{"q": "tidak ada"}, []string{}},
		"PT A":                  {fields{"company_id": ptA}, []string{"Budi Santoso"}},
		"PT B":                  {fields{"company_id": ptB}, []string{"Budi Santoso", "Rina 100%"}},
		"a Company with nobody": {fields{"company_id": nobody}, []string{}},
		"active":                {fields{"access": "active"}, []string{"Budi Santoso"}},
		"closed":                {fields{"access": "closed"}, []string{"Rina 100%"}},
		"no password":           {fields{"access": "no_password"}, []string{"Dewi", "Zz Pengamat"}},
		"all filters":           {fields{"access": "closed", "company_id": ptB, "q": "rina"}, []string{"Rina 100%"}},
	} {
		require.Equal(t, test.want, namesOf(who.search(t, a, test.body)), name)
	}
	role := "HR Pusat"
	require.Equal(t, &role, who.search(t, a, fields{"q": "dewi"}).Items[0].GroupRoleName)
	for _, companyID := range []uuid.UUID{closed, uuid.NewV7(), uuid.Nil()} {
		res := who.send(t, a, http.MethodPost, groupPeople+"/search", fields{"company_id": companyID})
		testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	}
}

func TestAWrongSearchIsRefusedAtItsField(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	who := peopleGroup(t, a)

	for name, test := range map[string]struct {
		body fields
		path string
	}{
		"the old cursor":    {fields{"cursor": "bukan"}, "cursor"},
		"a page before 1":   {fields{"page": -1}, "page"},
		"a far page":        {fields{"page": 1001}, "page"},
		"an unknown sort":   {fields{"sort": "email"}, "sort"},
		"SQL as a sort":     {fields{"sort": "name; DROP TABLE accounts"}, "sort"},
		"a page of nothing": {fields{"limit": -1}, "limit"},
		"a large page":      {fields{"limit": 101}, "limit"},
		"another state":     {fields{"access": "lain"}, "access"},
		"a long text":       {fields{"q": string(make([]byte, 65))}, "q"},
		"a zero":            {fields{"q": "a\x00"}, "q"},
		"another field":     {fields{"email": "a@b.test"}, "email"},
	} {
		t.Run(name, func(t *testing.T) {
			res := who.send(t, a, http.MethodPost, groupPeople+"/search", test.body)
			found := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.Equal(t, test.path, found.Details[0].Path)
		})
	}
}

// AC17, BR17: what Sari reads about a person of both Companies names PT B nowhere.
func TestAC17TheDetailInACompanyNamesNoOtherAccess(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := newNamedCompany(t, a, "PT A", "active"), newNamedCompany(t, a, "PT Rahasia", "active")
	closed := newNamedCompany(t, a, "PT Tutup", "inactive")
	manager, lead := namedRole(t, a, ptA, "HR", "Manager"), namedRole(t, a, ptB, "Gudang", "Lead")
	budi := namedHolder(t, a, "Budi", ptA, manager)
	hold(t, a, budi, ptB, lead)
	hold(t, a, budi, closed, namedRole(t, a, closed, "Arsip", "Kepala"))
	central := a.NewGroupRole(t)
	run(t, a.DB, `UPDATE group_roles SET name = 'Role Pusat' WHERE id = $1`, central)
	holdGroup(t, a, budi, central)
	bindEmployee(t, a, budi, ptB)
	sari, rina := peopleHR(t, a, ptA), peopleGroup(t, a)

	res := sari.read(t, a, budi)
	found := decoded[companyPerson](t, res, http.StatusOK)

	profile := personProfile{ID: budi, Name: "Budi", Username: usernameOf(t, a, budi), AccessState: "no_password", Version: 1}
	require.Equal(t, companyPerson{personProfile: profile, Role: &heldRole{ID: manager, Name: "HR · Manager"}}, found)
	for _, hidden := range []string{"Rahasia", "Gudang", "Pusat", "Tutup", "Arsip", ptB.String(), "group"} {
		require.NotContains(t, string(res.Body), hidden)
	}

	// The Group sees each active Company, sorted by name, and the Employee.
	profile.NameFromEmployee = true
	require.Equal(t, groupPerson{
		personProfile: profile, GroupRole: &heldGroupRole{ID: central, Name: "Role Pusat"},
		Roles: []heldCompanyRole{
			{CompanyID: ptA, CompanyName: "PT A", RoleID: manager, RoleName: "HR · Manager"},
			{CompanyID: ptB, CompanyName: "PT Rahasia", RoleID: lead, RoleName: "Gudang · Lead"},
		},
	}, decoded[groupPerson](t, rina.read(t, a, budi), http.StatusOK))
}

// "Belongs to this Company" is a Jabatan here or an Employee here. Everybody else is not found.
func TestAPersonBelongsToACompanyByAJabatanOrAnEmployee(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	byRole := namedHolder(t, a, "Budi", ptA, a.NewCompanyRole(t, ptA))
	byEmployee, foreign, nobody := a.NewAccount(t), namedHolder(t, a, "Cici", ptB, a.NewCompanyRole(t, ptB)), a.NewAccount(t)
	bindEmployee(t, a, byEmployee, ptA)
	sari, rina := peopleHR(t, a, ptA), peopleGroup(t, a)

	require.False(t, decoded[companyPerson](t, sari.read(t, a, byRole), http.StatusOK).NameFromEmployee)
	employee := decoded[companyPerson](t, sari.read(t, a, byEmployee), http.StatusOK)
	require.True(t, employee.NameFromEmployee)
	require.Nil(t, employee.Role)
	for _, id := range []uuid.UUID{foreign, nobody, uuid.NewV7()} {
		testkit.RequireError(t, sari.read(t, a, id), http.StatusNotFound, apierror.CodeNotFound)
	}
	bare := decoded[groupPerson](t, rina.read(t, a, nobody), http.StatusOK)
	require.Nil(t, bare.GroupRole)
	require.Equal(t, []heldCompanyRole{}, bare.Roles)
	testkit.RequireError(t, rina.read(t, a, uuid.NewV7()), http.StatusNotFound, apierror.CodeNotFound)
}

// N5: the page of a role names its holders.
func TestTheRightsPageNamesTheHolders(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	budi := namedHolder(t, a, "Budi Santoso", companyID, role)
	hr := caller{session: a.HR(t, companyID, permission.OrganizationRead), companyID: companyID}

	res := hr.send(t, a, http.MethodGet, "/hr/organization/roles/"+role.String(), nil)

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Contains(t, string(res.Body), fmt.Sprintf(
		`"holders":[{"account_id":"%s","name":"Budi Santoso","username":"%s"}]`, budi, usernameOf(t, a, budi)))
}
