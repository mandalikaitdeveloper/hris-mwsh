package location

import (
	"fmt"
	"slices"
	"uuid"

	"hris/api/internal/modules/location/internal/store"
)

// checkData is what the check reads for the rows of one Company, each part in one statement (D09).
type checkData struct {
	// regions holds each village of each district that has a postal code of the file.
	regions []store.RegionsByPostalCodesRow
	// keys has one entry per row, in the order of the rows. It is empty for rows without a known Company, which have no
	// stored Location to compare with.
	keys   []importKey
	stored map[uuid.UUID]store.GetLocationRow
	// count is the number of Locations of the Company.
	count int64
}

// importKey is the code and the name of a row as the unique indexes compare them, and the stored Locations with them.
type importKey struct {
	CodeKey, NameKey string
	CodeID, NameID   *uuid.UUID
}

// checkedRow is one row with its outcome.
type checkedRow struct {
	storedRow
	// Stored is the Location with the same code, or nil for a new one.
	Stored *store.GetLocationRow
	// Changed names the fields that an update would change.
	Changed []string
}

// checkedSheet is the outcome of the rows of one Company. Each wrong row counts once, as wrong for each choice or as
// wrong with update only.
type checkedSheet struct {
	Rows                                []checkedRow
	New, Existing, Wrong, WrongOnUpdate int
}

// judgeRows checks the rows against data. The upload and the worker use it, so both give one answer.
func (s *Service) judgeRows(rows []sheetRow, data checkData) checkedSheet {
	sheet := checkedSheet{Rows: make([]checkedRow, 0, len(rows))}
	codes, names := map[string]int{}, map[string]int{} // key → line of the first row
	added := int64(0)
	for i, row := range rows {
		cells := s.readCells(row)
		cells.resolveRegion(row.Cells[colDistrict], row.Cells[colVillage], data.regions)
		out := checkedRow{storedRow: storedRow{sheetRow: row, Reasons: cells.reasons}}
		if len(data.keys) > 0 {
			key := data.keys[i]
			out.Stored = data.location(key.CodeID)
			out.Reasons = append(out.Reasons, storedReasons(out.Stored, key.NameID)...)
			out.Reasons = append(out.Reasons, repeated(codes, key.CodeKey, row.Line, colCode, "Kode")...)
			out.Reasons = append(out.Reasons, repeated(names, key.NameKey, row.Line, colName, "Nama")...)
		}
		if !blocked(out.Reasons) && out.Stored == nil && len(data.keys) > 0 {
			if added++; data.count+added > maxLocations {
				out.Reasons = append(out.Reasons, rowReason{Message: "Jumlah Lokasi sudah mencapai batas 500."})
			}
		}
		if !blocked(out.Reasons) {
			values, point := cells.values(out.Stored)
			out.Values = &values
			if out.Stored != nil {
				out.Changed = changedFields(toDTO(*out.Stored), values, point, *values.TimeZone, values.PostalCode)
			}
		}
		sheet.count(out)
	}
	return sheet
}

func (d checkData) location(id *uuid.UUID) *store.GetLocationRow {
	if id == nil {
		return nil
	}
	found, ok := d.stored[*id]
	if !ok {
		return nil
	}
	return &found
}

// storedReasons are the reasons that come from the stored Location of the same code; with "skip" the row changes
// nothing, so they block an update only (BR26). A name of another Location blocks a new row with each choice.
func storedReasons(stored *store.GetLocationRow, nameID *uuid.UUID) []rowReason {
	var out []rowReason
	if stored != nil && stored.Status != statusActive {
		out = append(out, rowReason{Column: colCode, Message: "Lokasi ini nonaktif. Aktifkan dahulu.", UpdateOnly: true})
	}
	if nameID != nil && (stored == nil || *nameID != stored.ID) {
		out = append(out, rowReason{Column: colName, Message: "Nama ini sudah dipakai Lokasi lain.", UpdateOnly: stored != nil})
	}
	return out
}

// repeated names the first row with the same key. seen keeps the line of each first one.
func repeated(seen map[string]int, key string, line int, column, word string) []rowReason {
	if key == "" {
		return nil
	}
	if first, ok := seen[key]; ok {
		return []rowReason{{Column: column, Message: fmt.Sprintf("%s ini sudah ada di baris %d.", word, first)}}
	}
	seen[key] = line
	return nil
}

// blocked reports a reason that holds for each choice.
func blocked(reasons []rowReason) bool {
	return slices.ContainsFunc(reasons, func(r rowReason) bool { return !r.UpdateOnly })
}

// count adds the row. A wrong row is neither new nor existing, and no row is wrong in both numbers.
func (s *checkedSheet) count(row checkedRow) {
	s.Rows = append(s.Rows, row)
	switch {
	case blocked(row.Reasons):
		s.Wrong++
	case row.Stored == nil:
		s.New++
	default:
		s.Existing++
		if len(row.Reasons) > 0 {
			s.WrongOnUpdate++
		}
	}
}

// values gives the fields to store: for a new Location the defaults, for a stored one its value where an optional cell
// is empty. With another district, an empty village is none and an empty zone is the one of the province (BR24).
func (c *cellRow) values(stored *store.GetLocationRow) (LocationInput, *LocationPoint) {
	out := c.input
	out.DistrictCode, out.VillageCode = c.district, c.village
	zone := c.provinceZone
	var kept *LocationPoint
	if stored != nil {
		out.Code = stored.Code // the code is the key of the match
		before := toDTO(*stored)
		kept = before.Point
		if out.Phone == nil {
			out.Phone = stored.Phone
		}
		if stored.DistrictCode == c.district {
			zone = stored.TimeZone
			if out.VillageCode == nil {
				out.VillageCode = stored.VillageCode
			}
		}
	}
	if c.zone != nil {
		zone = *c.zone
	}
	out.TimeZone = &zone
	out.Point = kept
	if c.lat != nil {
		radius := int32(defaultRadius)
		if kept != nil {
			radius = kept.RadiusM
		}
		if c.radius != nil {
			radius = *c.radius
		}
		out.Point = &LocationPoint{Latitude: *c.lat, Longitude: *c.lon, RadiusM: radius}
	}
	return out, out.Point
}
