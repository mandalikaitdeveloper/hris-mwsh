package organization_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// AC5: "Kelola" reads and changes the Divisions.
func TestADivisionIsAddedRenamedMovedAndDeleted(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.desk(t, app, ptA, m.read, m.write, m.delete)

		direksi := d.addDivision(t, "  Direksi ", nil)
		require.Equal(t, organization.DivisionDTO{ID: direksi.ID, Name: "Direksi", Version: 1}, direksi)
		hr := d.addDivision(t, "HR", &direksi.ID)
		require.Equal(t, &direksi.ID, hr.ParentID)
		path := "/divisions/" + hr.ID.String()

		renamed := answer[organization.DivisionDTO](t, d.do(t, http.MethodPatch, path, body{"name": "SDM", "version": 1}), http.StatusOK)
		require.Equal(t, organization.DivisionDTO{ID: hr.ID, ParentID: &direksi.ID, Name: "SDM", Version: 2}, renamed,
			"a parent that is not sent stays")
		moved := answer[organization.DivisionDTO](t, d.do(t, http.MethodPatch, path, body{"parent_id": nil, "version": 2}), http.StatusOK)
		require.Equal(t, organization.DivisionDTO{ID: hr.ID, Name: "SDM", Version: 3}, moved, "null moves it to the top")
		same := answer[organization.DivisionDTO](t, d.do(t, http.MethodPatch, path, body{"name": "SDM", "version": 3}), http.StatusOK)
		require.Equal(t, moved, same, "no change writes nothing")
		require.Equal(t, []organization.DivisionDTO{direksi, moved}, d.divisions(t))

		require.Equal(t, http.StatusNoContent, d.do(t, http.MethodDelete, path, nil).Status)
		require.Equal(t, []organization.DivisionDTO{direksi}, d.divisions(t))
		require.Equal(t, []string{
			"organization.division_added", "organization.division_changed", "organization.division_changed",
			"organization.division_deleted",
		}, app.AuditActions(t, hr.ID))
		require.Equal(t, 4, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND company_id = $2 AND account_id = $3`,
			hr.ID, ptA, d.session.AccountID), "the entry belongs to the Company in both modes")
		require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{name}'`, hr.ID))
		require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{parent_id}'`, hr.ID))
	})
}

// AC1
func TestADivisionNeverMovesBelowItselfOrIntoAnotherCompany(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.desk(t, app, app.NewCompany(t), m.read, m.write)
		direksi := d.addDivision(t, "Direksi", nil)
		operasional := d.addDivision(t, "Operasional", &direksi.ID)
		gudang := d.addDivision(t, "Gudang", &operasional.ID)
		foreign := app.NewDivision(t, app.NewCompany(t))
		before := d.structure(t)
		move := func(to uuid.UUID) testkit.Response {
			return d.do(t, http.MethodPatch, "/divisions/"+direksi.ID.String(), body{"parent_id": to, "version": 1})
		}

		for _, below := range []uuid.UUID{direksi.ID, operasional.ID, gudang.ID} {
			testkit.RequireError(t, move(below), http.StatusConflict, apierror.CodeDivisionCycle)
		}
		testkit.RequireError(t, move(foreign), http.StatusNotFound, apierror.CodeNotFound)
		testkit.RequireError(t, d.do(t, http.MethodPost, "/divisions", body{"name": "Baru", "parent_id": foreign}),
			http.StatusNotFound, apierror.CodeNotFound)
		require.Equal(t, before, d.structure(t))
		require.Equal(t, []string{"organization.division_added"}, app.AuditActions(t, direksi.ID))
	})
}

// AC2
func TestADivisionNameIsUniqueBelowItsParent(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.desk(t, app, app.NewCompany(t), m.read, m.write)
		keuangan := d.addDivision(t, "Keuangan", nil)
		pajak := d.addDivision(t, "Pajak", nil)

		res := d.do(t, http.MethodPost, "/divisions", body{"name": "keuangan"})
		refused := testkit.RequireError(t, res, http.StatusConflict, apierror.CodeNameTaken)
		require.Equal(t, "name", refused.Details[0].Path)
		testkit.RequireError(t, d.do(t, http.MethodPatch, "/divisions/"+pajak.ID.String(), body{"name": "KEUANGAN", "version": 1}),
			http.StatusConflict, apierror.CodeNameTaken)

		d.addDivision(t, "Keuangan", &keuangan.ID)
		other := m.desk(t, app, app.NewCompany(t), m.read, m.write)
		other.addDivision(t, "Keuangan", nil)
	})
}

// BR15
func TestADivisionInUseIsNotDeleted(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.desk(t, app, app.NewCompany(t), m.read, m.write, m.delete)
		parent, withRole := d.addDivision(t, "Direksi", nil), d.addDivision(t, "HR", nil)
		d.addDivision(t, "Sekretariat", &parent.ID)
		d.addRole(t, withRole.ID, app.NewPosition(t))

		for _, id := range []uuid.UUID{parent.ID, withRole.ID} {
			testkit.RequireError(t, d.do(t, http.MethodDelete, "/divisions/"+id.String(), nil), http.StatusConflict, apierror.CodeInUse)
			require.Equal(t, []string{"organization.division_added"}, app.AuditActions(t, id))
		}
	})
}

