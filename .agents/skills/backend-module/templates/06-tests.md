# Template 06: Tests

The kit is in `../../backend-testing/references/http-helpers.md`, the integrity patterns in
`../../backend-testing/references/integrity.md`. All tests below passed on 2026-12-30 with `go test -race` on PostgreSQL 18.4.

The files use the package `<feature>_test`. The kit imports `internal/app`, and the app imports the module, so a test inside the
package would be an import cycle (A03).

## `division/service_test.go`

```go
package division_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/division"
	"hris/api/internal/platform/testkit"
)

func input(code, name string) division.DivisionInput {
	return division.DivisionInput{Code: code, Name: name}
}

func TestCreatedDivisionCanBeRead(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, hr := division.New(kit.App), testkit.HRActor(kit.NewCompany(t))

	created, err := svc.Create(t.Context(), hr, input("FIN", "Keuangan"))
	require.NoError(t, err)
	read, err := svc.Get(t.Context(), hr, created.ID)

	require.NoError(t, err)
	require.Equal(t, created, read)
}

func TestCodeIsUniquePerCompanyAndFreeAfterDelete(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := division.New(kit.App)
	a, b := testkit.HRActor(kit.NewCompany(t)), testkit.HRActor(kit.NewCompany(t))
	first, err := svc.Create(t.Context(), a, input("FIN", "Keuangan"))
	require.NoError(t, err)

	_, err = svc.Create(t.Context(), a, input("FIN", "Finance"))
	require.ErrorIs(t, err, division.ErrCodeTaken)
	_, err = svc.Create(t.Context(), b, input("FIN", "Keuangan"))
	require.NoError(t, err, "the code of Company A does not block Company B")

	require.NoError(t, svc.Delete(t.Context(), a, first.ID))
	_, err = svc.Get(t.Context(), a, first.ID)
	require.ErrorIs(t, err, division.ErrNotFound)
	require.ErrorIs(t, svc.Delete(t.Context(), a, first.ID), division.ErrNotFound)
	_, err = svc.Create(t.Context(), a, input("FIN", "Finance"))
	require.NoError(t, err)
}

func TestOnlyOneOfTenParallelEditsWithOneVersionIsSaved(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, hr := division.New(kit.App), testkit.HRActor(kit.NewCompany(t))
	created, err := svc.Create(t.Context(), hr, input("FIN", "Keuangan"))
	require.NoError(t, err)

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = svc.Update(t.Context(), hr, created.ID, division.DivisionUpdateInput{
				DivisionInput: input("FIN", fmt.Sprintf("Keuangan %d", i)), Version: created.Version,
			})
		})
	}
	wg.Wait()

	saved := 0
	for _, err := range errs {
		if err == nil {
			saved++
			continue
		}
		require.ErrorIs(t, err, division.ErrStaleVersion)
	}
	require.Equal(t, 1, saved)
	require.Equal(t, []string{"division.create", "division.update"}, kit.AuditActions(t, created.ID))
}

// The owner passes the policies, so the second run proves the filter of the queries alone (S09, D16).
func TestDivisionOfAnotherCompanyIsInvisible(t *testing.T) {
	kit := testkit.NewDB(t)
	for name, pool := range map[string]*pgxpool.Pool{"runtime role": kit.App, "filter alone": kit.Owner} {
		t.Run(name, func(t *testing.T) {
			svc := division.New(pool)
			a, b := testkit.HRActor(kit.NewCompany(t)), testkit.HRActor(kit.NewCompany(t))
			created, err := svc.Create(t.Context(), a, input("FIN", "Keuangan"))
			require.NoError(t, err)

			_, getErr := svc.Get(t.Context(), b, created.ID)
			_, updateErr := svc.Update(t.Context(), b, created.ID, division.DivisionUpdateInput{DivisionInput: input("X", "X"), Version: 1})
			deleteErr := svc.Delete(t.Context(), b, created.ID)
			page, listErr := svc.List(t.Context(), b, division.ListInput{Limit: 100})

			require.ErrorIs(t, getErr, division.ErrNotFound)
			require.ErrorIs(t, updateErr, division.ErrNotFound)
			require.ErrorIs(t, deleteErr, division.ErrNotFound)
			require.NoError(t, listErr)
			require.Empty(t, page.Items)
			unchanged, err := svc.Get(t.Context(), a, created.ID)
			require.NoError(t, err)
			require.Equal(t, created, unchanged)
		})
	}
}

// The list query is not checked by sqlc, so this test reads every sort key in both directions over several pages.
func TestEverySortReturnsEachRowOnceAndInOrder(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, hr := division.New(kit.App), testkit.HRActor(kit.NewCompany(t))
	for i := range 7 {
		_, err := svc.Create(t.Context(), hr, input(fmt.Sprintf("D%d", i), fmt.Sprintf("Divisi %d", i/3))) // equal names
		require.NoError(t, err)
	}

	for _, sort := range []string{"name", "-name", "created_at", "-created_at"} {
		t.Run(sort, func(t *testing.T) {
			all, err := svc.List(t.Context(), hr, division.ListInput{Limit: 100, Sort: sort})
			require.NoError(t, err)
			require.Len(t, all.Items, 7)
			require.Nil(t, all.NextCursor)

			var paged []division.DivisionDTO
			in := division.ListInput{Limit: 2, Sort: sort}
			for {
				page, err := svc.List(t.Context(), hr, in)
				require.NoError(t, err)
				paged = append(paged, page.Items...)
				if page.NextCursor == nil {
					break
				}
				in.Cursor = *page.NextCursor
			}
			require.Equal(t, all.Items, paged)
		})
	}

	_, err := svc.List(t.Context(), hr, division.ListInput{Limit: 2, Sort: "id; DROP TABLE divisions"})
	require.ErrorContains(t, err, "validation_failed")
}

func TestListRunsTheSameStatementsForOneAndTwentyRows(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, hr := division.New(kit.App), testkit.HRActor(kit.NewCompany(t))
	count := func(rows int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			page, err := svc.List(ctx, hr, division.ListInput{Limit: 100})
			require.NoError(t, err)
			require.Len(t, page.Items, rows)
		})
	}
	add := func(from, to int) {
		for i := from; i < to; i++ {
			_, err := svc.Create(t.Context(), hr, input(fmt.Sprintf("D%d", i), "Divisi"))
			require.NoError(t, err)
		}
	}

	add(0, 1)
	one := count(1)
	add(1, 20)
	twenty := count(20)

	require.Positive(t, one)
	require.Equal(t, one, twenty)
}

func TestRetentionArchivesThenPurgesAndKeepsUsedDivisions(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, company := division.New(kit.App), kit.NewCompany(t)
	hr := testkit.HRActor(company)
	old, err := svc.Create(t.Context(), hr, input("OLD", "Lama"))
	require.NoError(t, err)
	used, err := svc.Create(t.Context(), hr, input("USED", "Dipakai"))
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(), `
		INSERT INTO employees (id, company_id, division_id, number, full_name)
		VALUES (uuidv7(), $1, $2, '1', 'Contoh Satu')`, company, used.ID)
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(), `UPDATE divisions SET deleted_at = now() - interval '31 days'`)
	require.NoError(t, err)

	require.NoError(t, svc.ApplyRetention(t.Context(), company))

	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM divisions`), "a used division stays")
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM divisions_deleted WHERE id = $1`, old.ID))

	_, err = kit.Owner.Exec(t.Context(), `UPDATE divisions_deleted SET archived_at = now() - interval '366 days'`)
	require.NoError(t, err)
	require.NoError(t, svc.ApplyRetention(t.Context(), company))
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM divisions_deleted`))
}
```

## `division/http_test.go`

```go
package division_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/division"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const path = "/hr/divisions"

