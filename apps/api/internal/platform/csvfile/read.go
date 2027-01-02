package csvfile

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Column is one column that the caller expects.
type Column struct {
	Name     string
	Required bool
}

// Row is one row of a file.
type Row struct {
	Line  int      // the line of the file where the row starts, from 1
	Cells []string // one per Column, in the order of the columns; unescaped and trimmed; empty without its column
	Width int      // the number of cells in the file; compare it with Reader.Width
}

// Reader gives the rows of one file, one at a time, so a caller stops at its own limit.
type Reader struct {
	rows    *csv.Reader
	skipped int   // lines before the header that rows does not see
	places  []int // per Column, its cell in a record, or -1
	width   int
	unknown []string
}

// Open checks the kind of the file and reads its header. The names of the header match without regard to case and to the
// order. The caller limits the size of raw. Errors: *Error.
func Open(raw []byte, columns []Column) (*Reader, error) {
	text, err := decode(raw)
	if err != nil {
		return nil, err
	}
	reader := &Reader{}
	// Some tools write a first line "sep=;", which names the separator.
	comma := rune(0)
	if first, rest, _ := strings.Cut(text, "\n"); len(strings.TrimRight(first, "\r")) == len("sep=;") {
		switch strings.ToLower(strings.TrimRight(first, "\r")) {
		case "sep=;":
			comma, text, reader.skipped = ';', rest, 1
		case "sep=,":
			comma, text, reader.skipped = ',', rest, 1
		}
	}
	if comma == 0 {
		comma = separator(text)
	}
	reader.rows = csv.NewReader(strings.NewReader(text))
	reader.rows.Comma = comma
	reader.rows.FieldsPerRecord = -1 // Row.Width tells the caller
	if err := reader.header(columns); err != nil {
		return nil, err
	}
	return reader, nil
}

// separator returns the character that splits the header into more columns.
func separator(text string) rune {
	head, _, _ := strings.Cut(strings.TrimLeft(text, "\r\n"), "\n")
	if strings.Count(head, ";") > strings.Count(head, ",") {
		return ';'
	}
	return ','
}

func (r *Reader) header(columns []Column) error {
	names, line, err := r.record()
	if errors.Is(err, io.EOF) {
		return &Error{Kind: NoHeader}
	}
	if err != nil {
		return err
	}
	r.width = len(names)
	r.places = slices.Repeat([]int{-1}, len(columns))
	for place, cell := range names {
		name := cellText(cell)
		i := slices.IndexFunc(columns, func(column Column) bool { return strings.EqualFold(column.Name, name) })
		switch {
		case i < 0 && name != "":
			r.unknown = append(r.unknown, name)
		case i < 0:
		case r.places[i] >= 0:
			return &Error{Kind: RepeatedColumn, Column: columns[i].Name, Line: line}
		default:
			r.places[i] = place
		}
	}
	for i, column := range columns {
		if column.Required && r.places[i] < 0 {
			return &Error{Kind: MissingColumn, Column: column.Name, Line: line}
		}
	}
	return nil
}

// Next returns the next row that holds a value. It returns io.EOF at the end. Errors: io.EOF, *Error.
func (r *Reader) Next() (Row, error) {
	record, line, err := r.record()
	if err != nil {
		return Row{}, err
	}
	row := Row{Line: line, Cells: make([]string, len(r.places)), Width: len(record)}
	for i, place := range r.places {
		if place >= 0 && place < len(record) {
			row.Cells[i] = cellText(record[place])
		}
	}
	return row, nil
}

// record returns the next record with a value and its line. A cell with a line break counts all of its lines.
func (r *Reader) record() ([]string, int, error) {
	for {
		record, err := r.rows.Read()
		if errors.Is(err, io.EOF) {
			return nil, 0, io.EOF
		}
		if broken, ok := errors.AsType[*csv.ParseError](err); ok {
			return nil, 0, &Error{Kind: BrokenQuote, Line: broken.StartLine + r.skipped}
		}
		if err != nil {
			return nil, 0, fmt.Errorf("csvfile: read: %w", err)
		}
		if !slices.ContainsFunc(record, func(cell string) bool { return strings.TrimSpace(cell) != "" }) {
			continue
		}
		line, _ := r.rows.FieldPos(0)
		return record, line + r.skipped, nil
	}
}

// cellText takes the escape off before it trims, so one value survives an export and an import.
func cellText(cell string) string {
	return strings.TrimSpace(UnescapeCell(cell))
}

// Width is the number of cells of the header.
func (r *Reader) Width() int { return r.width }

// Unknown returns the names of the header that no Column has.
func (r *Reader) Unknown() []string { return r.unknown }
