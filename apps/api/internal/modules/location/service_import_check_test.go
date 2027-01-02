package location

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geozone"
)

// The two districts of the tests: Gedongtengen with the code 55271, and Kuta with 80361.
func testRegions() []store.RegionsByPostalCodesRow {
	row := func(zone, district, districtName, village, villageName, postal string) store.RegionsByPostalCodesRow {
		return store.RegionsByPostalCodesRow{
			TimeZone: zone, DistrictCode: district, DistrictName: districtName, VillageCode: village,
			VillageName: villageName, PostalCode: postal,
		}
	}
	return []store.RegionsByPostalCodesRow{
		row("Asia/Jakarta", "34.71.04", "Gedongtengen", "34.71.04.1001", "Sosromenduran", "55271"),
		row("Asia/Jakarta", "34.71.04", "Gedongtengen", "34.71.04.1002", "Pringgokusuman", "55272"),
		row("Asia/Makassar", "51.03.01", "Kuta", "51.03.01.1001", "Kuta", "80361"),
		row("Asia/Makassar", "51.03.01", "Kuta", "51.03.01.1002", "Legian", "80361"),
	}
}

func checkService(t *testing.T) *Service {
	t.Helper()
	apierror.Install() // the Indonesian texts of the form rules
	zones, err := geozone.NewFinder()
	require.NoError(t, err)
	return &Service{zones: zones}
}

// goodCells is a new Location in Gedongtengen without the optional cells.
func goodCells() map[string]string {
	return map[string]string{
		colCode: "JKT-01", colName: "Kantor Satu", colAddress: "Jalan Contoh 1", colKind: "Kantor",
		colPostal: "55271", colDistrict: "Gedongtengen",
	}
}

func cellsWith(changes map[string]string) map[string]string {
	out := goodCells()
	for name, value := range changes {
		out[name] = value
	}
	return out
}

// newKeys gives each row its own keys, as the database would without a stored Location.
func newKeys(rows []sheetRow) []importKey {
	keys := make([]importKey, len(rows))
	for i, row := range rows {
		keys[i] = importKey{CodeKey: strings.ToUpper(row.Cells[colCode]), NameKey: strings.ToLower(row.Cells[colName])}
	}
	return keys
}

func judgeOne(t *testing.T, cells map[string]string) checkedRow {
	t.Helper()
	rows := []sheetRow{{Line: 2, Cells: cells}}
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), keys: newKeys(rows)})
	require.Len(t, sheet.Rows, 1)
	return sheet.Rows[0]
}

func TestAFullRowGivesItsCheckedValues(t *testing.T) {
	row := judgeOne(t, cellsWith(map[string]string{
		colKind: "OUTLET", colDistrict: "Kec. Gedong Tengen", colVillage: "Kel. Sosromenduran", colZone: "wit",
		colPhone: "0274 12345", colLatitude: "-7,792123456", colLongitude: "110.365", colRadius: "250",
	}))

	require.Empty(t, row.Reasons)
	require.NotNil(t, row.Values)
	require.Equal(t, "store", row.Values.Kind)
	require.Equal(t, "34.71.04", row.Values.DistrictCode)
	require.Equal(t, "34.71.04.1001", *row.Values.VillageCode)
	require.Equal(t, "55271", *row.Values.PostalCode)
	require.Equal(t, "Asia/Jayapura", *row.Values.TimeZone)
	require.Equal(t, "0274 12345", *row.Values.Phone)
	require.Equal(t, &LocationPoint{Latitude: -7.792123, Longitude: 110.365, RadiusM: 250}, row.Values.Point)
}

// BR8, BR18: an empty zone of a new row is the one of the province; a point gets 100 m.
func TestEmptyOptionalCellsOfANewRowTakeTheirDefaults(t *testing.T) {
	row := judgeOne(t, cellsWith(map[string]string{colLatitude: "-7.79", colLongitude: "110.36"}))

	require.Empty(t, row.Reasons)
	require.Equal(t, "Asia/Jakarta", *row.Values.TimeZone)
	require.Equal(t, int32(100), row.Values.Point.RadiusM)
	require.Nil(t, row.Values.VillageCode)
	require.Nil(t, row.Values.Phone)
}

