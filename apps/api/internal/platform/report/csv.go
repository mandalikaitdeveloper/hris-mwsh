package report

import (
	"fmt"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/csvfile"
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

// encode puts the labels above the rows. csvfile owns the format and the escape of each cell (S18).
func encode(table Table) ([]byte, error) {
	header := make([]string, len(table.Columns))
	for i, column := range table.Columns {
		header[i] = column.Label
	}
	data, err := csvfile.Encode(append([][]string{header}, table.Rows...))
	if err != nil {
		return nil, fmt.Errorf("report: %w", err)
	}
	return data, nil
}
