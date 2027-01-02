package migrations_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
	"hris/api/migrations"
)

// The SHA-256 of regions.tsv, the text of both source lists (docs/modules/location/data.md → Regions below the province).
const regionsHash = "454f4bbb9cee03e7fbc12e75958076b5273cafa41385518162bf4ec871dd9c00"

func regionsFile(t *testing.T) []byte {
	t.Helper()
	content, err := fs.ReadFile(migrations.Files, "regions.tsv")
	require.NoError(t, err)
	return content
}

func TestTheRegionFileIsTheOneOfTheSources(t *testing.T) {
	sum := sha256.Sum256(regionsFile(t))

	require.Equal(t, regionsHash, hex.EncodeToString(sum[:]))
}

// BR7: the database holds each row of the file, and nothing else.
func TestTheRegionsAreTheRowsOfTheFile(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Equal(t, 514, kit.Count(t, `SELECT count(*) FROM regencies`))
	require.Equal(t, 7285, kit.Count(t, `SELECT count(*) FROM districts`))
	require.Equal(t, 83762, kit.Count(t, `SELECT count(*) FROM villages`))
	want := strings.Split(strings.TrimSuffix(string(regionsFile(t)), "\n"), "\n")
	got := names(t, kit, `
		SELECT code || E'\t' || name || E'\t' FROM regencies
		UNION ALL SELECT code || E'\t' || name || E'\t' FROM districts
		UNION ALL SELECT code || E'\t' || name || E'\t' || postal_code FROM villages`)
	slices.Sort(want)
	slices.Sort(got)
	require.True(t, slices.Equal(want, got), "the rows differ from the file")
}

// BR19: the search holds the own name, the names above it, and the postal code.
func TestTheSearchHoldsTheNamesAboveAndThePostalCode(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Zero(t, kit.Count(t, `
		SELECT count(*) FROM districts d JOIN regencies r ON r.code = d.regency_code
		JOIN provinces p ON p.code = r.province_code
		WHERE d.search <> to_tsvector('simple', concat_ws(' ', d.name, r.name, p.name))`))
	require.Zero(t, kit.Count(t, `
		SELECT count(*) FROM villages v JOIN districts d ON d.code = v.district_code
		JOIN regencies r ON r.code = d.regency_code JOIN provinces p ON p.code = r.province_code
		WHERE v.search <> to_tsvector('simple', concat_ws(' ', v.name, d.name, r.name, p.name, v.postal_code))`))
}

// BR17, BR18, BR19, AC18, AC19, AC20
func TestTheRowsOfTheExamples(t *testing.T) {
	kit := testkit.NewDB(t)
	const search = ` WHERE search @@ to_tsquery('simple', $1)`

	require.Equal(t, []string{"34.71.05.1001 34.71.05 Sosromenduran 55271"}, names(t, kit, `
		SELECT concat_ws(' ', code, district_code, name, postal_code) FROM villages WHERE code = '34.71.05.1001'`))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM villages`+search+` AND name = 'Sosromenduran'`, "55271:*"))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM districts`+search+` AND code = '34.71.05'`, "gedongtengen:*"))
	require.Positive(t, kit.Count(t, `SELECT count(*) FROM villages`+search, "sukamaju:* & bandung:*"))
}