func TestCreateAnswers201ThenConflictForTheSameCode(t *testing.T) {
	app := testkit.NewApp(t)
	company := app.NewCompany(t)
	request := testkit.Request{
		Method: http.MethodPost, Path: path, CompanyID: company,
		Token: app.HR(company, permission.DivisionWrite), Body: map[string]any{"code": "FIN", "name": "  Keuangan "},
	}

	created := app.Do(t, request)
	repeated := app.Do(t, request)

	require.Equal(t, http.StatusCreated, created.Status, "body: %s", created.Body)
	require.Equal(t, "Keuangan", testkit.JSON[division.DivisionDTO](t, created).Name)
	body := testkit.RequireError(t, repeated, http.StatusConflict, "conflict")
	require.Equal(t, "code", body.Details[0].Path)
}

// Every operation refuses a caller without a session, with a session of the other audience, and without the key.
func TestOperationsCheckSessionAudienceAndKey(t *testing.T) {
	app := testkit.NewApp(t)
	company, id := app.NewCompany(t), uuid.NewV7().String()
	operations := []struct {
		method, path string
		other        permission.Key // a key that does not open the operation
	}{
		{http.MethodGet, path, permission.DivisionWrite},
		{http.MethodPost, path, permission.DivisionRead},
		{http.MethodGet, path + "/" + id, permission.DivisionWrite},
		{http.MethodPut, path + "/" + id, permission.DivisionRead},
		{http.MethodDelete, path + "/" + id, permission.DivisionRead},
	}
	for _, op := range operations {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			request := testkit.Request{Method: op.method, Path: op.path, CompanyID: company}

			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")
			request.Token = app.Employee(company, uuid.NewV7())
			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")
			// No body: 403 and not 422 shows that the key is checked before the input.
			request.Token = app.HR(company, op.other)
			testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, "permission_denied")
		})
	}
}

