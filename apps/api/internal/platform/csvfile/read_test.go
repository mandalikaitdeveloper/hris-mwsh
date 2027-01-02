package csvfile_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/csvfile"
)

var columns = []csvfile.Column{{Name: "Kode", Required: true}, {Name: "Nama", Required: true}, {Name: "Telepon"}}

func readAll(t *testing.T, raw string) (rows []csvfile.Row, reader *csvfile.Reader, err error) {
	t.Helper()
	reader, err = csvfile.Open([]byte(raw), columns)
	if err != nil {
		return nil, nil, err
	}
	for {
		row, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return rows, reader, nil
		}
		if err != nil {
			return rows, reader, err
		}
		rows = append(rows, row)
	}
}

func refusal(t *testing.T, err error) csvfile.Error {
	t.Helper()
	refused, ok := errors.AsType[*csvfile.Error](err)
	require.True(t, ok, "%v", err)
	return *refused
}

func row(line int, cells ...string) csvfile.Row {
	return csvfile.Row{Line: line, Cells: cells, Width: 3}
}

func TestTheSameContentInFourFilesGivesTheSameRows(t *testing.T) {
	semicolon := "Kode;Nama;Telepon\r\nA;Budi;1\r\n"
	comma := "Kode,Nama,Telepon\nA,Budi,1\n"
	for _, raw := range []string{semicolon, comma, "\uFEFF" + semicolon, "\uFEFF" + comma} {
		rows, _, err := readAll(t, raw)
		require.NoError(t, err)
		require.Equal(t, []csvfile.Row{row(2, "A", "Budi", "1")}, rows, "%q", raw)
	}
}

func TestWindows1252IsReadAsText(t *testing.T) {
	for _, name := range []string{"Jos\u00e9", "Jos\xe9"} {
		rows, _, err := readAll(t, "Kode;Nama;Telepon\nA;"+name+";\n")
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, "José", rows[0].Cells[1])
	}
}

func TestTheHeaderMayBeInAnyOrderAndCase(t *testing.T) {
	rows, reader, err := readAll(t, " NAMA ;Extra; kode ;;\nBudi;x;A;;\n")
	require.NoError(t, err)
	require.Equal(t, []csvfile.Row{{Line: 2, Cells: []string{"A", "Budi", ""}, Width: 5}}, rows)
	require.Equal(t, 5, reader.Width())
	require.Equal(t, []string{"Extra"}, reader.Unknown())
}

func TestAMissingRequiredColumnIsNamed(t *testing.T) {
	_, _, err := readAll(t, "Kode;Name\nA;Budi\n")
	require.Equal(t, csvfile.Error{Kind: csvfile.MissingColumn, Column: "Nama", Line: 1}, refusal(t, err))
}

// Two cells of one column would lose one of them without a word.
func TestAColumnTwiceRefusesTheFile(t *testing.T) {
	_, _, err := readAll(t, "Kode;Nama;nama\nA;Budi;Ani\n")
	require.Equal(t, csvfile.Error{Kind: csvfile.RepeatedColumn, Column: "Nama", Line: 1}, refusal(t, err))
}

// The line of a row is the line of the file: after a skipped "sep=" line, an empty line, an empty row, and a cell with
// a line break.
func TestTheLineOfARowIsTheLineOfTheFile(t *testing.T) {
	raw := "sep=;\r\nKode;Nama;Telepon\r\nA;\"dua\r\nbaris\";\r\n\r\n;  ;\r\nB;x;\r\n;;\r\nC;y;\r\n"
	rows, _, err := readAll(t, raw)
	require.NoError(t, err)
	require.Equal(t, []csvfile.Row{row(3, "A", "dua\nbaris", ""), row(7, "B", "x", ""), row(9, "C", "y", "")}, rows)
}

func TestTheSepLineChoosesTheSeparator(t *testing.T) {
	for _, raw := range []string{"sep=,\nKode,Nama\nA,Budi;Ani\n", "\uFEFFSEP=;\nKode;Nama\nA;Budi;Ani\n"} {
		rows, _, err := readAll(t, raw)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, 3, rows[0].Line)
		require.Equal(t, "A", rows[0].Cells[0])
	}
}

func TestAQuoteASeparatorAndAnEmptyLastLineStayInOneCell(t *testing.T) {
	rows, _, err := readAll(t, "Kode;Nama;Telepon\nA;\"Budi \"\"B\"\"; S\";1\n\n")
	require.NoError(t, err)
	require.Equal(t, []csvfile.Row{row(2, "A", `Budi "B"; S`, "1")}, rows)
}

