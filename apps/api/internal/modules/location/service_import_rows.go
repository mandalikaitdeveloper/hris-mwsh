package location

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

// The stored form of the rows of an import. A run keeps them in import_runs.rows, a batch keeps the rows without a known
// Company in import_batches.rejected. A preview lives up to a day and a failed run 7 days, so a later release reads
// older rows: a new field is optional, and a changed meaning needs a new version.

const (
	rowsVersion = 1
	// maxStoredCell is the longest cell that is stored. It is above the longest column (the address, 500), so a cut cell
	// still fails its check.
	maxStoredCell = 1000
)

// sheetRow is one row as read: trimmed and unescaped cells by the header name of the template.
type sheetRow struct {
	Line  int               `json:"line"`
	Cells map[string]string `json:"cells"`
	// Wide says that the row has more cells than the header.
	Wide bool `json:"wide,omitempty"`
}

// rowReason is one reason why a row is wrong. Column is a header name, or empty for the whole row.
type rowReason struct {
	Column  string `json:"column,omitempty"`
	Message string `json:"message"`
	// UpdateOnly marks a reason of the stored Location of the same code: with "skip" the row changes nothing (BR26).
	UpdateOnly bool `json:"update_only,omitempty"`
}

// storedRow is what T4 writes from and what the CSV of the rows shows.
type storedRow struct {
	sheetRow
	// Values holds the checked values of a row that was right for at least one choice.
	Values  *LocationInput `json:"values,omitempty"`
	Reasons []rowReason    `json:"reasons,omitempty"`
}

type storedRows struct {
	Version int         `json:"v"`
	Rows    []storedRow `json:"rows"`
}

// cut shortens each cell of a row that is stored.
func (r sheetRow) cut() sheetRow {
	cells := make(map[string]string, len(r.Cells))
	for name, value := range r.Cells {
		if utf8.RuneCountInString(value) > maxStoredCell {
			value = string([]rune(value)[:maxStoredCell])
		}
		cells[name] = value
	}
	r.Cells = cells
	return r
}

func encodeRows(rows []storedRow) ([]byte, error) {
	raw, err := json.Marshal(storedRows{Version: rowsVersion, Rows: rows})
	if err != nil {
		return nil, fmt.Errorf("encode import rows: %w", err)
	}
	return raw, nil
}

func decodeRows(raw []byte) ([]storedRow, error) {
	var out storedRows
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode import rows: %w", err)
	}
	if out.Version > rowsVersion {
		return nil, fmt.Errorf("decode import rows: unknown version %d", out.Version)
	}
	return out.Rows, nil
}
