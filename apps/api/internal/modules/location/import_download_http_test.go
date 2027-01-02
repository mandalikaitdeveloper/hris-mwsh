package location_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// AC21, api.md → Import: all rows in their order, the columns of the template, and "Alasan" for the wrong ones. Formula
// signs are escaped (S18, AB11).
func TestTheRowsOfAnImportComeWithTheirReasons(t *testing.T) {
	i := newImporter(t, companyMode)
	found := i.preview(t, csvOf("Catatan;"+companyHeader,
		"x;A;=SUM(A1);Jalan;Kantor;55271;Gedongtengen;;;;;;",
		"x;B;Lokasi B;Jalan;Kebun;5527;Gedongtengen;;;+62 812;;;",
		"x;C;\"Lokasi; C\";\"Jalan\nDua\";kantor;55271;Gedongtengen;;;;;;"))

	res := i.get(t, "/"+found.ID+"/rows")

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "text/csv; charset=utf-8", res.Header.Get("Content-Type"))
	require.Equal(t, `attachment; filename="baris-impor-lokasi.csv"`, res.Header.Get("Content-Disposition"))
	want := "\uFEFF" + companyHeader + ";Alasan\r\n" +
		"A;'=SUM(A1);Jalan;Kantor;55271;Gedongtengen;;;;;;;\r\n" +
		"B;Lokasi B;Jalan;Kebun;5527;Gedongtengen;;;'+62 812;;;;" +
		"Jenis: Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya.; Kode Pos: Kode Pos harus 5 angka.\r\n" +
		"C;\"Lokasi; C\";\"Jalan\r\nDua\";kantor;55271;Gedongtengen;;;;;;;\r\n"
	// The reasons hold ";", so the cell is quoted.
	want = replaceOnce(t, want,
		"Jenis: Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya.; Kode Pos: Kode Pos harus 5 angka.",
		"\"Jenis: Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya.; Kode Pos: Kode Pos harus 5 angka.\"")
	require.Equal(t, want, string(res.Body))

	again := i.preview(t, res.Body)
	require.Equal(t, int32(1), again.Wrong, "the corrected file passes the upload again")
	require.Empty(t, again.IgnoredColumns)
	require.Equal(t, found.RejectedRows[0].Message, again.RejectedRows[0].Message)
}

// The Group file holds the rows of every run and the rows without a known Company, by line.
func TestTheRowsOfAGroupImportHoldEveryRowByLine(t *testing.T) {
	i := newImporter(t, groupMode)
	ptB := i.kit.NewCompany(t)
	giveCode(t, i.kit, i.company, "PTA", "PT A")
	giveCode(t, i.kit, ptB, "PTB", "PT B")
	found := i.preview(t, csvOf(groupHeader,
		"PTB;"+lokasi("A"),
		"XXX;"+lokasi("B"),
		"PTA;"+lokasi("C")))

	res := i.get(t, "/"+found.ID+"/rows")

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "\uFEFF"+groupHeader+";Alasan\r\n"+
		"PTB;"+lokasi("A")+";\r\n"+
		"XXX;"+lokasi("B")+";Kode Perusahaan: Perusahaan tidak ditemukan atau nonaktif.\r\n"+
		"PTA;"+lokasi("C")+";\r\n", string(res.Body))
}

// BR28: an ended run has no rows, so there is nothing to download.
func TestTheRowsOfAnEndedRunAreNotFound(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		content := csvOf(companyHeader, lokasi("A"))
		if m.name == groupMode.name {
			giveCode(t, i.kit, i.company, "PTA", "PT A")
			content = csvOf(groupHeader, "PTA;"+lokasi("A"))
		}
		id := i.preview(t, content).ID
		_, err := i.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET status = 'done', rows = '', finished_at = now(), started_by = created_by`)
		require.NoError(t, err)

		testkit.RequireError(t, i.get(t, "/"+id+"/rows"), http.StatusNotFound, apierror.CodeNotFound)
	})
}

func replaceOnce(t *testing.T, text, old, with string) string {
	t.Helper()
	require.Equal(t, 1, strings.Count(text, old))
	return strings.Replace(text, old, with, 1)
}
