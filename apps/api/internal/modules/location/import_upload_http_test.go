package location_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/testkit"
)

// uploadBytes sends a multipart request, which testkit cannot build, through the real router.
func uploadBytes(t *testing.T, handler http.Handler, path, token, companyID string, content []byte) testkit.Response {
	t.Helper()
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, err := writer.CreateFormFile("file", "lokasi.csv")
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, &form)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("X-Company-Id", companyID)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return testkit.Response{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
}

// csvOf joins the header and the rows as a spreadsheet with Indonesian settings writes them.
func csvOf(header string, rows ...string) []byte {
	return []byte(header + "\r\n" + strings.Join(rows, "\r\n") + "\r\n")
}

// lokasi is a right row of the Company mode in Gedongtengen.
func lokasi(code string) string {
	return code + ";Lokasi " + code + ";Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;"
}

// importer uploads and reads the imports of one mode as one person.
type importer struct {
	kit     *testkit.App
	handler http.Handler
	m       mode
	company uuid.UUID
	who     testkit.Session
}

func newImporter(t *testing.T, m mode) importer {
	t.Helper()
	kit := testkit.NewApp(t)
	company := kit.NewCompany(t)
	return importer{kit: kit, handler: newUploadHandler(t, kit.DB), m: m, company: company, who: m.signIn(t, kit, company, m.imports)}
}

func (i importer) upload(t *testing.T, content []byte) testkit.Response {
	t.Helper()
	return uploadBytes(t, i.handler, i.m.importBase, i.who.Token, i.company.String(), content)
}

func (i importer) get(t *testing.T, path string) testkit.Response {
	t.Helper()
	return i.kit.Do(t, testkit.Request{
		Method: http.MethodGet, Path: i.m.importBase + path, Token: i.who.Token, CompanyID: i.company,
	})
}

func (i importer) preview(t *testing.T, content []byte) location.LocationImportDTO {
	t.Helper()
	return answer[location.LocationImportDTO](t, i.upload(t, content), http.StatusCreated)
}

func (i importer) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var count int
	require.NoError(t, i.kit.Owner.QueryRow(t.Context(), sql, args...).Scan(&count))
	return count
}

// giveCode sets the code of a Company, which a file of the Group mode names.
func giveCode(t *testing.T, kit *testkit.App, id uuid.UUID, code, name string) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(), `UPDATE companies SET code = $2, name = $3 WHERE id = $1`, id, code, name)
	require.NoError(t, err)
}