// api.md → Columns, and the rules of the form.
func TestEachWrongCellNamesItsColumn(t *testing.T) {
	long := strings.Repeat("a", 201)
	for _, one := range []struct {
		name    string
		changes map[string]string
		column  string
		message string
	}{
		{"empty code", map[string]string{colCode: ""}, colCode, "Wajib diisi."},
		{"long code", map[string]string{colCode: strings.Repeat("a", 21)}, colCode, "Maksimal 20 karakter."},
		{"long name", map[string]string{colName: long}, colName, "Maksimal 200 karakter."},
		{"long address", map[string]string{colAddress: strings.Repeat("a", 501)}, colAddress, "Maksimal 500 karakter."},
		{"tab in name", map[string]string{colName: "a\tb"}, colName, "Berisi karakter yang tidak dapat disimpan."},
		{"unknown kind", map[string]string{colKind: "Kebun"}, colKind, "Pilih Kantor, Outlet, Gudang, Pabrik, atau Lainnya."},
		{"short postal code", map[string]string{colPostal: "5527"}, colPostal, "Kode Pos harus 5 angka."},
		{"unknown postal code", map[string]string{colPostal: "99999"}, colPostal, "Kode pos tidak ditemukan."},
		{"unknown village", map[string]string{colVillage: "Legian"}, colVillage, "Kelurahan tidak ditemukan di kecamatan ini."},
		{"unknown zone", map[string]string{colZone: "WIBB"}, colZone, "Isi WIB, WITA, atau WIT, atau kosongkan."},
		{"long phone", map[string]string{colPhone: strings.Repeat("1", 31)}, colPhone, "Maksimal 30 karakter."},
		{"phone as a number", map[string]string{colPhone: "6,28E+11"}, colPhone, "Format kolom Telepon sebagai teks, lalu isi nomornya lagi."},
		{"latitude alone", map[string]string{colLatitude: "-7.7"}, colLongitude, "Isi Latitude dan Longitude keduanya, atau kosongkan keduanya."},
		{"longitude alone", map[string]string{colLongitude: "110"}, colLatitude, "Isi Latitude dan Longitude keduanya, atau kosongkan keduanya."},
		{"radius without point", map[string]string{colRadius: "100"}, colRadius, "Radius hanya boleh diisi bersama koordinat."},
		{"latitude not a number", map[string]string{colLatitude: "x", colLongitude: "110"}, colLatitude, "Isi angka desimal, misalnya -7,792."},
		{"longitude with an exponent", map[string]string{colLatitude: "-7", colLongitude: "1e2"}, colLongitude, "Isi angka desimal, misalnya -7,792."},
		{"outside Indonesia", map[string]string{colLatitude: "1.35", colLongitude: "103.82"}, colLatitude, "Koordinat ini di luar Indonesia."},
		{"small radius", map[string]string{colLatitude: "-7.79", colLongitude: "110.36", colRadius: "49"}, colRadius, "Minimal 50."},
		{"radius not whole", map[string]string{colLatitude: "-7.79", colLongitude: "110.36", colRadius: "1,5"}, colRadius, "Isi angka bulat dari 50 sampai 1000."},
	} {
		t.Run(one.name, func(t *testing.T) {
			row := judgeOne(t, cellsWith(one.changes))
			require.Equal(t, []rowReason{{Column: one.column, Message: one.message}}, row.Reasons)
			require.Nil(t, row.Values)
		})
	}
}

// AC24: the postal code and the district name name the region together; the reason names the districts of the code.
func TestTheDistrictMustBelongToThePostalCode(t *testing.T) {
	row := judgeOne(t, cellsWith(map[string]string{colDistrict: "Kuta"}))

	require.Equal(t, []rowReason{{Column: colDistrict, Message: "Kecamatan tidak cocok dengan kode pos. Kecamatan untuk 55271: Gedongtengen."}}, row.Reasons)
}

// A village with another postal code still belongs to the district.
func TestTheVillageMayHaveAnotherPostalCodeOfTheDistrict(t *testing.T) {
	row := judgeOne(t, cellsWith(map[string]string{colVillage: "Desa Pringgokusuman"}))

	require.Empty(t, row.Reasons)
	require.Equal(t, "34.71.04.1002", *row.Values.VillageCode)
}

