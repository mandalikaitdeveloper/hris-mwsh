package report

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// S18: the bytes of a file, written down before the CSV code moved to csvfile. A caller must see no change.
func TestTheBytesOfAFileDoNotChange(t *testing.T) {
	file, err := NewFile("x", Table{
		Columns: []Heading{{Label: "=A"}, {Label: "Nama; \"B\""}, {Label: ""}},
		Rows: [][]string{
			{"=1+1", "+62812", "-5"},
			{"@a", "\ta", "\ra"},
			{"'=A1", "'", "'''+"},
			{" lead", "a,b", "a\r\nb"},
			{"sep=;", `\.`, "José €"},
			{"", "", ""},
		},
	})
	require.NoError(t, err)
	want := "\uFEFF'=A;\"Nama; \"\"B\"\"\";\r\n" +
		"'=1+1;'+62812;'-5\r\n" +
		"'@a;'\ta;\"'a\"\r\n" +
		"''=A1;';''''+\r\n" +
		"\" lead\";a,b;\"a\r\nb\"\r\n" +
		"\"sep=;\";\"\\.\";José €\r\n" +
		";;\r\n"
	require.Equal(t, want, string(file.Body))
}