func TestCompanyOfTheHeaderIsAClaim(t *testing.T) {
	app := testkit.NewApp(t)
	mine, other := app.NewCompany(t), app.NewCompany(t)
	request := testkit.Request{Method: http.MethodGet, Path: path, Token: app.HR(mine, permission.DivisionRead)}

	testkit.RequireError(t, app.Do(t, request), http.StatusUnprocessableEntity, "validation_failed")
	request.CompanyID = other
	testkit.RequireError(t, app.Do(t, request), http.StatusNotFound, "not_found")
	request.CompanyID = mine
	require.Equal(t, http.StatusOK, app.Do(t, request).Status)
}

func TestWrongInputNamesTheFieldAndHidesTheValue(t *testing.T) {
	app := testkit.NewApp(t)
	company := app.NewCompany(t)
	token := app.HR(company, permission.DivisionRead, permission.DivisionWrite)
	cases := map[string]struct {
		request testkit.Request
		status  int
		code    apierror.Code
		field   string
	}{
		"empty code":      {testkit.Request{Method: "POST", Path: path, Body: map[string]any{"code": "", "name": "rahasia"}}, 422, "validation_failed", "code"},
		"blank name":      {testkit.Request{Method: "POST", Path: path, Body: map[string]any{"code": "A", "name": "   "}}, 422, "validation_failed", "name"},
		"client field":    {testkit.Request{Method: "POST", Path: path, Body: map[string]any{"code": "A", "name": "B", "company_id": "rahasia"}}, 422, "validation_failed", "company_id"},
		"missing version": {testkit.Request{Method: "PUT", Path: path + "/" + uuid.NewV7().String(), Body: map[string]any{"code": "A", "name": "B"}}, 422, "validation_failed", "version"},
		"wrong type":      {testkit.Request{Method: "POST", Path: path, Body: "rahasia"}, 422, "validation_failed", ""},
		"bad id":          {testkit.Request{Method: "GET", Path: path + "/rahasia"}, 422, "validation_failed", "path.id"},
		"unknown query":   {testkit.Request{Method: "GET", Path: path + "?rahasia=1"}, 422, "validation_failed", "query.rahasia"},
		"large limit":     {testkit.Request{Method: "GET", Path: path + "?limit=1000"}, 422, "validation_failed", "query.limit"},
		"bad cursor":      {testkit.Request{Method: "GET", Path: path + "?cursor=rahasia"}, 422, "validation_failed", "query.cursor"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			c.request.Token, c.request.CompanyID = token, company
			res := app.Do(t, c.request)
			body := testkit.RequireError(t, res, c.status, c.code)
			require.Equal(t, c.field, body.Details[0].Path, "body: %s", res.Body)
			if name != "unknown query" {
				require.NotContains(t, string(res.Body), "rahasia")
			}
		})
	}
}
```

## `employee/service_test.go`

Isolation, the policy without a filter, a race with a job, and the worker:

```go
package employee_test

