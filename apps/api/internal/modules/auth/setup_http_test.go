package auth_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

type setupCompany struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type groupSetup struct {
	GroupName        *string        `json:"group_name"`
	ActiveCompanies  int            `json:"active_companies"`
	WithoutStructure []setupCompany `json:"without_structure"`
	WithoutPeople    []setupCompany `json:"without_people"`
	WithoutLocations []setupCompany `json:"without_locations"`
}

const setupSummaryPath = "/hr/group/setup"

func getSetup(t *testing.T, a *testkit.App, c caller) groupSetup {
	t.Helper()
	return decoded[groupSetup](t, c.send(t, a, http.MethodGet, setupSummaryPath, nil), http.StatusOK)
}

// AC1 of company: the start page of the Group, from an empty Group on.
func TestTheSetupSummaryNamesWhatIsLeft(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	rina := caller{session: a.Group(t, permission.CompanySetupRead)}

	require.Equal(t, groupSetup{
		WithoutStructure: []setupCompany{}, WithoutPeople: []setupCompany{}, WithoutLocations: []setupCompany{},
	}, getSetup(t, a, rina))

	run(t, a.DB, `INSERT INTO group_profile (name) VALUES ('Grup Contoh')`)
	done := newNamedCompany(t, a, "PT Selesai", "active")
	namedHolder(t, a, "Budi", done, a.NewCompanyRole(t, done, permission.AccountRead))
	empty := newNamedCompany(t, a, "PT Kosong", "active")
	noHolder := newNamedCompany(t, a, "PT Jabatan", "active")
	a.NewCompanyRole(t, noHolder, permission.AccountRead)
	noRight := newNamedCompany(t, a, "PT Tanpa Hak", "active")
	namedHolder(t, a, "Cici", noRight, a.NewCompanyRole(t, noRight))
	unknownRight := newNamedCompany(t, a, "PT Hak Lama", "active")
	namedHolder(t, a, "Dodi", unknownRight, a.NewCompanyRole(t, unknownRight, "gone:read"))
	left := newNamedCompany(t, a, "PT Ditutup", "active")
	closeAccount(t, a, namedHolder(t, a, "Eka", left, a.NewCompanyRole(t, left, permission.AccountRead)))
	newNamedCompany(t, a, "PT Nonaktif", "inactive")
	a.System(t) // the system role opens each Company and does not count

	found := getSetup(t, a, rina)

	require.Equal(t, "Grup Contoh", *found.GroupName)
	require.Equal(t, 6, found.ActiveCompanies)
	require.Equal(t, []setupCompany{{empty, "PT Kosong"}}, found.WithoutStructure)
	require.Equal(t, []setupCompany{
		{left, "PT Ditutup"}, {unknownRight, "PT Hak Lama"}, {noHolder, "PT Jabatan"}, {empty, "PT Kosong"}, {noRight, "PT Tanpa Hak"},
	}, found.WithoutPeople)
	raw := rina.send(t, a, http.MethodGet, setupSummaryPath, nil).Body
	require.NotContains(t, string(raw), "Eka", "the summary holds no person")
}

// newLocation adds a Location with the status as the owner of the tables.
func newLocation(t *testing.T, a *testkit.App, companyID uuid.UUID, code, status string) {
	t.Helper()
	run(t, a.DB, `INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone, status)
		VALUES ($1, $2, $3, $3, 'office', 'Jalan Contoh 1', '31.71.01', 'Asia/Jakarta', $4)`, uuid.NewV7(), companyID, code, status)
}

// AC16 of location, BR15: the step "Lokasi" names each active Company without an active Location. The service on the
// pool of the owner passes the policies, so only the filter of the count keeps the Companies apart (S09, T10).
func TestTheSetupSummaryNamesTheCompaniesWithoutAnActiveLocation(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	rina := caller{session: a.Group(t, permission.CompanySetupRead)}
	ptA := newNamedCompany(t, a, "PT A", "active")
	ptB := newNamedCompany(t, a, "PT B", "active")
	closed := newNamedCompany(t, a, "PT Nonaktif", "inactive")
	newLocation(t, a, ptA, "A-1", "active")
	newLocation(t, a, ptB, "B-1", "inactive")
	newLocation(t, a, closed, "N-1", "active")
	want := []setupCompany{{ptB, "PT B"}}

	found := getSetup(t, a, rina)
	require.Equal(t, want, found.WithoutLocations)
	require.Equal(t, 2, found.ActiveCompanies)

	unguarded, err := peopleService(a.Owner).SetupSummary(t.Context())
	require.NoError(t, err)
	require.Equal(t, []auth.SetupCompanyDTO{{ID: ptB, Name: "PT B"}}, unguarded.WithoutLocations)

	newLocation(t, a, ptB, "B-2", "active")
	require.Empty(t, getSetup(t, a, rina).WithoutLocations)
}
