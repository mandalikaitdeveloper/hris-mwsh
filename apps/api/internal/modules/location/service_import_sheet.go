package location

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"hris/api/internal/platform/csvfile"
)

// The limits of a file (BR27).
const (
	maxFileBytes = 1 << 20
	maxFileRows  = 500
)

// The detail codes of a refused file (api.md → Import).
const (
	fileType       = "file_type"
	fileBroken     = "file_broken"
	columnMissing  = "column_missing"
	columnRepeated = "column_repeated"
	columnForeign  = "column_foreign"
	tooManyRows    = "too_many_rows"
	noRows         = "no_rows"
)

// fileError refuses a whole file with one detail. path is a header name, a line number, or "file".
type fileError struct{ code, path, message string }

func (e *fileError) Error() string { return "import file refused: " + e.code }

func refuseFile(code, message string) error {
	return &fileError{code: code, path: "file", message: message}
}

// sheet is the rows of one file, before any check of a value.
type sheet struct {
	rows []sheetRow
	// ignored are the header names that the template does not have.
	ignored []string
}

// readSheet checks the kind, the header, and the number of rows. It stops reading above the limit.
func readSheet(raw []byte, mode importMode) (sheet, error) {
	columns := fileColumns(mode)
	reader, err := csvfile.Open(raw, columns)
	if err != nil {
		return sheet{}, refusal(err, mode)
	}
	var out sheet
	for _, name := range reader.Unknown() {
		switch {
		case mode == companyImport && strings.EqualFold(name, colCompany):
			return sheet{}, refuseFile(columnForeign, "Berkas ini memakai template mode Grup. Gunakan template Perusahaan.")
		case !strings.EqualFold(name, colReason):
			out.ignored = append(out.ignored, name)
		}
	}
	for {
		row, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return sheet{}, refusal(err, mode)
		}
		if len(out.rows) == maxFileRows {
			return sheet{}, refuseFile(tooManyRows, fmt.Sprintf("Berkas berisi lebih dari %d baris.", maxFileRows))
		}
		cells := make(map[string]string, len(columns))
		for i, column := range columns {
			cells[column.Name] = row.Cells[i]
		}
		out.rows = append(out.rows, sheetRow{Line: row.Line, Cells: cells, Wide: row.Width > reader.Width()})
	}
	if len(out.rows) == 0 {
		return sheet{}, refuseFile(noRows, "Berkas tidak berisi baris data.")
	}
	out.ignored = slices.Clip(out.ignored)
	return out, nil
}

// refusal turns a reason of csvfile into the detail code of the API. Any other error stays as it is.
func refusal(err error, mode importMode) error {
	found, ok := errors.AsType[*csvfile.Error](err)
	if !ok {
		return fmt.Errorf("read import file: %w", err)
	}
	switch found.Kind {
	case csvfile.Zip, csvfile.Image, csvfile.Binary:
		return refuseFile(fileType, "Berkas ini bukan CSV. Simpan sebagai CSV dulu.")
	case csvfile.LongLine, csvfile.BrokenQuote:
		line := fmt.Sprint(found.Line)
		return &fileError{code: fileBroken, path: line, message: "Berkas rusak di baris " + line + "."}
	case csvfile.NoHeader:
		return refuseFile(noRows, "Berkas tidak berisi baris data.")
	case csvfile.MissingColumn:
		if mode == groupImport && found.Column == colCompany {
			return refuseFile(columnForeign, "Kolom Kode Perusahaan tidak ada. Gunakan template mode Grup.")
		}
		return &fileError{code: columnMissing, path: found.Column, message: "Kolom " + found.Column + " tidak ada."}
	case csvfile.RepeatedColumn:
		return &fileError{code: columnRepeated, path: found.Column, message: "Kolom " + found.Column + " ada dua kali."}
	}
	return fmt.Errorf("read import file: %w", err)
}
