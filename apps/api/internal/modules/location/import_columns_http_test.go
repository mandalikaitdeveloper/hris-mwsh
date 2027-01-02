package location_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/testkit"
)

// companyHeader and groupHeader are the header rows of the two templates (api.md → Columns, BR21).
const (
	companyHeader = "Kode;Nama;Alamat;Jenis;Kode Pos;Kecamatan;Kelurahan;Zona Waktu;Telepon;Latitude;Longitude;Radius"
	groupHeader   = "Kode Perusahaan;" + companyHeader
)

func headerOf(m mode) string {
	if m.name == groupMode.name {
		return groupHeader
	}
	return companyHeader
}

// BR21, AC22: each mode has its own template, with the header row only.
func TestEachModeGivesItsOwnTemplate(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA := kit.NewCompany(t)
		who := m.signIn(t, kit, ptA, m.imports)

		res := kit.Do(t, testkit.Request{
			Method: http.MethodGet, Path: m.importBase + "/template", Token: who.Token, CompanyID: ptA,
		})
		require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
		require.Equal(t, "text/csv; charset=utf-8", res.Header.Get("Content-Type"))
		require.Equal(t, `attachment; filename="template-location.csv"`, res.Header.Get("Content-Disposition"))
		require.Equal(t, "\uFEFF"+headerOf(m)+"\r\n", string(res.Body))
	})
}

func TestTheColumnsAreTheOnesOfTheTemplate(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		kit := testkit.NewApp(t)
		ptA := kit.NewCompany(t)
		who := m.signIn(t, kit, ptA, m.imports)

		found := answer[location.LocationImportColumnList](t, kit.Do(t, testkit.Request{
			Method: http.MethodGet, Path: m.importBase + "/columns", Token: who.Token, CompanyID: ptA,
		}), http.StatusOK)

		var names, required []string
		for _, column := range found.Items {
			names = append(names, column.Name)
			require.NotEmpty(t, column.Help, column.Name)
			require.NotEmpty(t, column.Example, column.Name)
			if column.Required {
				required = append(required, column.Name)
			}
		}
		require.Equal(t, headerOf(m), strings.Join(names, ";"))
		want := []string{"Kode", "Nama", "Alamat", "Jenis", "Kode Pos", "Kecamatan"}
		if m.name == groupMode.name {
			want = append([]string{"Kode Perusahaan"}, want...)
		}
		require.Equal(t, want, required)
	})
}

// api.md → Import §Columns: the answer holds at most 20 unknown header names, each of at most 60 characters.
func TestAnUploadCutsTheUnknownColumns(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		names := []string{strings.Repeat("é", 61)}
		for n := range 20 {
			names = append(names, "Lain "+strconv.Itoa(n))
		}
		header := headerOf(m) + ";" + strings.Join(names, ";")
		row := lokasi("A")
		if m.name == groupMode.name {
			row = "PTA;" + row
		}

		found := i.preview(t, csvOf(header, row))

		want := append([]string{strings.Repeat("é", 60)}, names[1:20]...)
		require.Equal(t, want, found.IgnoredColumns)
	})
}
