package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// File is a CSV answer of Huma.
type File struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	ContentLength      string `header:"Content-Length"`
	Body               []byte
}

// FileResponses documents the CSV answer of an operation.
func FileResponses() map[string]*huma.Response {
	return map[string]*huma.Response{"200": {
		Description: "The CSV file",
		Content:     map[string]*huma.MediaType{"text/csv": {Schema: &huma.Schema{Type: huma.TypeString}}},
	}}
}

// NewFile writes the whole file before the first byte leaves the API: a stream that breaks looks like a short file. The
// name has no date, because the API does not know the time zone of the reader.
func NewFile(name string, table Table) (*File, error) {
	data, err := encode(table)
	if err != nil {
		return nil, err
	}
	return &File{
		ContentType:        "text/csv; charset=utf-8",
		ContentDisposition: `attachment; filename="` + name + `.csv"`,
		ContentLength:      strconv.Itoa(len(data)),
		Body:               data,
	}, nil
}

// encode writes UTF-8 with a BOM, the separator ";", and CRLF. A spreadsheet with Indonesian settings opens it in columns.
func encode(table Table) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("\uFEFF")
	writer := csv.NewWriter(&out)
	writer.Comma, writer.UseCRLF = ';', true

	header := make([]string, len(table.Columns))
	for i, column := range table.Columns {
		header[i] = column.Label
	}
	for _, row := range append([][]string{header}, table.Rows...) {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = escapeCell(cell)
		}
		if err := writer.Write(cells); err != nil {
			return nil, fmt.Errorf("write csv row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("write csv: %w", err)
	}
	return out.Bytes(), nil
}

// escapeCell adds one ' to a cell that a spreadsheet could run as a formula (S18). A cell that already starts with ' and
// then a sign gets one more, so the value stays readable without a loss.
func escapeCell(text string) string {
	rest := strings.TrimLeft(text, "'")
	if rest != "" && strings.ContainsRune("=+-@\t\r", rune(rest[0])) {
		return "'" + text
	}
	return text
}
