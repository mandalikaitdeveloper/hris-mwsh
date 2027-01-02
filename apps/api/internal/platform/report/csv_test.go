package report

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTheFileOpensInColumnsInASpreadsheet(t *testing.T) {
	file, err := NewFile("pengguna", Table{
		Columns: []Heading{{Key: "username", Label: "Nama Pengguna"}, {Key: "name", Label: "Nama"}},
		Rows:    [][]string{{"abc", "José; \"Budi\""}, {"007", ""}, {"x", "dua\nbaris"}},
	})
	require.NoError(t, err)
	want := "\uFEFFNama Pengguna;Nama\r\nabc;\"José; \"\"Budi\"\"\"\r\n007;\r\nx;\"dua\r\nbaris\"\r\n"
	require.Equal(t, want, string(file.Body))
	require.Equal(t, "text/csv; charset=utf-8", file.ContentType)
	require.Equal(t, `attachment; filename="pengguna.csv"`, file.ContentDisposition)
	require.Equal(t, strconv.Itoa(len(want)), file.ContentLength)
}

func TestAFileWithoutRowsHoldsTheHeader(t *testing.T) {
	file, err := NewFile("x", Table{Columns: []Heading{{Key: "a", Label: "=A"}}})
	require.NoError(t, err)
	require.Equal(t, "\uFEFF'=A\r\n", string(file.Body))
}
