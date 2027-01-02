package location

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/location/internal/store"
)

// checkRows reads what the check needs, each part in one statement (D09), and judges the rows. companyID nil is for
// rows without a known Company: they have no stored Location to compare with. The caller binds tx to the Company
// (db.InCompany), else it uses any transaction.
func (s *Service) checkRows(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, rows []sheetRow) (checkedSheet, error) {
	var data checkData
	var postal []string
	codes, names := make([]string, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		codes[i], names[i] = row.Cells[colCode], row.Cells[colName]
		if code := row.Cells[colPostal]; postalPattern.MatchString(code) && !slices.Contains(postal, code) {
			postal = append(postal, code)
		}
	}
	var err error
	if data.regions, err = regionsByPostalCodes(ctx, tx, postal); err != nil {
		return checkedSheet{}, err
	}
	if companyID != uuid.Nil() {
		if data.keys, err = matchKeys(ctx, tx, companyID, codes, names); err != nil {
			return checkedSheet{}, err
		}
		if data.stored, err = locationsByIDs(ctx, tx, companyID, data.keys); err != nil {
			return checkedSheet{}, err
		}
		if data.count, err = countAll(ctx, tx, companyID); err != nil {
			return checkedSheet{}, err
		}
	}
	return s.judgeRows(rows, data), nil
}

// byID turns the answer of GetLocationsByIDs into the shape of one Location.
func byID(rows []store.GetLocationsByIDsRow) map[uuid.UUID]store.GetLocationRow {
	out := make(map[uuid.UUID]store.GetLocationRow, len(rows))
	for _, row := range rows {
		out[row.ID] = store.GetLocationRow(row)
	}
	return out
}
