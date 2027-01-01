package auth_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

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

	require.Equal(t, groupSetup{WithoutStructure: []setupCompany{}, WithoutPeople: []setupCompany{}}, getSetup(t, a, rina))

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