// AC21, AC22, BR20: the preview counts, and nothing is stored.
func TestAnUploadPreviewsTheRowsAndStoresNoLocation(t *testing.T) {
	i := newImporter(t, companyMode)
	found := i.preview(t, csvOf(companyHeader+";Catatan;Alasan",
		lokasi("A")+";x;y",
		lokasi("B")+";x;y",
		"C;Lokasi C;Jalan;Kebun;55271;Gedongtengen;;;;;;;x;y"))

	require.Equal(t, "previewed", found.Status)
	require.Equal(t, []int32{1, 0}, []int32{found.Wrong, found.WrongOnUpdate})
	require.Equal(t, []string{"Catatan"}, found.IgnoredColumns, "Alasan is not one of them")
	require.Len(t, found.Companies, 1)
	company := found.Companies[0]
	require.Equal(t, i.company.String(), company.ID)
	require.Equal(t, "PT Contoh", company.Name)
	require.NotEmpty(t, company.Code)
	require.Equal(t, "previewed", company.Status)
	require.Nil(t, company.Failure)
	require.Equal(t, []int32{2, 0, 1, 0, 0, 0, 0, 0}, []int32{
		company.New, company.Existing, company.Wrong, company.WrongOnUpdate,
		company.Added, company.Updated, company.Unchanged, company.Skipped,
	})
	column := "Jenis"
	require.Equal(t, []location.LocationImportRowDTO{{
		Line: 4, Column: &column, Message: "Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya.",
	}}, found.RejectedRows)

	require.Zero(t, i.count(t, `SELECT count(*) FROM locations`))
	require.Equal(t, found, answer[location.LocationImportDTO](t, i.get(t, "/"+found.ID), http.StatusOK))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.uploaded'
		AND company_id = $1 AND account_id = $2 AND details::text NOT LIKE '%Lokasi%'`, i.company, i.who.AccountID))
}

// AC22: the template with one filled row passes, in both modes.
func TestTheTemplateWithOneFilledRowPasses(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		template := i.get(t, "/template").Body
		row := lokasi("A")
		if m.name == groupMode.name {
			giveCode(t, i.kit, i.company, "PTA", "PT A")
			row = "pta;" + row
		}
		found := i.preview(t, append(template, []byte(row+"\r\n")...))

		require.Zero(t, found.Wrong, "%+v", found.RejectedRows)
		require.Len(t, found.Companies, 1)
		require.Equal(t, int32(1), found.Companies[0].New)
		require.Empty(t, found.RejectedRows)
		require.Empty(t, found.IgnoredColumns)
	})
}

// api.md → Import: one detail, and its path says which column, line, or file.
func TestAWrongFileIsRefusedWithOneDetail(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		header := headerOf(m)
		foreign := companyHeader
		if m.name == companyMode.name {
			foreign = groupHeader
		}
		many := make([]string, 501)
		for n := range many {
			many[n] = lokasi("K" + strconv.Itoa(n))
		}
		missing := strings.Replace(header, ";Kecamatan", "", 1)
		for _, one := range []struct {
			name, code, path string
			content          []byte
		}{
			{"zip", "file_type", "file", []byte("PK\x03\x04rest")},
			{"image", "file_type", "file", []byte("\x89PNG\r\n\x1a\nrest")},
			{"NUL", "file_type", "file", []byte("Kode\x00")},
			{"broken quote", "file_broken", "3", csvOf(header, lokasi("A"), `"x;y`)},
			{"empty", "no_rows", "file", nil},
			{"header only", "no_rows", "file", []byte(header + "\r\n")},
			{"missing column", "column_missing", "Kecamatan", csvOf(missing, "x")},
			{"repeated column", "column_repeated", "Nama", csvOf(header+";nama", "x")},
			{"template of the other mode", "column_foreign", "file", csvOf(foreign, lokasi("A"))},
			{"501 rows", "too_many_rows", "file", csvOf(header, many...)},
		} {
			t.Run(one.name, func(t *testing.T) {
				res := i.upload(t, one.content)
				body := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
				require.Len(t, body.Details, 1)
				require.Equal(t, one.code, body.Details[0].Code)
				require.Equal(t, one.path, body.Details[0].Path)
				require.NotEmpty(t, body.Details[0].Message)
			})
		}
		require.Zero(t, i.count(t, `SELECT count(*) FROM import_runs`))
		require.Zero(t, i.count(t, `SELECT count(*) FROM import_batches`))
	})
}