import (
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/division"
	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/testkit"
)

type fixture struct {
	*testkit.DB

	svc       *employee.Service
	divisions *division.Service
	notices   *testkit.Notices
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	kit := testkit.NewDB(t)
	return newFixtureOn(t, kit, kit.App)
}

func newFixtureOn(t *testing.T, kit *testkit.DB, pool *pgxpool.Pool) fixture {
	t.Helper()
	queue, err := jobs.NewInserter(pool)
	require.NoError(t, err)
	f := fixture{DB: kit, divisions: division.New(pool), notices: &testkit.Notices{}}
	f.svc = employee.New(pool, queue, f.divisions, f.notices)
	return f
}

func (f fixture) newEmployee(t *testing.T, hr actor.Actor, number string) employee.EmployeeDTO {
	t.Helper()
	d, err := f.divisions.Create(t.Context(), hr, division.DivisionInput{Code: "D-" + number, Name: "Divisi"})
	require.NoError(t, err)
	e, err := f.svc.Create(t.Context(), hr, employee.EmployeeInput{DivisionID: d.ID, Number: number, FullName: "Contoh " + number})
	require.NoError(t, err)
	return e
}

// The owner passes the policies, so the second run proves the filter of the queries alone (S09, D16).
func TestEmployeeOfAnotherCompanyIsInvisible(t *testing.T) {
	kit := testkit.NewDB(t)
	for name, pool := range map[string]*pgxpool.Pool{"runtime role": kit.App, "filter alone": kit.Owner} {
		t.Run(name, func(t *testing.T) {
			f := newFixtureOn(t, kit, pool)
			a, b := testkit.HRActor(f.NewCompany(t)), testkit.HRActor(f.NewCompany(t))
			created := f.newEmployee(t, a, "1")
			foreign := f.newEmployee(t, b, "2")

			_, getErr := f.svc.Get(t.Context(), b, created.ID)
			_, updateErr := f.svc.Update(t.Context(), b, created.ID, employee.EmployeeUpdateInput{
				EmployeeInput: employee.EmployeeInput{DivisionID: foreign.DivisionID, Number: "9", FullName: "X"}, Version: 1,
			})
			_, suspendErr := f.svc.Suspend(t.Context(), b, created.ID)
			page, listErr := f.svc.List(t.Context(), b, employee.ListInput{Limit: 100})

			require.ErrorIs(t, getErr, employee.ErrNotFound)
			require.ErrorIs(t, updateErr, employee.ErrNotFound)
			require.ErrorIs(t, suspendErr, employee.ErrNotFound)
			require.NoError(t, listErr)
			require.Len(t, page.Items, 1)
			require.Equal(t, foreign.ID, page.Items[0].ID)
		})
	}
}

func TestDivisionOfAnotherCompanyIsRefused(t *testing.T) {
	f := newFixture(t)
	a, b := testkit.HRActor(f.NewCompany(t)), testkit.HRActor(f.NewCompany(t))
	foreign := f.newEmployee(t, b, "1")

	_, err := f.svc.Create(t.Context(), a, employee.EmployeeInput{DivisionID: foreign.DivisionID, Number: "1", FullName: "Contoh"})

	require.ErrorIs(t, err, division.ErrNotFound)
}

func TestSearchTreatsWildcardsAsText(t *testing.T) {
	f := newFixture(t)
	hr := testkit.HRActor(f.NewCompany(t))
	f.newEmployee(t, hr, "123")

	found, err := f.svc.List(t.Context(), hr, employee.ListInput{Limit: 20, Q: "toh 12", Status: "active"})
	require.NoError(t, err)
	none, err := f.svc.List(t.Context(), hr, employee.ListInput{Limit: 20, Q: "C%1"})
	require.NoError(t, err)

	require.Len(t, found.Items, 1)
	require.Empty(t, none.Items)
}

