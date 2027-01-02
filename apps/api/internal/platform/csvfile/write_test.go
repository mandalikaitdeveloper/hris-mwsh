package csvfile_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/csvfile"
)

func TestAWrittenFileOpensInColumns(t *testing.T) {
	data, err := csvfile.Encode([][]string{{"Kode", "Nama"}, {"007", "José; \"Budi\""}, {"x", "dua\nbaris"}})
	require.NoError(t, err)
	require.Equal(t, "\uFEFFKode;Nama\r\n007;\"José; \"\"Budi\"\"\"\r\nx;\"dua\r\nbaris\"\r\n", string(data))
}

// S18: no cell starts a formula, and one ' comes off again.
func TestEachFormulaSignIsEscaped(t *testing.T) {
	for text, want := range map[string]string{
		"=1+1": "'=1+1", "+62812": "'+62812", "-5": "'-5", "@a": "'@a", "\ta": "'\ta", "\ra": "'\ra",
		"'=A1": "''=A1", "'": "'", "": "", "Budi": "Budi", "a=b": "a=b", "O'Neil": "O'Neil", "'a": "'a",
	} {
		require.Equal(t, want, csvfile.EscapeCell(text), "%q", text)
		require.Equal(t, text, csvfile.UnescapeCell(want), "%q", want)
	}
}

// T13: one ' goes on and the same one comes off, and no escaped cell starts with a sign.
func FuzzEscape(f *testing.F) {
	for _, seed := range []string{"=1", "'=1", "''", "-", "'''+", "a;b", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		cell := csvfile.EscapeCell(text)
		require.False(t, cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])), "%q", cell)
		require.Equal(t, text, csvfile.UnescapeCell(cell))
	})
}

// T13: every text survives a file that is written and read again.
func FuzzCells(f *testing.F) {
	for _, seed := range []string{"=1", "'=1", "a;b", "a,b", "\"", "-", "'''+", "José", "sep=;", "dua\nbaris"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		// A cell is trimmed, and the reader of Go turns CRLF into LF. A NUL byte or a text that is not UTF-8 is no cell.
		if text != strings.TrimSpace(text) || strings.ContainsAny(text, "\r\x00") || strings.ToValidUTF8(text, "") != text ||
			len(text) > 1000 {
			return
		}
		data, err := csvfile.Encode([][]string{{"Kode", "Nama"}, {"x", text}})
		require.NoError(t, err)
		reader, err := csvfile.Open(data, columns)
		require.NoError(t, err)
		row, err := reader.Next()
		require.NoError(t, err)
		require.Len(t, row.Cells, 3)
		require.Equal(t, text, row.Cells[1])
	})
}

// T13: no input breaks the reader. It ends, and it refuses with its own error only.
func FuzzOpen(f *testing.F) {
	for _, seed := range []string{
		"Kode;Nama\nA;b\n", "sep=;\nKode;Nama\n", "Kode,Nama\nA,\"b", "PK\x03\x04", "\xef\xbb\xbf", "Kode;Nama\n\xe9;\x81\n", "\r\r\r",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		reader, err := csvfile.Open(raw, columns)
		for err == nil {
			var row csvfile.Row
			if row, err = reader.Next(); err == nil {
				require.Len(t, row.Cells, len(columns))
				require.Positive(t, row.Line)
			}
		}
		if !errors.Is(err, io.EOF) {
			_, ok := errors.AsType[*csvfile.Error](err)
			require.True(t, ok, "%v", err)
		}
	})
}