// data finding: a district can have two villages with one name.
func TestAVillageNameTwiceNeedsThePostalCodeToDecide(t *testing.T) {
	regions := append(testRegions(), store.RegionsByPostalCodesRow{
		TimeZone: "Asia/Jakarta", DistrictCode: "34.71.04", DistrictName: "Gedongtengen", VillageCode: "34.71.04.1003",
		VillageName: "Sosromenduran", PostalCode: "55272",
	})
	s := checkService(t)
	judge := func(postal string) checkedRow {
		rows := []sheetRow{{Line: 2, Cells: cellsWith(map[string]string{colVillage: "Sosromenduran", colPostal: postal})}}
		return s.judgeRows(rows, checkData{regions: regions, keys: newKeys(rows)}).Rows[0]
	}
	require.Equal(t, "34.71.04.1001", *judge("55271").Values.VillageCode)
	require.Equal(t, "34.71.04.1003", *judge("55272").Values.VillageCode)

	regions = append(regions, store.RegionsByPostalCodesRow{
		TimeZone: "Asia/Jakarta", DistrictCode: "34.71.04", DistrictName: "Gedongtengen", VillageCode: "34.71.04.1004",
		VillageName: "Sosromenduran", PostalCode: "55271",
	})
	require.Equal(t, []rowReason{{Column: colVillage, Message: "Ada lebih dari satu kelurahan dengan nama ini. Kosongkan kolom Kelurahan."}}, judge("55271").Reasons)
}

func TestAWiderRowIsWrong(t *testing.T) {
	rows := []sheetRow{{Line: 2, Cells: goodCells(), Wide: true}}
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), keys: newKeys(rows)})

	require.Equal(t, []rowReason{{Message: "Baris ini punya lebih banyak sel daripada judul kolom."}}, sheet.Rows[0].Reasons)
	require.Equal(t, 1, sheet.Wrong)
}

// The first row wins; each later one names it (the constraints compare capitals as one).
func TestALaterDuplicateOfCodeOrNameIsWrong(t *testing.T) {
	rows := []sheetRow{
		{Line: 2, Cells: goodCells()},
		{Line: 3, Cells: cellsWith(map[string]string{colCode: "jkt-01", colName: "Lain"})},
		{Line: 5, Cells: cellsWith(map[string]string{colCode: "X", colName: "KANTOR SATU"})},
	}
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), keys: newKeys(rows)})

	require.Empty(t, sheet.Rows[0].Reasons)
	require.Equal(t, []rowReason{{Column: colCode, Message: "Kode ini sudah ada di baris 2."}}, sheet.Rows[1].Reasons)
	require.Equal(t, []rowReason{{Column: colName, Message: "Nama ini sudah ada di baris 2."}}, sheet.Rows[2].Reasons)
	require.Equal(t, []int{1, 0, 2, 0}, []int{sheet.New, sheet.Existing, sheet.Wrong, sheet.WrongOnUpdate})
}

// AC27: 498 stored and 5 new rows leave room for 2.
func TestTheLimitOfTheCompanyMakesTheRowsAboveItWrong(t *testing.T) {
	var rows []sheetRow
	for i := range 5 {
		code := string(rune('A' + i))
		rows = append(rows, sheetRow{Line: i + 2, Cells: cellsWith(map[string]string{colCode: code, colName: code})})
	}
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), keys: newKeys(rows), count: 498})

	require.Equal(t, []int{2, 0, 3, 0}, []int{sheet.New, sheet.Existing, sheet.Wrong, sheet.WrongOnUpdate})
	require.Equal(t, []rowReason{{Message: "Jumlah Lokasi sudah mencapai batas 500."}}, sheet.Rows[2].Reasons)
}

func storedLocation(id uuid.UUID, status string) store.GetLocationRow {
	village, phone, latitude, longitude, radius := "34.71.04.1001", "0274-1", -7.79, 110.36, int32(300)
	postal := "55271"
	return store.GetLocationRow{
		ID: id, Code: "JKT-01", Name: "Nama Lama", Kind: "office", Address: "Jalan Contoh 1", DistrictCode: "34.71.04",
		VillageCode: &village, PostalCode: &postal, Phone: &phone, Latitude: &latitude, Longitude: &longitude,
		RadiusM: &radius, TimeZone: "Asia/Makassar", Status: status, Version: 3,
	}
}

func judgeStored(t *testing.T, location store.GetLocationRow, nameID *uuid.UUID, cells map[string]string) checkedSheet {
	t.Helper()
	rows := []sheetRow{{Line: 2, Cells: cells}}
	keys := newKeys(rows)
	keys[0].CodeID, keys[0].NameID = &location.ID, nameID
	return checkService(t).judgeRows(rows, checkData{
		regions: testRegions(), keys: keys, count: 500,
		stored: map[uuid.UUID]store.GetLocationRow{location.ID: location},
	})
}