func TestTenParallelSuspendsChangeTheStatusOnceAndPlanOneNotice(t *testing.T) {
	f := newFixture(t)
	hr := testkit.HRActor(f.NewCompany(t))
	created := f.newEmployee(t, hr, "1")

	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = f.svc.Suspend(t.Context(), hr, created.ID) })
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.ErrorIs(t, err, employee.ErrNotActive)
	}
	require.Equal(t, 1, succeeded)
	require.Equal(t, []string{"employee.create", "employee.suspend"}, f.AuditActions(t, created.ID))
	job := rivertest.RequireInserted(t.Context(), t, riverpgxv5.New(f.App), employee.SuspendNoticeArgs{}, nil)
	require.Equal(t, employee.SuspendNoticeArgs{CompanyID: hr.CompanyID, EmployeeID: created.ID}, job.Args)
	require.Equal(t, 1, f.Count(t, `SELECT count(*) FROM river_job`))
}

func TestSuspendNoticeIsSentOnceAndRetriedAfterAFailure(t *testing.T) {
	f := newFixture(t)
	hr := testkit.HRActor(f.NewCompany(t))
	created := f.newEmployee(t, hr, "1")

	f.notices.Fail = errors.New("provider is down")
	require.Error(t, f.svc.SendSuspendNotice(t.Context(), hr.CompanyID, created.ID))
	f.notices.Fail = nil
	require.NoError(t, f.svc.SendSuspendNotice(t.Context(), hr.CompanyID, created.ID))
	require.NoError(t, f.svc.SendSuspendNotice(t.Context(), hr.CompanyID, created.ID))

	require.Equal(t, []uuid.UUID{created.ID}, f.notices.Sent())
}

func TestNoticeJobOfAMissingEmployeeIsCancelled(t *testing.T) {
	f := newFixture(t)
	company := f.NewCompany(t)
	workers := river.NewWorkers()
	employee.AddWorkers(workers, f.svc)
	client, err := jobs.NewWorker(f.App, workers, nil, nil)
	require.NoError(t, err)
	events, cancel := client.Subscribe(river.EventKindJobCancelled, river.EventKindJobFailed)
	defer cancel()
	require.NoError(t, client.Start(t.Context()))
	t.Cleanup(func() { <-client.Stopped() }) // the end of the test context stops the client

	_, err = client.Insert(t.Context(), employee.SuspendNoticeArgs{CompanyID: company, EmployeeID: uuid.NewV7()}, nil)
	require.NoError(t, err)

	require.Equal(t, rivertype.JobStateCancelled, (<-events).Job.State)
}

// The policy is the second protection: a query without the Company filter still finds no foreign row (D16).
func TestPolicyHidesRowsWithoutAFilter(t *testing.T) {
	f := newFixture(t)
	a, b := testkit.HRActor(f.NewCompany(t)), testkit.HRActor(f.NewCompany(t))
	f.newEmployee(t, a, "1")

	count := func(company uuid.UUID) (n int) {
		require.NoError(t, pgx.BeginFunc(t.Context(), f.App, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), `SELECT set_config('app.company_id', $1, true)`, company.String())
			require.NoError(t, err)
			return tx.QueryRow(t.Context(), `SELECT count(*) FROM employees`).Scan(&n)
		}))
		return n
	}

	require.Equal(t, 1, count(a.CompanyID))
	require.Zero(t, count(b.CompanyID))
	var n int
	require.NoError(t, f.App.QueryRow(t.Context(), `SELECT count(*) FROM employees`).Scan(&n))
	require.Zero(t, n, "without a Company the table looks empty")
}
```

## `employee/http_test.go`

```go
package employee_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/division"
	"hris/api/internal/modules/employee"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// The same matrix as in division: each /hr operation of the module has a row (T02). /me/profile has its own test below.
