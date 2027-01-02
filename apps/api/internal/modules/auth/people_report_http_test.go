package auth_test

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/testkit"
)

// reporter holds the read key and the export key of its mode.
func reporter(t *testing.T, a *testkit.App, companyID uuid.UUID) caller {
	t.Helper()
	if companyID == uuid.Nil() {
		return watcher(t, a, peopleGroup(t, a, permission.AccountSetupExport))
	}
	return watcher(t, a, peopleHR(t, a, companyID, permission.AccountExport))
}

func (c caller) report(t *testing.T, a *testkit.App, kind string, body fields) testkit.Response {
	t.Helper()
	return c.send(t, a, http.MethodPost, c.people()+"/"+kind, body)
}

func (c caller) printed(t *testing.T, a *testkit.App, body fields) report.Print {
	t.Helper()
	return decoded[report.Print](t, c.report(t, a, "print", body), http.StatusOK)
}

// column returns one cell of each row.
func column(printed report.Print, index int) []string {
	cells := make([]string, len(printed.Rows))
	for i, row := range printed.Rows {
		cells[i] = row[index]
	}
	return cells
}

func csvRows(t *testing.T, res testkit.Response) [][]string {
	t.Helper()
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	text, found := strings.CutPrefix(string(res.Body), "\uFEFF")
	require.True(t, found, "the BOM is missing")
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	return rows
}

// AC12, AC16, AB4: every row of the filter, not one page, in the order of the list. The Group reads two Companies.
func TestTheReportOfThePeopleHoldsEveryRowOfTheFilter(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	roleA, roleB := namedRole(t, a, ptA, "HR", "Manager"), namedRole(t, a, ptB, "Gudang", "Lead")
	for i := range 45 {
		companyID, role := ptA, roleA
		if i%3 == 0 {
			companyID, role = ptB, roleB
		}
		namedHolder(t, a, fmt.Sprintf("Orang %02d", i/2), companyID, role) // each name twice
	}
	formula := namedHolder(t, a, "=1+1; \"x\"", ptA, roleA)
	group := reporter(t, a, uuid.Nil())

	res := group.report(t, a, "export", fields{"q": "orang", "sort": "-name"})
	rows := csvRows(t, res)
	require.Len(t, rows, 46)
	require.Equal(t, []string{"Nama Pengguna", "Nama", "Role Grup", "Status Akses"}, rows[0])
	listed := group.search(t, a, fields{"q": "orang", "sort": "-name", "limit": 100})
	for i, row := range listed.Items {
		require.Equal(t, []string{strings.ToUpper(row.Username), row.Name, "", "Belum Aktif"}, rows[i+1])
	}
	require.Equal(t, "text/csv; charset=utf-8", res.Header.Get("Content-Type"))
	require.Equal(t, `attachment; filename="pengguna.csv"`, res.Header.Get("Content-Disposition"))
	require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
	require.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))

	// One Company: its people only, with the Jabatan there. The email is in no report.
	hr := reporter(t, a, ptB)
	rows = csvRows(t, hr.report(t, a, "export", fields{"q": "orang"}))
	require.Len(t, rows, 16)
	require.Equal(t, "Jabatan", rows[0][2])
	require.Equal(t, "Gudang · Lead", rows[1][2])
	require.Len(t, group.printed(t, a, fields{"q": "orang", "company_id": ptB}).Rows, 15)

	rows = csvRows(t, group.report(t, a, "export", fields{"ids": []uuid.UUID{formula}, "columns": []string{"access", "name"}}))
	require.Equal(t, [][]string{{"Status Akses", "Nama"}, {"Belum Aktif", "'=1+1; \"x\""}}, rows)
}

// AC13: the print holds the same table as the file, with the count and the time.
func TestThePrintOfThePeopleHoldsTheSelectedRows(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := namedRole(t, a, companyID, "HR", "Staff")
	budi, cici := namedHolder(t, a, "Budi", companyID, role), namedHolder(t, a, "Cici", companyID, role)
	namedHolder(t, a, "Dewi", companyID, role)
	closeAccount(t, a, cici)
	setPassword(t, a, budi, "hash")
	hr := reporter(t, a, companyID)

	printed := hr.printed(t, a, fields{"ids": []uuid.UUID{cici, budi}, "columns": []string{"name", "role", "access"}})
	require.Equal(t, []report.Heading{{Key: "name", Label: "Nama"}, {Key: "role", Label: "Jabatan"}, {Key: "access", Label: "Status Akses"}}, printed.Columns)
	require.Equal(t, [][]string{{"Budi", "HR · Staff", "Aktif"}, {"Cici", "HR · Staff", "Ditutup"}}, printed.Rows)
	require.Equal(t, 2, printed.Total)
	require.NotZero(t, printed.PrintedAt)

	require.Equal(t, []string{"Zz Pengamat", "Dewi", "Cici", "Budi"}, column(hr.printed(t, a, fields{"sort": "-name"}), 1))
	empty := hr.printed(t, a, fields{"q": "tidak ada"})
	require.Equal(t, [][]string{}, empty.Rows)
}