// The code of each level starts with the code of its parent, and has the form of its level.
func TestTheChecksOfTheRegions(t *testing.T) {
	kit := testkit.NewDB(t)
	const regency = `INSERT INTO regencies (code, province_code, name) VALUES ($1, $2, $3)`
	const district = `INSERT INTO districts (code, regency_code, name, search) VALUES ($1, $2, $3, ''::tsvector)`
	const village = `INSERT INTO villages (code, district_code, name, postal_code, search)
		VALUES ($1, $2, $3, $4, ''::tsvector)`
	refused := []struct {
		name, constraint, statement string
		args                        []any
	}{
		{"regency code form", "regencies_code_ck", regency, []any{"31.7", "31", "Contoh"}},
		{"regency of another province", "regencies_province_code_ck", regency, []any{"32.99", "31", "Contoh"}},
		{"regency of no province", "regencies_province_code_fk", regency, []any{"99.99", "99", "Contoh"}},
		{"regency without name", "regencies_name_ck", regency, []any{"31.99", "31", ""}},
		{"district code form", "districts_code_ck", district, []any{"31.71.1", "31.71", "Contoh"}},
		{"district of another regency", "districts_regency_code_ck", district, []any{"31.72.99", "31.71", "Contoh"}},
		{"district of no regency", "districts_regency_code_fk", district, []any{"31.99.99", "31.99", "Contoh"}},
		{"district without name", "districts_name_ck", district, []any{"31.71.99", "31.71", ""}},
		{"village code form", "villages_code_ck", village, []any{"31.71.01.99", "31.71.01", "Contoh", "10110"}},
		{"village of another district", "villages_district_code_ck", village, []any{"31.71.02.9999", "31.71.01", "Contoh", "10110"}},
		{"village of no district", "villages_district_code_fk", village, []any{"31.71.99.9999", "31.71.99", "Contoh", "10110"}},
		{"village without name", "villages_name_ck", village, []any{"31.71.01.9999", "31.71.01", "", "10110"}},
		{"short postal code", "villages_postal_code_ck", village, []any{"31.71.01.9999", "31.71.01", "Contoh", "1011"}},
		{"letters as postal code", "villages_postal_code_ck", village, []any{"31.71.01.9999", "31.71.01", "Contoh", "1011a"}},
		{"taken village code", "villages_pkey", village, []any{"31.71.01.1001", "31.71.01", "Contoh", "10110"}},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			requireViolation(t, run(t, kit, tc.statement, tc.args...), tc.constraint)
		})
	}
}

// BR7, AC8: the rows of docs/modules/location/data.md → Provinces, by zone.
func TestTheProvincesAndTheirZones(t *testing.T) {
	kit := testkit.NewDB(t)
	byZone := map[string][]string{
		"Asia/Jakarta": {
			"11 Aceh", "12 Sumatera Utara", "13 Sumatera Barat", "14 Riau", "15 Jambi", "16 Sumatera Selatan",
			"17 Bengkulu", "18 Lampung", "19 Kepulauan Bangka Belitung", "21 Kepulauan Riau", "31 DKI Jakarta",
			"32 Jawa Barat", "33 Jawa Tengah", "34 DI Yogyakarta", "35 Jawa Timur", "36 Banten",
			"61 Kalimantan Barat", "62 Kalimantan Tengah",
		},
		"Asia/Makassar": {
			"51 Bali", "52 Nusa Tenggara Barat", "53 Nusa Tenggara Timur", "63 Kalimantan Selatan",
			"64 Kalimantan Timur", "65 Kalimantan Utara", "71 Sulawesi Utara", "72 Sulawesi Tengah",
			"73 Sulawesi Selatan", "74 Sulawesi Tenggara", "75 Gorontalo", "76 Sulawesi Barat",
		},
		"Asia/Jayapura": {
			"81 Maluku", "82 Maluku Utara", "91 Papua", "92 Papua Barat", "93 Papua Selatan", "94 Papua Tengah",
			"95 Papua Pegunungan", "96 Papua Barat Daya",
		},
	}
	var want []string
	for zone, provinces := range byZone {
		for _, province := range provinces {
			want = append(want, province+" "+zone)
		}
	}
	slices.Sort(want)

	require.Len(t, want, 38)
	require.Equal(t, want, names(t, kit, `SELECT code || ' ' || name || ' ' || time_zone FROM provinces ORDER BY code`))
}

func TestTheChecksOfAProvince(t *testing.T) {
	kit := testkit.NewDB(t)
	const insert = `INSERT INTO provinces (code, name, time_zone) VALUES ($1, $2, $3)`
	refused := []struct {
		name, constraint, code, province, zone string
	}{
		{"taken code", "provinces_pkey", "31", "Contoh", "Asia/Jakarta"},
		{"taken name", "provinces_name_uq", "99", "Bali", "Asia/Jakarta"},
		{"short code", "provinces_code_ck", "9", "Contoh", "Asia/Jakarta"},
		{"long code", "provinces_code_ck", "999", "Contoh", "Asia/Jakarta"},
		{"letters as code", "provinces_code_ck", "AB", "Contoh", "Asia/Jakarta"},
		{"empty name", "provinces_name_ck", "99", "", "Asia/Jakarta"},
		{"long name", "provinces_name_ck", "99", text(101), "Asia/Jakarta"},
		{"unknown zone", "provinces_time_zone_ck", "99", "Contoh", "Asia/Pontianak"},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			requireViolation(t, run(t, kit, insert, tc.code, tc.province, tc.zone), tc.constraint)
		})
	}
}
