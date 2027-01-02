package location

import (
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/location/internal/store"
)

// The rules of one cell (api.md → Columns). Length, range, control characters, and the zones of Indonesia come from the
// rules of the form: the schema and the Resolve of LocationInput, and checkPoint. Only the text of a file is read here.

const requiredCell = "Wajib diisi."

// cellRow is what the cells of one row say, before the stored Location of the same code counts.
type cellRow struct {
	input LocationInput // without a district, a village, a zone, and a point
	// lat, lon, and radius are the values of the point cells; lat and lon are set together.
	lat, lon     *float64
	radius       *int32
	zone         *string
	district     string // the district code that the names gave
	provinceZone string
	village      *string
	reasons      []rowReason
}

func (c *cellRow) wrong(column, message string) {
	c.reasons = append(c.reasons, rowReason{Column: column, Message: message})
}

var (
	postalPattern  = regexp.MustCompile(`^[0-9]{5}$`)
	decimalPattern = regexp.MustCompile(`^-?[0-9]+([.,][0-9]+)?$`)
	wholePattern   = regexp.MustCompile(`^[0-9]{1,6}$`)
	// exponentPattern finds a number that a spreadsheet shortened, for example 6,28E+11.
	exponentPattern = regexp.MustCompile(`^[0-9]+([.,][0-9]+)?[eE][+-]?[0-9]+$`)
)

// kindOf and zoneOf read the Indonesian word of the screen, without regard to capitals.
func kindOf(text string) (string, bool) {
	kind, ok := map[string]string{
		"kantor": "office", "outlet": "store", "gudang": "warehouse", "pabrik": "factory", "lainnya": "other",
	}[strings.ToLower(text)]
	return kind, ok
}

func zoneOf(text string) (string, bool) {
	zone, ok := map[string]string{
		"wib": "Asia/Jakarta", "wita": "Asia/Makassar", "wit": "Asia/Jayapura",
	}[strings.ToLower(text)]
	return zone, ok
}

// readCells checks each cell on its own. The names of the region are resolved apart.
func (s *Service) readCells(row sheetRow) cellRow {
	var c cellRow
	cell := func(name string) string { return row.Cells[name] }
	if row.Wide {
		c.wrong("", "Baris ini punya lebih banyak sel daripada judul kolom.")
	}
	for _, column := range importColumns(false) {
		if column.Required && cell(column.Name) == "" {
			c.wrong(column.Name, requiredCell)
		}
	}
	c.input = LocationInput{Code: cell(colCode), Name: cell(colName), Address: cell(colAddress)}
	c.readChoices(cell(colKind), cell(colZone))
	c.readPostal(cell(colPostal))
	if phone := cell(colPhone); exponentPattern.MatchString(phone) {
		c.wrong(colPhone, "Format kolom Telepon sebagai teks, lalu isi nomornya lagi.")
	} else if phone != "" {
		c.input.Phone = &phone
	}
	c.readPoint(cell(colLatitude), cell(colLongitude), cell(colRadius))
	s.checkForm(&c)
	return c
}

func (c *cellRow) readChoices(kind, zone string) {
	if kind != "" {
		value, ok := kindOf(kind)
		if !ok {
			c.wrong(colKind, "Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya.")
		}
		c.input.Kind = value
	}
	if zone == "" {
		return
	}
	value, ok := zoneOf(zone)
	if !ok {
		c.wrong(colZone, "Isi WIB, WITA, atau WIT, atau kosongkan.")
		return
	}
	c.zone = &value
}

func (c *cellRow) readPostal(postal string) {
	switch {
	case postal == "":
	case !postalPattern.MatchString(postal):
		c.wrong(colPostal, "Kode Pos harus 5 angka.")
	default:
		c.input.PostalCode = &postal
	}
}

func (c *cellRow) readPoint(latitude, longitude, radius string) {
	decimal := func(column, text string) *float64 {
		if text == "" {
			return nil
		}
		value, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
		if err != nil || !decimalPattern.MatchString(text) {
			c.wrong(column, "Isi angka desimal, misalnya -7,792.")
			return nil
		}
		return &value
	}
	const both = "Isi Latitude dan Longitude keduanya, atau kosongkan keduanya."
	switch {
	case latitude == "" && longitude == "" && radius != "":
		c.wrong(colRadius, "Radius hanya diisi bersama Latitude dan Longitude.")
	case latitude == "" && longitude != "":
		c.wrong(colLatitude, both)
	case latitude != "" && longitude == "":
		c.wrong(colLongitude, both)
	}
	c.lat, c.lon = decimal(colLatitude, latitude), decimal(colLongitude, longitude)
	if c.lat == nil || c.lon == nil {
		c.lat, c.lon = nil, nil
	}
	if radius == "" {
		return
	}
	value, err := strconv.ParseInt(radius, 10, 32)
	if err != nil || !wholePattern.MatchString(radius) {
		c.wrong(colRadius, "Isi angka bulat dari 50 sampai 1000.")
		return
	}
	whole := int32(value)
	c.radius = &whole
}

// formColumns names the column of each field of the form.
func formColumns() map[string]string {
	return map[string]string{
		"code": colCode, "name": colName, "address": colAddress, "kind": colKind, "postal_code": colPostal,
		"phone": colPhone, "point.latitude": colLatitude, "point.longitude": colLongitude, "point.radius_m": colRadius,
	}
}

