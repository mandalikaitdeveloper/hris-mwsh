// Package csvfile reads and writes the CSV files of imports and exports. It knows no module and no column.
package csvfile

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

const byteOrderMark = "\uFEFF"

// risky says whether a spreadsheet could run the text as a formula, also behind some ' signs.
func risky(text string) bool {
	rest := strings.TrimLeft(text, "'")
	return rest != "" && strings.ContainsRune("=+-@\t\r", rune(rest[0]))
}

// EscapeCell adds one ' to a text cell that a spreadsheet could run as a formula (S18). A cell that already starts with '
// and then a sign gets one more, so the value stays readable without a loss.
func EscapeCell(text string) string {
	if risky(text) {
		return "'" + text
	}
	return text
}

// UnescapeCell takes exactly the one ' of EscapeCell off again.
func UnescapeCell(text string) string {
	if rest, ok := strings.CutPrefix(text, "'"); ok && risky(rest) {
		return rest
	}
	return text
}

// Encode writes UTF-8 with a BOM, the separator ";", and CRLF, which a spreadsheet with Indonesian settings opens in
// columns. The first row is the header. It escapes every cell.
func Encode(rows [][]string) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString(byteOrderMark)
	writer := csv.NewWriter(&out)
	writer.Comma, writer.UseCRLF = ';', true
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = EscapeCell(cell)
		}
		if err := writer.Write(cells); err != nil {
			return nil, fmt.Errorf("csvfile: write row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("csvfile: write: %w", err)
	}
	return out.Bytes(), nil
}
