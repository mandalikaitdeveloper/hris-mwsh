package migrations_test

import (
	"context"
	"math"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// location holds the columns of a row that a test changes.
type location struct {
	code, name, address, kind, zone, status string
	district, village, postal, phone        any
	latitude, longitude, radius             any
}

// validLocation has no phone and no point; each call gives another code and name.
func validLocation() location {
	unique := uuid.New().String()[:18]
	return location{code: unique, name: "Toko " + unique, address: "Jalan Contoh 1", kind: "store", zone: "Asia/Jakarta", status: "active", district: "31.71.01"}
}

func addLocation(t *testing.T, kit *testkit.DB, company uuid.UUID, l location) error {
	t.Helper()
	return run(t, kit, `INSERT INTO locations
		(id, company_id, code, name, address, kind, district_code, village_code, postal_code, phone, latitude, longitude,
		radius_m, time_zone, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		uuid.NewV7(), company, l.code, l.name, l.address, l.kind, l.district, l.village, l.postal, l.phone, l.latitude, l.longitude, l.radius,
		l.zone, l.status)
}

func TestTheCodeAndTheNameOfALocationAreUniqueInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	first := validLocation()
	first.code, first.name = "JKT-01", "Toko Contoh"
	require.NoError(t, addLocation(t, kit, ptA, first))

	// BR2, AC2
	code := validLocation()
	code.code = "jkt-01"
	requireViolation(t, addLocation(t, kit, ptA, code), "locations_company_id_code_uq")
	// BR3
	name := validLocation()
	name.name = "TOKO CONTOH"
	requireViolation(t, addLocation(t, kit, ptA, name), "locations_company_id_name_uq")
	// BR1
	require.NoError(t, addLocation(t, kit, ptB, first))

	requireViolation(t, addLocation(t, kit, uuid.NewV7(), validLocation()), "locations_company_id_fk")
}

func TestTheChecksOfALocation(t *testing.T) {
	kit := testkit.NewDB(t)
	company := newCompany(t, kit, "PTA")
	point := func(latitude, longitude, radius any) func(*location) {
		return func(l *location) { l.latitude, l.longitude, l.radius = latitude, longitude, radius }
	}

	accepted := map[string]func(*location){
		"no point":          func(*location) {},
		"shortest texts":    func(l *location) { l.code, l.name, l.address = "a", "a", "a" },
		"longest texts":     func(l *location) { l.code, l.name, l.address = text(20), text(200), text(500) },
		"lowest point":      point(-90.0, -180.0, 50),
		"highest point":     point(90.0, 180.0, 1000),
		"a radius between":  point(-6.2, 106.8, 250),
		"kind office":       func(l *location) { l.kind = "office" },
		"kind warehouse":    func(l *location) { l.kind = "warehouse" },
		"kind factory":      func(l *location) { l.kind = "factory" },
		"kind other":        func(l *location) { l.kind = "other" },
		"zone WITA":         func(l *location) { l.zone = "Asia/Makassar" },
		"zone WIT":          func(l *location) { l.zone = "Asia/Jayapura" },
		"an inactive place": func(l *location) { l.status = "inactive" },
		"shortest phone":    func(l *location) { l.phone = "1" },
		"longest phone":     func(l *location) { l.phone = text(30) },
		"a village":         func(l *location) { l.village = "31.71.01.1001" },
		"a postal code":     func(l *location) { l.postal = "55166" },
	}
	for name, change := range accepted {
		t.Run(name, func(t *testing.T) {
			l := validLocation()
			change(&l)
			require.NoError(t, addLocation(t, kit, company, l))
		})
	}

	refused := []struct {
		name, constraint string
		change           func(*location)
	}{
		{"empty code", "locations_code_ck", func(l *location) { l.code = "" }},
		{"long code", "locations_code_ck", func(l *location) { l.code = text(21) }},
		{"empty name", "locations_name_ck", func(l *location) { l.name = "" }},
		{"long name", "locations_name_ck", func(l *location) { l.name = text(201) }},
		{"empty address", "locations_address_ck", func(l *location) { l.address = "" }},
		{"long address", "locations_address_ck", func(l *location) { l.address = text(501) }},
		{"unknown kind", "locations_kind_ck", func(l *location) { l.kind = "garden" }},
		{"unknown status", "locations_status_ck", func(l *location) { l.status = "gone" }},
		{"unknown zone", "locations_time_zone_ck", func(l *location) { l.zone = "Asia/Pontianak" }},
		{"unknown district", "locations_district_code_fk", func(l *location) { l.district = "99.99.99" }},
		{"village of another district", "locations_district_code_village_code_fk", func(l *location) { l.village = "34.71.05.1001" }},
		{"unknown village", "locations_district_code_village_code_fk", func(l *location) { l.village = "31.71.01.9999" }},
		{"short postal code", "locations_postal_code_ck", func(l *location) { l.postal = "5527" }},
		{"long postal code", "locations_postal_code_ck", func(l *location) { l.postal = "552711" }},
		{"letter in postal code", "locations_postal_code_ck", func(l *location) { l.postal = "5527a" }},
		{"empty postal code", "locations_postal_code_ck", func(l *location) { l.postal = "" }},
		{"empty phone", "locations_phone_ck", func(l *location) { l.phone = "" }},
		{"long phone", "locations_phone_ck", func(l *location) { l.phone = text(31) }},
		{"latitude only", "locations_point_ck", point(-6.2, nil, nil)},
		{"no radius", "locations_point_ck", point(-6.2, 106.8, nil)},
		{"radius only", "locations_point_ck", point(nil, nil, 100)},
		{"no longitude", "locations_point_ck", point(-6.2, nil, 100)},
		{"low latitude", "locations_latitude_ck", point(-90.000001, 106.8, 100)},
		{"high latitude", "locations_latitude_ck", point(90.000001, 106.8, 100)},
		{"no latitude number", "locations_latitude_ck", point(math.NaN(), 106.8, 100)},
		{"low longitude", "locations_longitude_ck", point(-6.2, -180.000001, 100)},
		{"high longitude", "locations_longitude_ck", point(-6.2, 180.000001, 100)},
		{"small radius", "locations_radius_m_ck", point(-6.2, 106.8, 49)},
		{"large radius", "locations_radius_m_ck", point(-6.2, 106.8, 1001)},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			l := validLocation()
			tc.change(&l)
			requireViolation(t, addLocation(t, kit, company, l), tc.constraint)
		})
	}
}

// BR7
func TestALocationNeedsADistrict(t *testing.T) {
	kit := testkit.NewDB(t)
	l := validLocation()
	l.district = nil

	requireCode(t, addLocation(t, kit, newCompany(t, kit, "PTA"), l), codeNotNull)
}

func text(length int) string { return strings.Repeat("a", length) }

// D02: the list reads one Company in the order of the name, then the id.
func TestTheListOfTheLocationsHasAnIndex(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Equal(t,
		[]string{"CREATE INDEX locations_company_id_name_id_idx ON public.locations USING btree (company_id, name, id)"},
		names(t, kit, `SELECT indexdef FROM pg_indexes WHERE indexname = 'locations_company_id_name_id_idx'`))
}

// S09, D16: a Company reads and writes only its own rows, and nothing without a Company.
func TestALocationIsVisibleAndWritableOnlyInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	require.NoError(t, addLocation(t, kit, ptA, validLocation()))
	require.NoError(t, addLocation(t, kit, ptB, validLocation()))
	const insert = `INSERT INTO locations (id, company_id, code, name, address, kind, district_code, time_zone)
		VALUES ($1, $2, 'X', 'X', 'X', 'office', '31.71.01', 'Asia/Jakarta')`
	companies := func(ctx context.Context, tx pgx.Tx) []uuid.UUID {
		rows, err := tx.Query(ctx, `SELECT company_id FROM locations`)
		require.NoError(t, err)
		found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		require.NoError(t, err)
		return found
	}
	inA := func(fn func(ctx context.Context, tx pgx.Tx) error) error {
		return db.InCompany(t.Context(), kit.App, ptA, fn)
	}
	nothing := func(fn func(ctx context.Context, tx pgx.Tx) error) error { return db.InTx(t.Context(), kit.App, fn) }
	write := func(sql string, args ...any) func(ctx context.Context, tx pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql, args...)
			return err
		}
	}

	require.NoError(t, inA(func(ctx context.Context, tx pgx.Tx) error {
		assert.Equal(t, []uuid.UUID{ptA}, companies(ctx, tx))
		return nil
	}))
	require.NoError(t, nothing(func(ctx context.Context, tx pgx.Tx) error {
		assert.Empty(t, companies(ctx, tx))
		return nil
	}))
	requireCode(t, inA(write(insert, uuid.NewV7(), ptB)), codeDenied)
	requireCode(t, nothing(write(insert, uuid.NewV7(), ptA)), codeDenied)
	require.NoError(t, inA(affected(0, `UPDATE locations SET status = 'inactive' WHERE company_id = $1`, ptB)(t)))
	require.NoError(t, inA(affected(0, `DELETE FROM locations WHERE company_id = $1`, ptB)(t)))
	// A row never changes its Company.
	requireCode(t, inA(write(`UPDATE locations SET company_id = $1`, ptB)), codeDenied)

	require.NoError(t, inA(write(insert, uuid.NewV7(), ptA)))
	require.NoError(t, inA(affected(2, `UPDATE locations SET status = 'inactive', version = version + 1`)(t)))
	require.NoError(t, inA(affected(2, `DELETE FROM locations`)(t)))
	assert.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM locations WHERE company_id = $1 AND status = 'active'`, ptB))
}

// D01: the way down takes only the tables of the Locations and the regions away, and a second up gives the same schema
// and the same rows.
func TestTheMigrationsOfTheLocationsGoDownAndUpAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	const beforeTheLocations = 20270101000000
	latest := catalog(t, kit)

	_, err := provider.DownTo(context.WithoutCancel(t.Context()), beforeTheLocations)
	require.NoError(t, err)
	require.Empty(t, names(t, kit,
		`SELECT relname FROM pg_class WHERE relname ~ '^(locations|provinces|regencies|districts|villages)'`))

	_, err = provider.Up(t.Context())
	require.NoError(t, err)
	require.Equal(t, latest, catalog(t, kit))
	require.Equal(t, 38, kit.Count(t, `SELECT count(*) FROM provinces`))
	require.Equal(t, 83762, kit.Count(t, `SELECT count(*) FROM villages`))
}