// S18: one ' goes, before the trim. A row with fewer or more cells says so by its width.
func TestACellIsUnescapedAndThenTrimmed(t *testing.T) {
	rows, _, err := readAll(t, "Kode;Nama;Telepon\n '=A1 ; Budi ;'+62812\nB;'=x\n''=A1;'a;;late\n")
	require.NoError(t, err)
	require.Equal(t, []csvfile.Row{
		row(2, "'=A1", "Budi", "+62812"),
		{Line: 3, Cells: []string{"B", "=x", ""}, Width: 2},
		{Line: 4, Cells: []string{"'=A1", "'a", ""}, Width: 4},
	}, rows)
}

// AB11: each refusal has its own kind, so a caller reads no text.
func TestAHostileFileIsRefused(t *testing.T) {
	const header = "Kode;Nama\n"
	long := strings.Repeat("x", csvfile.MaxLineBytes+1)
	for name, one := range map[string]struct {
		raw  string
		want csvfile.Error
	}{
		"zip":          {"PK\x03\x04rest", csvfile.Error{Kind: csvfile.Zip}},
		"empty zip":    {"PK\x05\x06\x00\x00", csvfile.Error{Kind: csvfile.Zip}},
		"png":          {"\x89PNG\r\n\x1a\n\x00\x00", csvfile.Error{Kind: csvfile.Image}},
		"jpeg":         {"\xff\xd8\xff\xe0\x00\x10JFIF", csvfile.Error{Kind: csvfile.Image}},
		"gif":          {"GIF89a\x01\x00", csvfile.Error{Kind: csvfile.Image}},
		"nul":          {header + "A;x\x00y\n", csvfile.Error{Kind: csvfile.Binary, Line: 2}},
		"long line":    {header + "A;b\n" + long + "\n", csvfile.Error{Kind: csvfile.LongLine, Line: 3}},
		"long header":  {long, csvfile.Error{Kind: csvfile.LongLine, Line: 1}},
		"open quote":   {header + "A;b\nB;\"rahasia\nC;d\n", csvfile.Error{Kind: csvfile.BrokenQuote, Line: 3}},
		"bare quote":   {"sep=;\n" + header + "A;rahasia\"x\n", csvfile.Error{Kind: csvfile.BrokenQuote, Line: 3}},
		"header quote": {"Kode;\"Nama\n", csvfile.Error{Kind: csvfile.BrokenQuote, Line: 1}},
		"empty":        {"", csvfile.Error{Kind: csvfile.NoHeader}},
		"only a bom":   {"\uFEFFsep=;\n\n", csvfile.Error{Kind: csvfile.NoHeader}},
	} {
		_, _, err := readAll(t, one.raw)
		got := refusal(t, err)
		require.Equal(t, one.want, got, name)
		require.NotEmpty(t, got.Error(), name)
		require.NotContains(t, got.Error(), "rahasia", name)
	}
}

// A file that starts with the two bytes of a bitmap is text.
func TestAHeaderThatLooksLikeABitmapIsText(t *testing.T) {
	reader, err := csvfile.Open([]byte("BMI;Kode;Nama\n"), columns)
	require.NoError(t, err)
	require.Equal(t, []string{"BMI"}, reader.Unknown())
}

func TestALineAtTheLimitIsRead(t *testing.T) {
	name := strings.Repeat("x", csvfile.MaxLineBytes-len("A;"))
	for _, end := range []string{"\n", "\r\n", ""} {
		rows, _, err := readAll(t, "Kode;Nama\r\nA;"+name+end)
		require.NoError(t, err, "%q", end)
		require.Len(t, rows, 1, "%q", end)
		require.Equal(t, name, rows[0].Cells[1], "%q", end)
	}
}

// Only the line break does not count: LF, or CR LF. Each other CR is a byte of the line.
func TestALineOverTheLimitIsRefused(t *testing.T) {
	full := "A;" + strings.Repeat("x", csvfile.MaxLineBytes-len("A;"))
	carriageReturns := strings.Repeat("\r", 100<<10)
	for name, line := range map[string]string{
		"one byte more, LF":         full + "x\n",
		"one byte more, CR LF":      full + "x\r\n",
		"one byte more, no break":   full + "x",
		"the limit and CR CR LF":    full + "\r\r\n",
		"100 KB of CR and LF":       carriageReturns + "\n",
		"100 KB of CR and no break": carriageReturns,
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := readAll(t, "Kode;Nama\n"+line)
			require.Error(t, err)
			require.Equal(t, csvfile.Error{Kind: csvfile.LongLine, Line: 2}, refusal(t, err))
		})
	}
}

// A caller counts the rows and stops: a broken row after its limit is never read.
func TestTheCallerStopsEarly(t *testing.T) {
	reader, err := csvfile.Open([]byte("Kode;Nama\nA;x\nB;\"broken\n"), columns)
	require.NoError(t, err)
	first, err := reader.Next()
	require.NoError(t, err)
	require.Len(t, first.Cells, 3)
	require.Equal(t, "A", first.Cells[0])
}
