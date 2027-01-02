package report

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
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

// S18, AB4: no cell starts a formula.
func TestEachFormulaSignIsEscaped(t *testing.T) {
	for text, want := range map[string]string{
		"=1+1": "'=1+1", "+62812": "'+62812", "-5": "'-5", "@a": "'@a", "\ta": "'\ta", "\ra": "'\ra",
		"'=A1": "''=A1", "'": "'", "": "", "Budi": "Budi", "a=b": "a=b", "O'Neil": "O'Neil",
	} {
		require.Equal(t, want, escapeCell(text), "%q", text)
	}
}

// T13: every text survives the file, and no cell starts with a sign.
func FuzzCells(f *testing.F) {
	for _, seed := range []string{"=1", "'=1", "a;b", "\"", "-", "'''+"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		// The reader of Go turns CRLF into LF, and a lone CR is no line break.
		if strings.ContainsAny(text, "\r\n") {
			return
		}
		data, err := encode(Table{Columns: []Heading{{Label: "A"}, {Label: "B"}}, Rows: [][]string{{"x", text}}})
		require.NoError(t, err)
		reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF"))))
		reader.Comma = ';'
		rows, err := reader.ReadAll()
		require.NoError(t, err)
		cell := rows[1][1]
		require.False(t, cell != "" && strings.ContainsRune("=+-@\t", rune(cell[0])), "%q", cell)
		if cell != text {
			require.Equal(t, "'"+text, cell)
		}
	})
}
