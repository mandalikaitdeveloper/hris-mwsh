package organization_test

import (
	"net/http"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

const positionsPath = "/hr/group/positions"

func newPosition(t *testing.T, kit *testkit.DB, name string) uuid.UUID {
	t.Helper()
	id := kit.NewPosition(t)
	_, err := kit.Owner.Exec(t.Context(), `UPDATE positions SET name = $2 WHERE id = $1`, id, name)
	require.NoError(t, err)
	return id
}

// caller sends requests of one session to the Group addresses.
type caller struct {
	app   *testkit.App
	token string
}

func (c caller) do(t *testing.T, method, path string, in any) testkit.Response {
	t.Helper()
	return c.app.Do(t, testkit.Request{Method: method, Path: path, Token: c.token, Body: in})
}

func (c caller) positions(t *testing.T) []organization.PositionDTO {
	t.Helper()
	return answer[organization.PositionList](t, c.do(t, http.MethodGet, positionsPath, nil), http.StatusOK).Items
}

func (c caller) addPosition(t *testing.T, name string) organization.PositionDTO {
	t.Helper()
	return answer[organization.PositionDTO](t, c.do(t, http.MethodPost, positionsPath, body{"name": name}), http.StatusCreated)
}

func positionDesk(t *testing.T, app *testkit.App) caller {
	t.Helper()
	return caller{app: app, token: app.Group(t, groupMode.read, groupMode.write, groupMode.delete).Token}
}

func order(positions ...organization.PositionDTO) body {
	items := make([]body, len(positions))
	for i, one := range positions {
		items[i] = body{"id": one.ID, "version": one.Version}
	}
	return body{"positions": items}
}

// BR3
func TestThePositionsAreOneRankedListOfTheGroup(t *testing.T) {
	app := testkit.NewApp(t)
	c := positionDesk(t, app)
	require.JSONEq(t, `{"items": []}`, string(c.do(t, http.MethodGet, positionsPath, nil).Body))
	staff, manager, direktur := c.addPosition(t, "Staff"), c.addPosition(t, " Manager "), c.addPosition(t, "Direktur")
	require.Equal(t, organization.PositionDTO{ID: manager.ID, Name: "Manager", Rank: 2, Version: 1}, manager)

	res := c.do(t, http.MethodPut, positionsPath+"/order", order(direktur, manager, staff))
	ordered := answer[organization.PositionList](t, res, http.StatusOK).Items
	require.Equal(t, []organization.PositionDTO{
		{ID: direktur.ID, Name: "Direktur", Rank: 1, Version: 2},
		{ID: manager.ID, Name: "Manager", Rank: 2, Version: 1}, // it did not move
		{ID: staff.ID, Name: "Staff", Rank: 3, Version: 2},
	}, ordered)
	require.Equal(t, ordered, c.positions(t))

	path := positionsPath + "/" + manager.ID.String()
	renamed := answer[organization.PositionDTO](t, c.do(t, http.MethodPatch, path, body{"name": "Kepala", "version": 1}), http.StatusOK)
	require.Equal(t, organization.PositionDTO{ID: manager.ID, Name: "Kepala", Rank: 2, Version: 2}, renamed)
	testkit.RequireError(t, c.do(t, http.MethodPatch, path, body{"name": "Lain", "version": 1}), http.StatusConflict, apierror.CodeStaleVersion)

	require.Equal(t, http.StatusNoContent, c.do(t, http.MethodDelete, path, nil).Status)
	require.Equal(t, 2, c.positions(t)[1].Rank, "the shown ranks have no gap")
	require.Equal(t, 3, c.addPosition(t, "Magang").Rank)
	testkit.RequireError(t, c.do(t, http.MethodDelete, path, nil), http.StatusNotFound, apierror.CodeNotFound)
	testkit.RequireError(t, c.do(t, http.MethodPatch, path, body{"name": "Lain", "version": 1}), http.StatusNotFound, apierror.CodeNotFound)

	require.Equal(t, []string{"organization.position_added", "organization.position_changed", "organization.position_deleted"},
		app.AuditActions(t, manager.ID))
	require.Equal(t, []string{"organization.position_added", "organization.position_ordered"}, app.AuditActions(t, staff.ID))
	require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs WHERE company_id IS NOT NULL`), "a Group change has no Company")
}

func TestAPositionNameIsUnique(t *testing.T) {
	app := testkit.NewApp(t)
	c := positionDesk(t, app)
	c.addPosition(t, "Manager")
	staff := c.addPosition(t, "Staff")

	testkit.RequireError(t, c.do(t, http.MethodPost, positionsPath, body{"name": "MANAGER"}), http.StatusConflict, apierror.CodeNameTaken)
	testkit.RequireError(t, c.do(t, http.MethodPatch, positionsPath+"/"+staff.ID.String(), body{"name": "manager", "version": 1}),
		http.StatusConflict, apierror.CodeNameTaken)
	testkit.RequireError(t, c.do(t, http.MethodPost, positionsPath, body{"name": " "}),
		http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}

// BR15: the Jabatan of every Company counts, although the Group mode sees no Company row.
func TestAPositionInUseIsNotDeleted(t *testing.T) {
	app := testkit.NewApp(t)
	c := positionDesk(t, app)
	position := c.addPosition(t, "Manager")
	ptA := app.NewCompany(t)
	groupMode.desk(t, app, ptA, groupMode.write).addRole(t, app.NewDivision(t, ptA), position.ID)

	testkit.RequireError(t, c.do(t, http.MethodDelete, positionsPath+"/"+position.ID.String(), nil), http.StatusConflict, apierror.CodeInUse)
	require.Equal(t, []string{"organization.position_added"}, app.AuditActions(t, position.ID))
}

func TestTheGroupHasAtMostFiftyPositions(t *testing.T) {
	app := testkit.NewApp(t)
	c := positionDesk(t, app)
	_, err := app.Owner.Exec(t.Context(),
		`INSERT INTO positions (id, name, rank) SELECT gen_random_uuid(), 'Isi ' || n, n FROM generate_series(1, 49) n`)
	require.NoError(t, err)

	c.addPosition(t, "Terakhir")
	testkit.RequireError(t, c.do(t, http.MethodPost, positionsPath, body{"name": "Lebih"}), http.StatusConflict, apierror.CodeLimitReached)
}

// D12: the order names every Position with the version that the page showed.
func TestAnOrderThatDoesNotMatchTheListIsRefused(t *testing.T) {
	app := testkit.NewApp(t)
	c := positionDesk(t, app)
	first, second := c.addPosition(t, "Direktur"), c.addPosition(t, "Manager")
	old := second
	old.Version = 7

	for name, in := range map[string]body{
		"a missing Position":   order(second),
		"an unknown Position":  order(second, first, organization.PositionDTO{ID: uuid.NewV7(), Version: 1}),
		"another one":          order(second, organization.PositionDTO{ID: uuid.NewV7(), Version: 1}),
		"another version":      order(old, first),
		"one Position missing": order(second, second),
	} {
		t.Run(name, func(t *testing.T) {
			testkit.RequireError(t, c.do(t, http.MethodPut, positionsPath+"/order", in), http.StatusConflict, apierror.CodeStaleVersion)
		})
	}
	testkit.RequireError(t, c.do(t, http.MethodPut, positionsPath+"/order", body{"positions": []body{}}),
		http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, []organization.PositionDTO{first, second}, c.positions(t))
}

func TestTenParallelOrdersOfOneListSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := newService(kit)
	who := groupActor(t, kit)
	first, second := kit.NewPosition(t), kit.NewPosition(t)
	in := organization.PositionOrder{Positions: []organization.PositionVersion{{ID: second, Version: 1}, {ID: first, Version: 1}}}

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.OrderPositions(t.Context(), who, in) })
	}
	wg.Wait()

	requireOneSuccess(t, errs, organization.ErrStaleVersion)
	require.Equal(t, 1, kit.Count(t, `SELECT rank FROM positions WHERE id = $1`, second))
}

func TestTenParallelAddsGetTenRanks(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, who := newService(kit), groupActor(t, kit)
	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = svc.AddPosition(t.Context(), who, organization.NewPosition{Name: "Posisi " + string(rune('A'+i))})
		})
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, 10, kit.Count(t, `SELECT max(rank) FROM positions`))
}
