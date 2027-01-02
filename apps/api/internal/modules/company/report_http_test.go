package company_test

import (
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/testkit"
)

func reporter(t *testing.T, app *testkit.App) client {
	t.Helper()
	return client{app: app, token: app.Group(t, permission.CompanySetupExport).Token}
}

func (c client) report(t *testing.T, kind string, in body) testkit.Response {
	t.Helper()
	return c.do(t, http.MethodPost, companies+"/"+kind, in)
}

// AC12, AC13, AB4: the file and the print hold every Company of the filter, or the selected ones.
func TestTheReportOfTheCompaniesHoldsTheFilterOrTheSelection(t *testing.T) {
	app := testkit.NewApp(t)
	rina, nia := groupAdmin(t, app), reporter(t, app)
	for i := range 22 {
		rina.add(t, fmt.Sprintf("K%02d", i), "PT Contoh")
	}
	formula := rina.add(t, "ZZ", "=1+1")
	closed := rina.add(t, "AA", "Tutup")
	require.Equal(t, http.StatusOK, rina.do(t, http.MethodPost, detail(closed.ID)+"/deactivate", body{"reason": "other", "version": 1}).Status)

	all := decode[report.Print](t, nia.report(t, "print", body{"q": "pt", "sort": "-code"}), http.StatusOK)
	require.Equal(t, 22, all.Total)
	require.Equal(t, []report.Heading{{Key: "code", Label: "Kode"}, {Key: "name", Label: "Nama"}, {Key: "status", Label: "Status"}}, all.Columns)
	require.Equal(t, []string{"K21", "PT Contoh", "Aktif"}, all.Rows[0])
	require.Equal(t, []string{"K00", "PT Contoh", "Aktif"}, all.Rows[21])
	require.NotZero(t, all.PrintedAt)

	res := nia.report(t, "export", body{"ids": []uuid.UUID{formula.ID, closed.ID}, "columns": []string{"name", "status"}})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "\uFEFFNama;Status\r\n'=1+1;Aktif\r\nTutup;Nonaktif\r\n", string(res.Body))
	require.Equal(t, "text/csv; charset=utf-8", res.Header.Get("Content-Type"))
	require.Equal(t, `attachment; filename="perusahaan.csv"`, res.Header.Get("Content-Disposition"))
}

func TestAWrongReportOfTheCompaniesIsRefused(t *testing.T) {
	app := testkit.NewApp(t)
	rina, nia := groupAdmin(t, app), reporter(t, app)
	one := rina.add(t, "A", "PT A").ID
	for name, test := range map[string]struct {
		in     body
		status int
		code   apierror.Code
	}{
		"an unknown Company":           {body{"ids": []uuid.UUID{one, uuid.NewV7()}}, http.StatusNotFound, apierror.CodeNotFound},
		"a Company outside the filter": {body{"ids": []uuid.UUID{one}, "status": "inactive"}, http.StatusConflict, apierror.CodeInvalidState},
		"AB6 another column":           {body{"columns": []string{"address"}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"AB7 another sort":             {body{"sort": "address"}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"a Company twice":              {body{"ids": []uuid.UUID{one, one}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"a zero in the text":           {body{"q": "a\x00"}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
	} {
		t.Run(name, func(t *testing.T) {
			for _, kind := range []string{"export", "print"} {
				testkit.RequireError(t, nia.report(t, kind, test.in), test.status, test.code)
			}
		})
	}
	// AB2: the read key alone.
	testkit.RequireError(t, rina.report(t, "export", body{}), http.StatusForbidden, apierror.CodePermissionDenied)
	require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs WHERE action LIKE 'company.list_%'`), "a refused report leaves no entry")
}

// AC14, S28.
func TestAReportOfTheCompaniesIsAuditedWithoutAValue(t *testing.T) {
	app := testkit.NewApp(t)
	rina, nia := groupAdmin(t, app), reporter(t, app)
	rina.add(t, "A", "PT Rahasia")
	for kind, action := range map[string]string{"export": "company.list_exported", "print": "company.list_printed"} {
		require.Equal(t, http.StatusOK, nia.report(t, kind, body{"q": "PT Rahasia", "status": "active"}).Status)
		var details string
		require.NoError(t, app.Owner.QueryRow(t.Context(), `SELECT details::text FROM audit_logs WHERE action = $1`, action).Scan(&details))
		require.JSONEq(t, `{"columns":["code","name","status"],"filters":["q","status"],"rows":1,"selected":false}`, details)
	}
}

// AB5: the limit of ten a minute covers both kinds.
func TestTheEleventhReportOfTheCompaniesIsRefused(t *testing.T) {
	app := testkit.NewApp(t)
	nia := reporter(t, app)
	for i := range 10 {
		require.Equal(t, http.StatusOK, nia.report(t, []string{"export", "print"}[i%2], body{}).Status)
	}
	testkit.RequireError(t, nia.report(t, "export", body{}), http.StatusTooManyRequests, apierror.CodeRateLimited)
}