// checkForm applies the rules of the form to the cells that have a value; an empty required cell is named already.
func (s *Service) checkForm(c *cellRow) {
	value := map[string]any{"district_code": "-"}
	add := func(name, text string) {
		if text != "" {
			value[name] = text
		}
	}
	add("code", c.input.Code)
	add("name", c.input.Name)
	add("address", c.input.Address)
	add("kind", c.input.Kind)
	if c.input.PostalCode != nil {
		value["postal_code"] = *c.input.PostalCode
	}
	if c.input.Phone != nil {
		value["phone"] = *c.input.Phone
	}
	if c.lat != nil {
		radius := int32(defaultRadius)
		if c.radius != nil {
			radius = *c.radius
		}
		value["point"] = map[string]any{"latitude": *c.lat, "longitude": *c.lon, "radius_m": float64(radius)}
	}

	// The registry is made for each row: Huma keeps no state for a check, and the texts come after apierror.Install.
	registry := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	schema := registry.Schema(reflect.TypeFor[LocationInput](), false, "LocationInput")
	result := &huma.ValidateResult{}
	huma.Validate(registry, schema, huma.NewPathBuffer([]byte{}, 0), huma.ModeWriteToServer, value, result)
	input := c.input // Resolve trims and empties; a copy keeps the cells
	found := append(result.Errors, input.Resolve(nil, huma.NewPathBuffer([]byte{}, 0))...)

	pointWrong := false
	for _, err := range found {
		detail, ok := errors.AsType[*huma.ErrorDetail](err)
		if !ok {
			continue
		}
		column, known := formColumns()[detail.Location]
		// A missing field was named above, or is no field of the file.
		if !known || strings.HasSuffix(detail.Message, "wajib diisi") {
			continue
		}
		pointWrong = pointWrong || strings.HasPrefix(detail.Location, "point.")
		c.wrong(column, sentence(detail.Message))
	}
	if c.lat == nil || pointWrong {
		return
	}
	point, err := s.checkPoint(&LocationPoint{Latitude: *c.lat, Longitude: *c.lon, RadiusM: defaultRadius})
	if err != nil {
		c.wrong(colLatitude, "Koordinat ini di luar Indonesia.")
		return
	}
	c.lat, c.lon = &point.Latitude, &point.Longitude
}

// sentence writes a validation text of the form as a sentence.
func sentence(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[size:] + "."
}

// nameKeys returns the forms of a name to compare: without capitals, spaces, and signs; then also without a first word
// that only names the level.
func nameKeys(name string, leads ...string) []string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	keys := []string{strings.Join(words, "")}
	if len(words) > 1 && slices.Contains(leads, words[0]) {
		keys = append(keys, strings.Join(words[1:], ""))
	}
	return keys
}

// named returns the rows whose name has one of the keys, the full name first.
func named(rows []store.RegionsByPostalCodesRow, keys []string, name func(store.RegionsByPostalCodesRow) string) []store.RegionsByPostalCodesRow {
	for _, key := range keys {
		var found []store.RegionsByPostalCodesRow
		for _, row := range rows {
			if nameKeys(name(row))[0] == key {
				found = append(found, row)
			}
		}
		if len(found) > 0 {
			return found
		}
	}
	return nil
}

// resolveRegion finds the district by the postal code and its name, and the village by its name (BR22).
func (c *cellRow) resolveRegion(district, village string, regions []store.RegionsByPostalCodesRow) {
	if c.input.PostalCode == nil {
		return
	}
	var codes []string
	for _, row := range regions {
		if row.PostalCode == *c.input.PostalCode && !slices.Contains(codes, row.DistrictCode) {
			codes = append(codes, row.DistrictCode)
		}
	}
	if len(codes) == 0 {
		c.wrong(colPostal, "Kode Pos tidak dikenal.")
		return
	}
	if district == "" {
		return
	}
	candidates := slices.DeleteFunc(slices.Clone(regions), func(row store.RegionsByPostalCodesRow) bool {
		return !slices.Contains(codes, row.DistrictCode)
	})
	found := named(candidates, nameKeys(district, "kecamatan", "kec"),
		func(row store.RegionsByPostalCodesRow) string { return row.DistrictName })
	if len(found) == 0 || found[0].DistrictCode != found[len(found)-1].DistrictCode {
		var names []string
		for _, row := range candidates {
			if !slices.Contains(names, row.DistrictName) && len(names) < 5 {
				names = append(names, row.DistrictName)
			}
		}
		c.wrong(colDistrict, "Kecamatan tidak sesuai dengan Kode Pos. Untuk Kode Pos ini: "+strings.Join(names, ", ")+".")
		return
	}
	c.district, c.provinceZone = found[0].DistrictCode, found[0].TimeZone
	if village != "" {
		c.resolveVillage(village, candidates)
	}
}

// resolveVillage takes the village of the district by its name. Of two with one name, the postal code decides.
func (c *cellRow) resolveVillage(village string, candidates []store.RegionsByPostalCodesRow) {
	inDistrict := slices.DeleteFunc(slices.Clone(candidates), func(row store.RegionsByPostalCodesRow) bool {
		return row.DistrictCode != c.district
	})
	found := named(inDistrict, nameKeys(village, "kelurahan", "desa", "kel", "ds"),
		func(row store.RegionsByPostalCodesRow) string { return row.VillageName })
	if len(found) > 1 {
		found = slices.DeleteFunc(found, func(row store.RegionsByPostalCodesRow) bool { return row.PostalCode != *c.input.PostalCode })
		if len(found) != 1 {
			c.wrong(colVillage, "Nama ini dipakai beberapa kelurahan. Kosongkan Kelurahan.")
			return
		}
	}
	if len(found) == 0 {
		c.wrong(colVillage, "Kelurahan tidak ada di kecamatan ini.")
		return
	}
	c.village = &found[0].VillageCode
}