func TestTheTreeHasAtMostTenLevels(t *testing.T) {
	app := testkit.NewApp(t)
	d := companyMode.desk(t, app, app.NewCompany(t), companyMode.read, companyMode.write)
	chain := make([]uuid.UUID, 10)
	var parent *uuid.UUID
	for i := range chain {
		chain[i] = d.addDivision(t, fmt.Sprintf("Tingkat %d", i+1), parent).ID
		parent = &chain[i]
	}

	testkit.RequireError(t, d.do(t, http.MethodPost, "/divisions", body{"name": "Tingkat 11", "parent_id": parent}),
		http.StatusConflict, apierror.CodeLimitReached)
	// A move counts the levels below the moved Division too.
	top := d.addDivision(t, "Lain", nil)
	child := d.addDivision(t, "Bawahan", &top.ID).ID
	move := func(id, to uuid.UUID) testkit.Response {
		return d.do(t, http.MethodPatch, "/divisions/"+id.String(), body{"parent_id": to, "version": 1})
	}
	testkit.RequireError(t, move(top.ID, chain[8]), http.StatusConflict, apierror.CodeLimitReached)
	require.Equal(t, http.StatusOK, move(child, chain[8]).Status)
	require.Equal(t, http.StatusOK, move(top.ID, chain[8]).Status)
}

func TestACompanyHasAtMostFiveHundredDivisions(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	_, err := app.Owner.Exec(t.Context(), `
		INSERT INTO divisions (id, company_id, name) SELECT gen_random_uuid(), $1, 'Divisi ' || n FROM generate_series(1, 498) n`, ptA)
	require.NoError(t, err)
	d := companyMode.desk(t, app, ptA, companyMode.read, companyMode.write) // the Jabatan of the actor needs one more

	d.addDivision(t, "Terakhir", nil)
	testkit.RequireError(t, d.do(t, http.MethodPost, "/divisions", body{"name": "Lebih"}), http.StatusConflict, apierror.CodeLimitReached)
	require.Equal(t, 500, app.Count(t, `SELECT count(*) FROM divisions`))
}

func TestABadDivisionIsRefusedByItsField(t *testing.T) {
	app := testkit.NewApp(t)
	d := companyMode.desk(t, app, app.NewCompany(t), companyMode.read, companyMode.write)
	id := d.addDivision(t, "HR", nil).ID.String()
	for name, test := range map[string]struct {
		method, path string
		in           body
		field        string
	}{
		"no name":        {http.MethodPost, "/divisions", body{}, "name"},
		"spaces only":    {http.MethodPost, "/divisions", body{"name": "   "}, "name"},
		"long name":      {http.MethodPost, "/divisions", body{"name": strings.Repeat("a", 101)}, "name"},
		"bad parent":     {http.MethodPost, "/divisions", body{"name": "A", "parent_id": "x"}, "parent_id"},
		"foreign field":  {http.MethodPost, "/divisions", body{"name": "A", "company_id": uuid.NewV7()}, "company_id"},
		"no version":     {http.MethodPatch, "/divisions/" + id, body{"name": "A"}, "version"},
		"spaces on edit": {http.MethodPatch, "/divisions/" + id, body{"name": " ", "version": 1}, "name"},
		"bad new parent": {http.MethodPatch, "/divisions/" + id, body{"parent_id": "x", "version": 1}, "parent_id"},
	} {
		t.Run(name, func(t *testing.T) {
			refused := testkit.RequireError(t, d.do(t, test.method, test.path, test.in), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.Len(t, refused.Details, 1)
			require.Equal(t, test.field, refused.Details[0].Path)
		})
	}
}

// D12: of ten changes at one version one is saved.
func TestTenParallelRenamesAtOneVersionSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller, id := companyActor(t, kit, ptA), kit.NewDivision(t, ptA)

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			name := fmt.Sprintf("Nama %d", i)
			_, errs[i] = svc.ChangeDivision(t.Context(), caller, ptA, id, organization.DivisionChange{Name: &name, Version: 1})
		})
	}
	wg.Wait()

	requireOneSuccess(t, errs, organization.ErrStaleVersion)
	require.Equal(t, 2, kit.Count(t, `SELECT version FROM divisions WHERE id = $1`, id))
	require.Equal(t, []string{"organization.division_changed"}, kit.AuditActions(t, id))
}

// AB2: each of the two moves is right alone. Together they would form a cycle.
func TestTwoMovesAtOnceNeverFormACycle(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := newService(kit)
	for range 10 {
		ptA := kit.NewCompany(t)
		caller, a, b := companyActor(t, kit, ptA), kit.NewDivision(t, ptA), kit.NewDivision(t, ptA)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, pair := range [][2]uuid.UUID{{a, b}, {b, a}} {
			wg.Go(func() {
				_, errs[i] = svc.ChangeDivision(t.Context(), caller, ptA, pair[0],
					organization.DivisionChange{ParentID: organization.ParentChoice{Sent: true, ID: &pair[1]}, Version: 1})
			})
		}
		wg.Wait()

		requireOneSuccess(t, errs, organization.ErrDivisionCycle)
		require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM divisions WHERE company_id = $1 AND parent_id IS NOT NULL`, ptA))
	}
}

// The held lock makes the overlap certain: the second move waits, and then it reads the first one.
func TestAMoveThatWaitedForTheLockReadsTheTreeAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, ptA := newService(kit), kit.NewCompany(t)
	caller, a, b := companyActor(t, kit, ptA), kit.NewDivision(t, ptA), kit.NewDivision(t, ptA)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer rollback(t, holder)
	_, err = holder.Exec(t.Context(),
		`SELECT pg_advisory_xact_lock(hashtextextended('organization.structure:' || $1::uuid::text, 0))`, ptA)
	require.NoError(t, err)

	moved := make(chan error, 1)
	go func() {
		_, err := svc.ChangeDivision(t.Context(), caller, ptA, a,
			organization.DivisionChange{ParentID: organization.ParentChoice{Sent: true, ID: &b}, Version: 1})
		moved <- err
	}()
	kit.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `UPDATE divisions SET parent_id = $1 WHERE id = $2`, a, b)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	require.ErrorIs(t, <-moved, organization.ErrDivisionCycle)
}
