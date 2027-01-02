package location

import (
	"context"
	"strings"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/report"
)

// rowsName is the name of the CSV of the rows of an import.
const rowsName = "baris-impor-lokasi"

// ImportRows returns the rows of the run of the Company of the caller as CSV, to correct and upload again.
// Errors: ErrCompanyNotFound, imports.ErrNotFound, and imports.ErrRowsGone.
func (s *Service) ImportRows(ctx context.Context, caller actor.Actor, id uuid.UUID) (*report.File, error) {
	found, err := s.loadImport(ctx, caller, id)
	if err != nil {
		return nil, err
	}
	return rowsFile(found.rows, companyImport)
}

// GroupImportRows returns the rows of every run of a batch, and the rows without a known Company, by line.
// Errors: imports.ErrNotFound and imports.ErrRowsGone.
func (s *Service) GroupImportRows(ctx context.Context, _ actor.Actor, id uuid.UUID) (*report.File, error) {
	found, err := s.loadBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	return rowsFile(found.rows, groupImport)
}

// rowsFile writes the columns of the template of the mode and "Alasan". csvfile escapes a cell that a spreadsheet could
// run as a formula (S18). Rows of an ended run are gone; the others that are kept make the file.
func rowsFile(rows []storedRow, mode importMode) (*report.File, error) {
	if len(rows) == 0 {
		return nil, imports.ErrRowsGone
	}
	columns := importColumns(mode)
	table := report.Table{Rows: make([][]string, len(rows))}
	for _, column := range columns {
		table.Columns = append(table.Columns, report.Heading{Key: column.Name, Label: column.Name})
	}
	table.Columns = append(table.Columns, report.Heading{Key: colReason, Label: colReason})
	for i, row := range rows {
		cells := make([]string, 0, len(columns)+1)
		for _, column := range columns {
			cells = append(cells, row.Cells[column.Name])
		}
		table.Rows[i] = append(cells, reasonText(row.Reasons))
	}
	return report.NewFile(rowsName, table)
}

func reasonText(reasons []rowReason) string {
	texts := make([]string, len(reasons))
	for i, reason := range reasons {
		texts[i] = reason.Message
		if reason.Column != "" {
			texts[i] = reason.Column + ": " + reason.Message
		}
	}
	return strings.Join(texts, "; ")
}
