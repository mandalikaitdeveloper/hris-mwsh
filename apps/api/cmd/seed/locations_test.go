package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/testkit"
)

const seedLocationCount = 5

func textRows(t *testing.T, kit *testkit.DB, sql string, args ...any) []string {
	t.Helper()
	rows, err := kit.Owner.Query(t.Context(), sql, args...)
	require.NoError(t, err)
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	return got
}

// N8: each active Company has Locations in more than one zone, and together they show each state of a row.
func TestTheSeedMakesTheInventedLocations(t *testing.T) {
	kit := testkit.NewDB(t)

	mustSeed(t, kit)

	require.Equal(t, []string{
		"DUA|DPS-01|office|51.03.01.1002|80361|Asia/Makassar|point|active",
		"DUA|YOG-01|store|34.71.05.1001|55271|Asia/Jakarta|no point|active",
		"SATU|JKT-01|store|31.71.01.1001|10110|Asia/Jakarta|point|active",
		"SATU|JYP-01|factory|91.03.01.1001|99352|Asia/Jayapura|point|inactive",
		"SATU|MKS-01|warehouse|73.71.09.1001|90232|Asia/Makassar|no point|active",
	}, textRows(t, kit, `
		SELECT concat_ws('|', c.code, l.code, l.kind, l.village_code, l.postal_code, l.time_zone,
			CASE WHEN num_nonnulls(l.latitude, l.longitude, l.radius_m) = 3 THEN 'point' ELSE 'no point' END, l.status)
		FROM locations l JOIN companies c ON c.id = l.company_id ORDER BY c.code, l.code`))

	// Each zone and postal code is the one of the region (location BR7, BR18).
	require.Equal(t, seedLocationCount, kit.Count(t, `
		SELECT count(*) FROM locations l
			JOIN villages v ON v.code = l.village_code AND v.district_code = l.district_code AND v.postal_code = l.postal_code
			JOIN districts d ON d.code = l.district_code
			JOIN regencies r ON r.code = d.regency_code
			JOIN provinces p ON p.code = r.province_code AND p.time_zone = l.time_zone`))
	require.Equal(t, seedLocationCount, kit.Count(t, `SELECT count(*) FROM locations WHERE phone IS NOT NULL`))

	// Each point lies in the zone of its district (location BR9).
	finder, err := geozone.NewFinder()
	require.NoError(t, err)
	rows, err := kit.Owner.Query(t.Context(),
		`SELECT latitude, longitude, time_zone, code FROM locations WHERE latitude IS NOT NULL`)
	require.NoError(t, err)
	var latitude, longitude float64
	var zone, code string
	_, err = pgx.ForEachRow(rows, []any{&latitude, &longitude, &zone, &code}, func() error {
		found, inside := finder.Zone(latitude, longitude)
		require.True(t, inside, code)
		require.Equal(t, zone, string(found), code)
		return nil
	})
	require.NoError(t, err)

	// One entry for each Location, with the id only (S02, S28).
	require.Equal(t, textRows(t, kit, `SELECT id::text FROM locations ORDER BY 1`), textRows(t, kit, `
		SELECT entity_id::text FROM audit_logs
		WHERE action = 'location.seeded' AND company_id IS NULL AND changed = '{}' AND details = '{}' ORDER BY 1`))
}

// A person changes the seed Locations while they try the screens. The next run leaves each one as it is.
func TestASecondRunKeepsChangedAndDeletedLocations(t *testing.T) {
	kit := testkit.NewDB(t)
	mustSeed(t, kit)
	execute(t, kit, `UPDATE locations SET name = 'Nama lain', version = version + 1 WHERE code = 'JKT-01'`)
	// Every Location of PT Contoh Dua goes, so a check for each Company would make them again.
	execute(t, kit, `DELETE FROM locations WHERE company_id = $1`, companyDua.id)
	before := snapshot(t, kit)

	mustSeed(t, kit)
	mustSeed(t, kit, "-reset-access")

	after := snapshot(t, kit)
	require.Equal(t, before["locations"], after["locations"])
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location.seeded' AND entity_id IN
		(SELECT id FROM locations WHERE code = 'JKT-01')`))
	require.Equal(t, seedLocationCount, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location.seeded'`))
}

// A database that an older seed filled has the Companies and the people, and no Location.
func TestTheSeedAddsLocationsToADatabaseOfAnOlderSeed(t *testing.T) {
	kit := testkit.NewDB(t)
	mustSeed(t, kit)
	want := textRows(t, kit, `SELECT concat_ws('|', id, company_id, code, name, status) FROM locations ORDER BY 1`)
	execute(t, kit, `DELETE FROM locations`)
	old := snapshot(t, kit)

	mustSeed(t, kit)

	require.Len(t, want, seedLocationCount)
	require.Equal(t, want, textRows(t, kit,
		`SELECT concat_ws('|', id, company_id, code, name, status) FROM locations ORDER BY 1`))
	now := snapshot(t, kit)
	for _, table := range tables {
		if table != "locations" && table != "audit_logs" {
			require.Equal(t, old[table], now[table], table)
		}
	}
	require.Equal(t, 2*seedLocationCount, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location.seeded'`))

	mustSeed(t, kit)
	require.Equal(t, now, snapshot(t, kit))
}
