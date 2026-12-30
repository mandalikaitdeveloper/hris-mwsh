# CSV in and out

One package, `internal/platform/csvfile` (planned), serves import and export. The code was compiled and tested on 2026-12-30
with Go 1.27, also with random input.

## 1. Files that HRIS writes

UTF-8 with a BOM, separator `;`, CRLF, quotes per RFC 4180. Excel splits columns by the list separator of the computer. It is
`;` where the comma is the decimal sign, as in Indonesia. A file with `,` opens there in one column. A computer with English
settings needs Data → From Text/CSV; the upload page says so.

The template is the header row only, without an example row: users import it by mistake. Its name is
`template-<module>.csv`.

## 2. Code

```go
// Package csvfile reads and writes the CSV files of imports and exports.
package csvfile

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Decode returns UTF-8 text. Input is UTF-8 with or without a BOM, else Windows-1252, the encoding of an older
// spreadsheet export.
func Decode(raw []byte) (string, error) {
	raw = bytes.TrimPrefix(raw, []byte("\xEF\xBB\xBF"))
	if utf8.Valid(raw) {
		return string(raw), nil
	}
	text, err := charmap.Windows1252.NewDecoder().Bytes(raw)
	if err != nil {
		return "", fmt.Errorf("csvfile: decode: %w", err)
	}
	return string(text), nil
}

// Separator returns the character that splits the header into more columns.
func Separator(text string) rune {
	head, _, _ := strings.Cut(text, "\n")
	if strings.Count(head, ";") > strings.Count(head, ",") {
		return ';'
	}
	return ','
}

// NewReader returns a reader that accepts rows with a different number of cells. The caller reports them.
func NewReader(text string) *csv.Reader {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = Separator(text)
	r.FieldsPerRecord = -1
	return r
}

func risky(text string) bool {
	rest := strings.TrimLeft(text, "'")
	return rest != "" && strings.ContainsRune("=+-@\t\r", rune(rest[0]))
}

// EscapeCell adds one ' to a text cell that a spreadsheet could run as a formula.
func EscapeCell(text string) string {
	if risky(text) {
		return "'" + text
	}
	return text
}

// UnescapeCell takes exactly that one ' off again.
func UnescapeCell(text string) string {
	if rest, ok := strings.CutPrefix(text, "'"); ok && risky(rest) {
		return rest
	}
	return text
}

// NewWriter writes the BOM and returns a writer with ; and CRLF, which a spreadsheet with Indonesian settings opens
// in columns.
func NewWriter(w io.Writer) (*csv.Writer, error) {
	if _, err := io.WriteString(w, "\uFEFF"); err != nil {
		return nil, fmt.Errorf("csvfile: write BOM: %w", err)
	}
	out := csv.NewWriter(w)
	out.Comma = ';'
	out.UseCRLF = true
	return out, nil
}
```

- Decode first. Windows-1252 accepts almost every byte, so refuse other files before it: a NUL byte, or the first bytes of a
  zip or an image. An `.xlsx` file is a zip: say "Simpan sebagai CSV dulu."
- Skip a first line `sep=;` or `sep=,` before `NewReader`; some tools write it.
- `FieldPos(0)` of the reader gives the line of a row, also after a cell with a line break. Show that number.
- The Go reader turns CRLF inside a quoted cell into LF. That is fine for text.
- A broken quote stops the reader with a `*csv.ParseError`. Refuse the whole file and name the line.
- Write in a loop, then check `Flush` and `Error`. A failed write must not look like a short file.

## 3. Header

Compare headers after trim and lower case. The order is free. A missing required column refuses the file and is named. An
unknown column is a warning and is ignored. Skip rows whose cells are all empty.

## 4. Cells

| Type | Rule |
|---|---|
| Text | trim the ends; maximum length from the column list |
| Code (employee number, NIK, tax number, phone, bank account) | always text, never a number |
| Date | `YYYY-MM-DD` or `DD/MM/YYYY`; nothing else. The help shows one example |
| Number | digits, with `,` as the decimal sign. A thousands sign is a wrong row, because `1.500` has two readings |
| Enum | the Indonesian label of the screen, without regard to case |

**Lost zeros.** Excel turns `0012345` into `12345`. When a code has a fixed length and the cell is a shorter number, the preview
warns with the row. It never adds the zeros itself. **Lost digits.** Excel keeps 15 digits, so a number of 16 digits, such as a
NIK, ends in a zero or reads `3,17E+15`. A cell with an exponent is a wrong row. The upload page tells the user to format these
columns as text before typing.

A message about a wrong cell names the column and the rule. It does not repeat an identity number or a salary.

## 5. Formula signs (S18)

A cell that starts with `=`, `+`, `-`, `@`, a tab, or a CR can run as a formula. `EscapeCell` adds one `'`, and `UnescapeCell`
takes exactly that one off again. So every value survives an export and an import, also `'=A1` and a phone number `+62812`.

- Escape every text cell, also a header and a reason. A number that the server writes stays raw, or `-5` becomes text.
- Unescape after the parse and before the trim.

## 6. Tests

- [ ] One content in four files: `,` and `;`, with and without a BOM. Same rows.
- [ ] `José` in UTF-8 and in Windows-1252.
- [ ] A fuzz test: `UnescapeCell(EscapeCell(x)) == x`, and no escaped cell starts with a sign (T13).
- [ ] A quote, a separator, and a line break inside a cell. An empty last line.
- [ ] A lost zero is a warning. `1,23E+09` is a wrong row.
- [ ] A missing, a renamed, a moved, and an extra column.
- [ ] A zip and an image with the name `.csv` are refused.