// BR24, AC25: an update keeps the stored value of an empty optional cell.
func TestAnExistingRowKeepsItsStoredOptionalValues(t *testing.T) {
	location := storedLocation(uuid.NewV7(), statusActive)
	sheet := judgeStored(t, location, nil, cellsWith(map[string]string{colCode: "jkt-01", colName: "Nama Baru"}))

	row := sheet.Rows[0]
	require.Empty(t, row.Reasons)
	require.Equal(t, []int{0, 1, 0, 0}, []int{sheet.New, sheet.Existing, sheet.Wrong, sheet.WrongOnUpdate}, "a full Company takes an update")
	require.Equal(t, "JKT-01", row.Values.Code, "the code is the key, so it stays")
	require.Equal(t, "34.71.04.1001", *row.Values.VillageCode)
	require.Equal(t, "0274-1", *row.Values.Phone)
	require.Equal(t, &LocationPoint{Latitude: -7.79, Longitude: 110.36, RadiusM: 300}, row.Values.Point)
	require.Equal(t, "Asia/Makassar", *row.Values.TimeZone)
	require.Equal(t, []string{"name"}, row.Changed)
}

// BR24: another district drops the village and the zone of the old one; a new point keeps the stored radius.
func TestAnotherDistrictDropsTheVillageAndTheZone(t *testing.T) {
	location := storedLocation(uuid.NewV7(), statusActive)
	sheet := judgeStored(t, location, nil, cellsWith(map[string]string{
		colPostal: "80361", colDistrict: "Kuta", colLatitude: "-8.72", colLongitude: "115.17",
	}))

	row := sheet.Rows[0]
	require.Empty(t, row.Reasons)
	require.Nil(t, row.Values.VillageCode)
	require.Equal(t, "Asia/Makassar", *row.Values.TimeZone)
	require.Equal(t, int32(300), row.Values.Point.RadiusM)
}

// BR26: a reason of the stored Location of the same code blocks "update" only.
func TestAReasonOfTheStoredLocationBlocksAnUpdateOnly(t *testing.T) {
	location := storedLocation(uuid.NewV7(), statusInactive)
	other := uuid.NewV7()
	sheet := judgeStored(t, location, &other, goodCells())

	require.Equal(t, []rowReason{
		{Column: colCode, Message: "Lokasi ini nonaktif. Aktifkan dahulu.", UpdateOnly: true},
		{Column: colName, Message: "Nama ini sudah dipakai Lokasi lain.", UpdateOnly: true},
	}, sheet.Rows[0].Reasons)
	require.Equal(t, []int{0, 1, 0, 1}, []int{sheet.New, sheet.Existing, sheet.Wrong, sheet.WrongOnUpdate})
}

// A row that is wrong for each choice counts once, also when its stored Location adds an update_only reason.
func TestAWrongRowIsNotAlsoWrongOnUpdate(t *testing.T) {
	sheet := judgeStored(t, storedLocation(uuid.NewV7(), statusInactive), nil, cellsWith(map[string]string{colKind: "x"}))

	require.Equal(t, []int{0, 0, 1, 0}, []int{sheet.New, sheet.Existing, sheet.Wrong, sheet.WrongOnUpdate})
}

func TestANewRowCannotTakeAStoredName(t *testing.T) {
	rows := []sheetRow{{Line: 2, Cells: goodCells()}}
	keys, other := newKeys(rows), uuid.NewV7()
	keys[0].NameID = &other
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), keys: keys})

	require.Equal(t, []rowReason{{Column: colName, Message: "Nama ini sudah dipakai Lokasi lain."}}, sheet.Rows[0].Reasons)
	require.Equal(t, 1, sheet.Wrong)
}

// Rows without a known Company have no stored Location, no duplicate, and no limit.
func TestRowsWithoutACompanyCheckTheirCellsOnly(t *testing.T) {
	rows := []sheetRow{{Line: 2, Cells: goodCells()}, {Line: 3, Cells: cellsWith(map[string]string{colKind: "x"})}}
	sheet := checkService(t).judgeRows(rows, checkData{regions: testRegions(), count: 500})

	require.Empty(t, sheet.Rows[0].Reasons)
	require.Len(t, sheet.Rows[1].Reasons, 1)
}

func TestTheStoredRowsKeepTheirMeaning(t *testing.T) {
	long := strings.Repeat("é", maxStoredCell+1)
	rows := []storedRow{{
		sheetRow: sheetRow{Line: 4, Cells: map[string]string{colName: long}, Wide: true}.cut(),
		Reasons:  []rowReason{{Column: colName, Message: "x", UpdateOnly: true}},
	}}
	raw, err := encodeRows(rows)
	require.NoError(t, err)
	found, err := decodeRows(raw)
	require.NoError(t, err)
	require.Equal(t, rows, found)
	require.Len(t, []rune(found[0].Cells[colName]), maxStoredCell)

	_, err = decodeRows([]byte(`{"v":99,"rows":[]}`))
	require.Error(t, err)
}