func TestAWrongReportOfThePeopleIsRefused(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	budi := namedHolder(t, a, "Budi", ptA, a.NewCompanyRole(t, ptA))
	foreign := namedHolder(t, a, "Cici", ptB, a.NewCompanyRole(t, ptB))
	closed := a.NewCompany(t)
	closeCompany(t, a, closed)

	for name, test := range map[string]struct {
		companyID uuid.UUID
		body      fields
		status    int
		code      apierror.Code
	}{
		"AB1 a person of another Company": {ptA, fields{"ids": []uuid.UUID{budi, foreign}}, http.StatusNotFound, apierror.CodeNotFound},
		"an unknown person":               {uuid.Nil(), fields{"ids": []uuid.UUID{budi, uuid.NewV7()}}, http.StatusNotFound, apierror.CodeNotFound},
		"a person outside the filter":     {ptA, fields{"ids": []uuid.UUID{budi}, "access": "closed"}, http.StatusConflict, apierror.CodeInvalidState},
		"a closed Company":                {uuid.Nil(), fields{"company_id": closed}, http.StatusNotFound, apierror.CodeNotFound},
		"AB6 the email":                   {ptA, fields{"columns": []string{"name", "email"}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"no column":                       {ptA, fields{"columns": []string{}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"a column twice":                  {ptA, fields{"columns": []string{"name", "name"}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"a person twice":                  {ptA, fields{"ids": []uuid.UUID{budi, budi}}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"AB7 an unknown sort":             {ptA, fields{"sort": "email"}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"a Company in the Company mode":   {ptA, fields{"company_id": ptB}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
		"more ids than the cap":           {uuid.Nil(), fields{"ids": manyIDs(5001)}, http.StatusUnprocessableEntity, apierror.CodeValidationFailed},
	} {
		t.Run(name, func(t *testing.T) {
			who := reporter(t, a, test.companyID)
			for _, kind := range []string{"export", "print"} {
				testkit.RequireError(t, who.report(t, a, kind, test.body), test.status, test.code)
			}
		})
	}
	require.Zero(t, auditCount(t, a, "auth.people_exported")+auditCount(t, a, "auth.people_printed"), "a refused report leaves no entry")
	// 5 000 ids fit into the body limit: the answer is about the ids.
	res := reporter(t, a, uuid.Nil()).report(t, a, "print", fields{"ids": manyIDs(5000)})
	testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
}

// AC15: 5 001 people match, so the answer names the count and the cap, and no report leaves.
func TestAReportOfTooManyPeopleNamesTheCount(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	who := reporter(t, a, uuid.Nil())
	_, err := a.Owner.Exec(t.Context(), `
		INSERT INTO accounts (id, username, display_name)
		SELECT uuidv7(), free.username, 'Massal' FROM (
			SELECT chr(97 + n / 676) || chr(97 + n / 26 % 26) || chr(97 + n % 26) AS username FROM generate_series(0, 17575) AS n
		) AS free WHERE NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.username = free.username) LIMIT 5001`)
	require.NoError(t, err)

	for _, kind := range []string{"export", "print"} {
		res := who.report(t, a, kind, fields{"q": "massal"})
		testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		require.Contains(t, string(res.Body), "Ada 5.001 baris. Batasnya 5.000 baris.")
	}
	require.Zero(t, auditCount(t, a, "auth.people_exported")+auditCount(t, a, "auth.people_printed"))

	_, err = a.Owner.Exec(t.Context(), `DELETE FROM accounts WHERE id = (SELECT id FROM accounts WHERE display_name = 'Massal' LIMIT 1)`)
	require.NoError(t, err)
	require.Len(t, csvRows(t, who.report(t, a, "export", fields{"q": "massal"})), 5001) // the header and 5 000 people
}

func manyIDs(n int) []uuid.UUID {
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = uuid.NewV7()
	}
	return ids
}

// AB2: the read key alone makes no report. The matrix proves the key of the other mode.
func TestTheReadKeyMakesNoReport(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	for _, who := range []caller{peopleHR(t, a, companyID), peopleGroup(t, a)} {
		for _, kind := range []string{"export", "print"} {
			testkit.RequireError(t, who.report(t, a, kind, fields{}), http.StatusForbidden, apierror.CodePermissionDenied)
		}
	}
}

// AC14, S28: the entry names the columns and the filters, and never the searched name or a person.
func TestAReportOfPeopleIsAuditedWithoutAValue(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	budi := namedHolder(t, a, "Budi Santoso", companyID, a.NewCompanyRole(t, companyID))
	group, hr := reporter(t, a, uuid.Nil()), reporter(t, a, companyID)

	csvRows(t, group.report(t, a, "export", fields{"q": "santoso", "access": "no_password", "company_id": companyID}))
	hr.printed(t, a, fields{"ids": []uuid.UUID{budi}, "columns": []string{"name"}})

	var details string
	var owner *uuid.UUID
	entry := func(action string) {
		t.Helper()
		require.NoError(t, a.Owner.QueryRow(t.Context(),
			`SELECT company_id, details::text FROM audit_logs WHERE action = $1`, action).Scan(&owner, &details))
	}
	entry("auth.people_exported")
	require.Nil(t, owner)
	require.JSONEq(t, `{"columns":["username","name","role","access"],"filters":["q","access","company_id"],"rows":1,"selected":false}`, details)
	entry("auth.people_printed")
	require.Equal(t, &companyID, owner)
	require.JSONEq(t, `{"columns":["name"],"filters":[],"rows":1,"selected":true}`, details)
}

// AB5, S15: the file and the print count together.
func TestTheEleventhReportInAMinuteIsRefused(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	who := reporter(t, a, a.NewCompany(t))
	for i := range 10 {
		require.Equal(t, http.StatusOK, who.report(t, a, []string{"export", "print"}[i%2], fields{}).Status)
	}
	testkit.RequireError(t, who.report(t, a, "print", fields{}), http.StatusTooManyRequests, apierror.CodeRateLimited)
}