// BR27, AC27: 500 rows pass, and a file of 1 MB passes the size check.
func TestFiveHundredRowsAreTheLimit(t *testing.T) {
	i := newImporter(t, companyMode)
	rows := make([]string, 500)
	for n := range rows {
		rows[n] = lokasi("K" + strconv.Itoa(n))
	}
	found := i.preview(t, csvOf(companyHeader, rows...))
	require.Equal(t, int32(500), found.Companies[0].New)
	require.Zero(t, found.Wrong)

	res := i.upload(t, bytes.Repeat([]byte("a"), 1<<20+1))
	testkit.RequireError(t, res, http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
}

// AC25, AC26, BR26: an inactive Location is wrong with update only; a name of another Location blocks a new row.
func TestStoredLocationsDecideTheOutcomeOfARow(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	kept := admin.add(t, with(newBody("JKT-01"), body{"name": "Lokasi Lama"}))
	closed := admin.add(t, newBody("JKT-02"))
	answer[location.LocationDTO](t, admin.do(t, http.MethodPost, "/"+closed.ID.String()+"/deactivate", body{"version": closed.Version}), http.StatusOK)

	found := i.preview(t, csvOf(companyHeader,
		"jkt-01;Lokasi Baru;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;",
		lokasi("JKT-02"),
		"JKT-03;LOKASI LAMA;Jalan;Kantor;55271;Gedongtengen;;;;;;"))

	company := found.Companies[0]
	require.Equal(t, []int32{0, 2, 1, 1}, []int32{company.New, company.Existing, company.Wrong, company.WrongOnUpdate})
	require.Equal(t, []int32{1, 1}, []int32{found.Wrong, found.WrongOnUpdate})
	require.Len(t, found.RejectedRows, 2)
	require.Equal(t, int32(3), found.RejectedRows[0].Line)
	require.True(t, found.RejectedRows[0].UpdateOnly)
	require.Equal(t, int32(4), found.RejectedRows[1].Line)
	require.False(t, found.RejectedRows[1].UpdateOnly)
	require.Equal(t, kept.Version, admin.get(t, kept.ID).Version)
}

// The answer holds the reasons of the first 100 wrong rows.
func TestTheAnswerHoldsTheFirstHundredWrongRows(t *testing.T) {
	i := newImporter(t, companyMode)
	rows := make([]string, 150)
	for n := range rows {
		rows[n] = "K" + strconv.Itoa(n) + ";N" + strconv.Itoa(n) + ";Jalan;Kebun;55271;Gedongtengen;;;;;;"
	}
	found := i.preview(t, csvOf(companyHeader, rows...))

	require.Equal(t, int32(150), found.Wrong)
	require.Len(t, found.RejectedRows, 100)
	require.Equal(t, int32(101), found.RejectedRows[99].Line)
}

// S15: 10 uploads per minute per Account.
func TestTheEleventhUploadInAMinuteIsRefused(t *testing.T) {
	i := newImporter(t, companyMode)
	for range 10 {
		i.preview(t, csvOf(companyHeader, lokasi("A")))
	}
	testkit.RequireError(t, i.upload(t, csvOf(companyHeader, lokasi("A"))), http.StatusTooManyRequests, apierror.CodeRateLimited)
}

// AC23, AB8: a Group file of several Companies; an unknown and an inactive code give one and the same reason.
func TestAGroupUploadMakesOneRunPerCompany(t *testing.T) {
	i := newImporter(t, groupMode)
	ptB, closed := i.kit.NewCompany(t), i.kit.NewCompany(t)
	giveCode(t, i.kit, i.company, "PTA", "PT A")
	giveCode(t, i.kit, ptB, "PTB", "PT B")
	giveCode(t, i.kit, closed, "PTC", "PT C")
	_, err := i.kit.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, closed)
	require.NoError(t, err)

	found := i.preview(t, csvOf(groupHeader+";Catatan",
		"PTA;"+lokasi("A")+";z",
		"ptb;"+lokasi("A")+";z",
		"PTC;"+lokasi("B")+";z",
		"XXX;"+lokasi("C")+";z",
		";"+lokasi("D")+";z"))

	require.Equal(t, "previewed", found.Status)
	require.Equal(t, int32(3), found.Wrong)
	require.Equal(t, []string{"Catatan"}, found.IgnoredColumns)
	require.Len(t, found.Companies, 2)
	require.Equal(t, []string{"PTA", "PTB"}, []string{found.Companies[0].Code, found.Companies[1].Code})
	require.Equal(t, int32(1), found.Companies[0].New)
	require.Equal(t, int32(1), found.Companies[1].New, "one code in two Companies is no duplicate")

	column := "Kode Perusahaan"
	require.Len(t, found.RejectedRows, 3)
	unknown := "Perusahaan tidak ditemukan atau nonaktif."
	for n, want := range []struct {
		line    int32
		code    *string
		message string
	}{{4, ptr("PTC"), unknown}, {5, ptr("XXX"), unknown}, {6, nil, "Wajib diisi."}} {
		row := found.RejectedRows[n]
		require.Equal(t, want.line, row.Line)
		require.Equal(t, want.code, row.CompanyCode)
		require.Equal(t, &column, row.Column)
		require.Equal(t, want.message, row.Message)
		require.False(t, row.UpdateOnly)
	}

	require.Equal(t, found, answer[location.LocationImportDTO](t, i.get(t, "/"+found.ID), http.StatusOK))
	require.Equal(t, 2, i.count(t, `SELECT count(*) FROM import_runs WHERE batch_id = $1`, found.ID))
	require.Equal(t, 2, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.uploaded' AND company_id IS NOT NULL`))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.uploaded' AND company_id IS NULL`))
	require.Zero(t, i.count(t, `SELECT count(*) FROM locations`))
}

func ptr[T any](value T) *T { return &value }

func TestAGroupFileOfUnknownCompaniesOnlyHasNoRun(t *testing.T) {
	i := newImporter(t, groupMode)
	found := i.preview(t, csvOf(groupHeader, "XXX;"+lokasi("A")))

	require.Equal(t, "previewed", found.Status)
	require.Empty(t, found.Companies)
	require.Equal(t, int32(1), found.Wrong)
	require.Len(t, found.RejectedRows, 1)
}

// AB7: the id of another Company, mode, or module is not found, also for the rows.
func TestAnImportOfAnotherCompanyModeOrModuleIsNotFound(t *testing.T) {
	company := newImporter(t, companyMode)
	kit := company.kit
	ptB := kit.NewCompany(t)
	other := importer{kit: kit, handler: company.handler, m: companyMode, company: ptB, who: companyMode.signIn(t, kit, ptB, companyMode.imports)}
	group := importer{kit: kit, handler: company.handler, m: groupMode, company: company.company, who: groupMode.signIn(t, kit, company.company, groupMode.imports)}
	giveCode(t, kit, ptB, "PTB", "PT B")

	ofB := other.preview(t, csvOf(companyHeader, lokasi("A"))).ID
	batch := group.preview(t, csvOf(groupHeader, "PTB;"+lokasi("A"))).ID
	var runOfBatch string
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id::text FROM import_runs WHERE batch_id = $1`, batch).Scan(&runOfBatch))
	var foreign uuid.UUID
	require.NoError(t, db.InCompany(t.Context(), kit.App, company.company, func(ctx context.Context, tx pgx.Tx) (err error) {
		foreign, err = imports.CreateRun(ctx, tx, actor.Actor{AccountID: company.who.AccountID},
			imports.NewRun{CompanyID: company.company, Module: "contoh", Rows: []byte("x")})
		return err
	}))

	for _, one := range []struct {
		who importer
		id  string
	}{
		{company, ofB}, {company, batch}, {company, runOfBatch}, {company, foreign.String()}, {company, uuid.NewV7().String()},
		{group, ofB}, {group, runOfBatch}, {group, foreign.String()}, {group, uuid.NewV7().String()},
	} {
		for _, path := range []string{"", "/rows"} {
			testkit.RequireError(t, one.who.get(t, "/"+one.id+path), http.StatusNotFound, apierror.CodeNotFound)
		}
	}
}

// BR28: the rows of an ended run are gone, so the answer keeps its counts only.
func TestAnEndedRunKeepsItsCountsOnly(t *testing.T) {
	i := newImporter(t, companyMode)
	id := i.preview(t, csvOf(companyHeader, "A;A;Jalan;Kebun;55271;Gedongtengen;;;;;;")).ID
	_, err := i.kit.Owner.Exec(t.Context(), `
		UPDATE import_runs SET status = 'failed', failure = 'stopped', rows = '', finished_at = now(), started_by = created_by
		WHERE id = $1`, id)
	require.NoError(t, err)

	found := answer[location.LocationImportDTO](t, i.get(t, "/"+id), http.StatusOK)
	require.Equal(t, "done", found.Status)
	require.Equal(t, "failed", found.Companies[0].Status)
	require.Equal(t, "stopped", *found.Companies[0].Failure)
	require.Empty(t, found.RejectedRows)
	require.Equal(t, int32(1), found.Wrong)
}