func TestEmployeeOperationsCheckSessionAudienceAndKey(t *testing.T) {
	app := testkit.NewApp(t)
	company, one := app.NewCompany(t), "/hr/employees/"+uuid.NewV7().String()
	operations := []struct {
		method, path string
		other        permission.Key // a key that does not open the operation
	}{
		{http.MethodGet, "/hr/employees", permission.EmployeeSuspend},
		{http.MethodPost, "/hr/employees", permission.EmployeeRead},
		{http.MethodGet, one, permission.EmployeeSuspend},
		{http.MethodPut, one, permission.EmployeeRead},
		{http.MethodPost, one + "/suspend", permission.EmployeeWrite},
		{http.MethodPost, "/hr/employees/bulk-suspend", permission.EmployeeWrite},
	}
	for _, op := range operations {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			request := testkit.Request{Method: op.method, Path: op.path, CompanyID: company}

			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")
			request.Token = app.Employee(company, uuid.NewV7())
			testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")
			request.Token = app.HR(company, op.other)
			testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, "permission_denied")
		})
	}
}

func TestSuspendNeedsItsOwnKeyAndAnActiveEmployee(t *testing.T) {
	app := testkit.NewApp(t)
	company := app.NewCompany(t)
	id := createOverHTTP(t, app, company)
	request := testkit.Request{Method: http.MethodPost, Path: "/hr/employees/" + id.String() + "/suspend", CompanyID: company}

	request.Token = app.HR(company, permission.EmployeeRead, permission.EmployeeWrite)
	testkit.RequireError(t, app.Do(t, request), http.StatusForbidden, "permission_denied")
	request.Token = app.HR(company, permission.EmployeeSuspend)
	first := app.Do(t, request)
	require.Equal(t, http.StatusOK, first.Status, "body: %s", first.Body)
	require.Equal(t, "suspended", testkit.JSON[employee.EmployeeDTO](t, first).Status)
	testkit.RequireError(t, app.Do(t, request), http.StatusConflict, "invalid_state")
}

func TestProfileShowsOnlyTheOwnRowAndIgnoresTheCompanyHeader(t *testing.T) {
	app := testkit.NewApp(t)
	company, other := app.NewCompany(t), app.NewCompany(t)
	id := createOverHTTP(t, app, company)
	request := testkit.Request{Method: http.MethodGet, Path: "/me/profile"}

	testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")
	request.Token = app.HR(company, permission.EmployeeRead)
	testkit.RequireError(t, app.Do(t, request), http.StatusUnauthorized, "unauthenticated")

	request.Token, request.CompanyID = app.Employee(company, id), other
	res := app.Do(t, request)
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, employee.ProfileDTO{Number: "1", FullName: "Contoh Satu"}, testkit.JSON[employee.ProfileDTO](t, res))
}

func createOverHTTP(t *testing.T, app *testkit.App, company uuid.UUID) uuid.UUID {
	t.Helper()
	token := app.HR(company, permission.DivisionWrite, permission.EmployeeWrite)
	res := app.Do(t, testkit.Request{
		Method: http.MethodPost, Path: "/hr/divisions", CompanyID: company, Token: token,
		Body: map[string]any{"code": "OPS", "name": "Operasional"},
	})
	require.Equal(t, http.StatusCreated, res.Status, "body: %s", res.Body)
	res = app.Do(t, testkit.Request{
		Method: http.MethodPost, Path: "/hr/employees", CompanyID: company, Token: token,
		Body: map[string]any{
			"division_id": testkit.JSON[division.DivisionDTO](t, res).ID, "number": "1", "full_name": "Contoh Satu",
		},
	})
	require.Equal(t, http.StatusCreated, res.Status, "body: %s", res.Body)
	return testkit.JSON[employee.EmployeeDTO](t, res).ID
}
```

## What to copy

| Your module has | Take |
|---|---|
| any operation | the access table of `division/http_test.go`, with every operation of the module |
| a list | paging over every sort, statement count |
| Company data | both isolation tests |
| an edit | the race over one `version` |
| a status | the race of `Suspend`, and the 409 over HTTP |
| a `/me/*` operation | the profile test: both 401, the ignored header, only the own row |
| a posting | the tests of `balance` in `integrity.md` |
| abuse cases | one test per row (T11) |
