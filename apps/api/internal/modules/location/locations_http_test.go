package location_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// AC11, AC12: add, read, change, deactivate, activate, delete, each with one audit entry without a value (S02, S28).
func TestALocationLivesThroughEachStep(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.admin(t, app, ptA)

		added := d.add(t, with(newBody("JKT-01"), body{
			"code": " JKT-01 ", "name": " Toko Contoh ", "kind": "store", "phone": " 021-0000 ",
			"point": body{"latitude": -6.2000001234, "longitude": 106.8, "radius_m": 100},
		}))
		phone := "021-0000"
		require.Equal(t, location.LocationDTO{
			ID: added.ID, Code: "JKT-01", Name: "Toko Contoh", Kind: "store", Address: "Jalan Contoh 1",
			DistrictCode: "31.71.01", DistrictName: "Gambir", RegencyName: "Kota Administrasi Jakarta Pusat",
			ProvinceName: "DKI Jakarta", ProvinceTimeZone: "Asia/Jakarta", Phone: &phone,
			Point:    &location.LocationPoint{Latitude: -6.2, Longitude: 106.8, RadiusM: 100},
			TimeZone: "Asia/Jakarta", Status: "active", Version: 1,
		}, added)
		require.Equal(t, added, d.get(t, added.ID))
		path := "/" + added.ID.String()

		change := with(newBody("JKT-01"), body{"name": "Toko Baru", "kind": "store", "version": 1})
		changed := d.replace(t, added.ID, change)
		require.Equal(t, location.LocationDTO{
			ID: added.ID, Code: "JKT-01", Name: "Toko Baru", Kind: "store", Address: "Jalan Contoh 1",
			DistrictCode: "31.71.01", DistrictName: "Gambir", RegencyName: "Kota Administrasi Jakarta Pusat",
			ProvinceName: "DKI Jakarta", ProvinceTimeZone: "Asia/Jakarta", TimeZone: "Asia/Jakarta", Status: "active", Version: 2,
		}, changed, "a PUT replaces every field: the phone and the point are gone")
		require.Equal(t, changed, d.replace(t, added.ID, with(change, body{"version": 2})), "no difference writes nothing")

		step := func(action string, version int) testkit.Response {
			return d.do(t, http.MethodPost, path+"/"+action, body{"version": version})
		}
		inactive := answer[location.LocationDTO](t, step("deactivate", 2), http.StatusOK)
		require.Equal(t, "inactive", inactive.Status)
		require.Equal(t, int32(3), inactive.Version)
		require.Equal(t, []location.LocationDTO{inactive}, d.list(t, "").Items)
		require.Equal(t, inactive, d.get(t, added.ID))
		testkit.RequireError(t, d.do(t, http.MethodPut, path, with(change, body{"version": 3})),
			http.StatusConflict, apierror.CodeInvalidState)
		testkit.RequireError(t, step("deactivate", 3), http.StatusConflict, apierror.CodeInvalidState)

		active := answer[location.LocationDTO](t, step("activate", 3), http.StatusOK)
		require.Equal(t, "active", active.Status)
		testkit.RequireError(t, step("activate", 4), http.StatusConflict, apierror.CodeInvalidState)
		require.Equal(t, int32(5), d.replace(t, added.ID, with(change, body{"name": "Toko Contoh", "version": 4})).Version)

		require.Equal(t, http.StatusNoContent, d.do(t, http.MethodDelete, path+"?version=5", nil).Status)
		testkit.RequireError(t, d.do(t, http.MethodGet, path, nil), http.StatusNotFound, apierror.CodeNotFound)
		testkit.RequireError(t, d.do(t, http.MethodDelete, path+"?version=5", nil), http.StatusNotFound, apierror.CodeNotFound)

		require.Equal(t, []string{
			"location.added", "location.changed", "location.deactivated", "location.activated", "location.changed",
			"location.deleted",
		}, app.AuditActions(t, added.ID))
		require.Equal(t, 6, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND company_id = $2 AND account_id = $3`,
			added.ID, ptA, d.session.AccountID), "the entry belongs to the Company in both modes")
		require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{name,phone,point}'`, added.ID))
		require.Zero(t, app.Count(t, `SELECT count(*) FROM audit_logs
			WHERE entity_id = $1 AND (details::text || array_to_string(changed, ',')) ~ 'Contoh|Toko|JKT|021|106'`, added.ID))
	})
}

// AC7, AC9, BR7, BR8: the zone of the province without a chosen one, a sent one as it is, and never the one of the point.
func TestTheZoneComesFromTheProvinceAndHRCanCorrectIt(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		bali := with(newBody("DPS-01"), body{"district_code": "51.03.01"})
		denpasar := body{"latitude": -8.65, "longitude": 115.216667, "radius_m": 100}

		added := d.add(t, bali)
		require.Equal(t, "Asia/Makassar", added.TimeZone)
		require.Equal(t, "Bali", added.ProvinceName)
		require.Equal(t, "Asia/Makassar", added.ProvinceTimeZone)
		require.Equal(t, "Asia/Makassar", d.add(t, with(newBody("DPS-02"), body{"district_code": "51.03.01", "time_zone": nil})).TimeZone)
		corrected := d.add(t, with(newBody("DPS-03"), body{"district_code": "51.03.01", "time_zone": "Asia/Jakarta", "point": denpasar}))
		require.Equal(t, "Asia/Jakarta", corrected.TimeZone, "the point does not change the zone")
		require.Equal(t, "Asia/Makassar", corrected.ProvinceTimeZone)

		changed := d.replace(t, added.ID, with(bali, body{"time_zone": "Asia/Jakarta", "version": 1}))
		require.Equal(t, "Asia/Jakarta", changed.TimeZone)
		require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{time_zone}'`, added.ID))

		require.Equal(t, "Asia/Makassar", d.replace(t, added.ID, with(bali, body{"version": 2})).TimeZone,
			"a PUT without a zone takes the one of the province")
		require.Equal(t, "Asia/Jayapura",
			d.replace(t, added.ID, with(bali, body{"district_code": "91.03.01", "time_zone": nil, "version": 3})).TimeZone)
		require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{district_code,time_zone}'`, added.ID))
	})
}

// AC18, AC19, BR17, BR18: the village and the postal code are optional. Without a sent code, the village gives it.
func TestTheVillageAndThePostalCode(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		yogya := with(newBody("YK-01"), body{"district_code": "34.71.05", "village_code": "34.71.05.1001"})
		code := func(value string) *string { return &value }

		added := d.add(t, yogya)
		require.Equal(t, code("34.71.05.1001"), added.VillageCode)
		require.Equal(t, code("Sosromenduran"), added.VillageName)
		require.Equal(t, code("55271"), added.PostalCode)
		require.Equal(t, "Gedongtengen", added.DistrictName)
		require.Equal(t, "Kota Yogyakarta", added.RegencyName)
		require.Equal(t, added, d.get(t, added.ID))
		require.Equal(t, added, d.list(t, "").Items[0])

		corrected := d.replace(t, added.ID, with(yogya, body{"postal_code": "55166", "version": 1}))
		require.Equal(t, code("55166"), corrected.PostalCode, "a sent code stays as sent")
		again := d.replace(t, added.ID, with(yogya, body{"postal_code": nil, "version": 2}))
		require.Equal(t, code("55271"), again.PostalCode, "a PUT without a code takes the one of the village")

		bare := d.replace(t, added.ID, with(yogya, body{"village_code": nil, "version": 3}))
		require.Nil(t, bare.VillageCode)
		require.Nil(t, bare.VillageName)
		require.Nil(t, bare.PostalCode, "none without a village")
		require.Equal(t, code("12345"), d.replace(t, added.ID,
			with(yogya, body{"village_code": nil, "postal_code": "12345", "version": 4})).PostalCode)
		require.Equal(t, 1, app.Count(t,
			`SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{village_code,postal_code}'`, added.ID))
		require.Equal(t, 3, app.Count(t,
			`SELECT count(*) FROM audit_logs WHERE entity_id = $1 AND changed = '{postal_code}'`, added.ID))
	})
}

func TestABadLocationIsRefusedByItsField(t *testing.T) {
	app := testkit.NewApp(t)
	d := companyMode.admin(t, app, app.NewCompany(t))
	existing := d.add(t, newBody("A-1"))
	point := func(latitude, longitude float64, radius int) body {
		return body{"point": body{"latitude": latitude, "longitude": longitude, "radius_m": radius}}
	}
	good := newBody("A-2")

	for name, test := range map[string]struct {
		in    body
		field string
	}{
		"no code":                 {without(good, "code"), "code"},
		"code of spaces":          {with(good, body{"code": "  "}), "code"},
		"long code":               {with(good, body{"code": strings.Repeat("a", 21)}), "code"},
		"no name":                 {without(good, "name"), "name"},
		"long name":               {with(good, body{"name": strings.Repeat("a", 201)}), "name"},
		"no kind":                 {without(good, "kind"), "kind"},
		"unknown kind":            {with(good, body{"kind": "Kebun"}), "kind"},
		"no address":              {without(good, "address"), "address"},
		"address of spaces":       {with(good, body{"address": "  "}), "address"},
		"long address":            {with(good, body{"address": strings.Repeat("a", 501)}), "address"},
		"no district":             {without(good, "district_code"), "district_code"},
		"unknown district":        {with(good, body{"district_code": "99.99.99"}), "district_code"},
		"unknown district, zoned": {with(good, body{"district_code": "99.99.99", "time_zone": "Asia/Jakarta"}), "district_code"},
		"unknown district, complete": {with(good, body{"district_code": "99.99.99", "time_zone": "Asia/Jakarta",
			"postal_code": "10110"}), "district_code"},
		"unknown district with village": {with(good, body{"district_code": "99.99.99", "village_code": "34.71.05.1001"}),
			"district_code"},
		"unknown district with village, complete": {with(good, body{"district_code": "99.99.99",
			"village_code": "34.71.05.1001", "time_zone": "Asia/Jakarta", "postal_code": "10110"}), "district_code"},
		"unknown village":             {with(good, body{"village_code": "31.71.01.9999"}), "village_code"},
		"empty village":               {with(good, body{"village_code": ""}), "village_code"},
		"village of another district": {with(good, body{"village_code": "34.71.05.1001"}), "village_code"},
		"village of another district, complete": {with(good, body{"village_code": "34.71.05.1001",
			"time_zone": "Asia/Jakarta", "postal_code": "10110"}), "village_code"},
		"postal code of 4":       {with(good, body{"postal_code": "5527"}), "postal_code"},
		"postal code of 6":       {with(good, body{"postal_code": "552711"}), "postal_code"},
		"letters as postal code": {with(good, body{"postal_code": "5527a"}), "postal_code"},
		"empty postal code":      {with(good, body{"postal_code": ""}), "postal_code"},
		"province field":         {with(good, body{"province_code": "31"}), "province_code"},
		"unknown zone":           {with(good, body{"time_zone": "Asia/Pontianak"}), "time_zone"},
		"long phone":             {with(good, body{"phone": strings.Repeat("1", 31)}), "phone"},
		"latitude alone":         {with(good, body{"point": body{"latitude": -6.2, "radius_m": 100}}), "point.longitude"},
		"point without radius":   {with(good, body{"point": body{"latitude": -6.2, "longitude": 106.8}}), "point.radius_m"},
		"radius 49":              {with(good, point(-6.2, 106.8, 49)), "point.radius_m"},
		"radius 1001":            {with(good, point(-6.2, 106.8, 1001)), "point.radius_m"},
		"latitude out of range":  {with(good, point(91, 106.8, 100)), "point.latitude"},
		"longitude out of range": {with(good, point(-6.2, 181, 100)), "point.longitude"},
		"Singapore":              {with(good, point(1.35, 103.82, 100)), "point"},
		"foreign field":          {with(good, body{"status": "inactive"}), "status"},
	} {
		t.Run(name, func(t *testing.T) {
			for method, sent := range map[string]body{http.MethodPost: test.in, http.MethodPut: with(test.in, body{"version": 1})} {
				path := ""
				if method == http.MethodPut {
					path = "/" + existing.ID.String()
				}
				refused := testkit.RequireError(t, d.do(t, method, path, sent), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
				require.Len(t, refused.Details, 1, method)
				require.Equal(t, test.field, refused.Details[0].Path, method)
			}
		})
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM locations WHERE version = 1`))
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM audit_logs WHERE action LIKE 'location.%'`))
	testkit.RequireError(t, d.do(t, http.MethodPut, "/"+existing.ID.String(), good),
		http.StatusUnprocessableEntity, apierror.CodeValidationFailed) // no version
}

// AC6, AC17: the limits themselves are saved, and an empty phone is none.
func TestTheLimitsOfTheRadiusAndThePhoneAreSaved(t *testing.T) {
	app := testkit.NewApp(t)
	d := companyMode.admin(t, app, app.NewCompany(t))
	for i, radius := range []int32{50, 250, 1000} {
		in := with(newBody(fmt.Sprintf("R-%d", i)), body{"point": body{"latitude": -6.2, "longitude": 106.8, "radius_m": radius}})
		require.Equal(t, radius, d.add(t, in).Point.RadiusM)
	}
	long := strings.Repeat("1", 30)
	require.Equal(t, &long, d.add(t, with(newBody("P-1"), body{"phone": long})).Phone)
	for i, empty := range []any{"", "   ", nil} {
		require.Nil(t, d.add(t, with(newBody(fmt.Sprintf("E-%d", i)), body{"phone": empty, "point": nil})).Phone)
	}
	require.Equal(t, 1, app.Count(t, `SELECT count(*) FROM locations WHERE phone IS NOT NULL`))
}

// AC2, BR2, BR3.
func TestTheCodeAndTheNameAreUniqueInTheCompany(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		d.add(t, newBody("JKT-01"))
		other := d.add(t, newBody("JKT-02"))
		path := "/" + other.ID.String()
		refused := func(res testkit.Response, code apierror.Code, field string) {
			t.Helper()
			require.Equal(t, field, testkit.RequireError(t, res, http.StatusConflict, code).Details[0].Path)
		}

		sameCode := with(newBody("jkt-01"), body{"name": "Lain"})
		sameName := with(newBody("X-1"), body{"name": "LOKASI JKT-01"})
		refused(d.do(t, http.MethodPost, "", sameCode), apierror.CodeCodeTaken, "code")
		refused(d.do(t, http.MethodPost, "", sameName), apierror.CodeNameTaken, "name")
		refused(d.do(t, http.MethodPut, path, with(sameCode, body{"version": 1})), apierror.CodeCodeTaken, "code")
		refused(d.do(t, http.MethodPut, path, with(sameName, body{"version": 1})), apierror.CodeNameTaken, "name")
		require.Equal(t, []string{"location.added"}, app.AuditActions(t, other.ID))

		m.admin(t, app, app.NewCompany(t)).add(t, newBody("JKT-01")) // free in PT B
	})
}

// D12, AC11: each change names the version that it read.
func TestAnOldVersionChangesNothing(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		added := d.add(t, newBody("A-1"))
		path := "/" + added.ID.String()
		d.replace(t, added.ID, with(newBody("A-1"), body{"name": "Baru", "version": 1}))

		for _, res := range []testkit.Response{
			d.do(t, http.MethodPut, path, with(newBody("A-1"), body{"version": 1})),
			d.do(t, http.MethodPost, path+"/deactivate", body{"version": 1}),
			d.do(t, http.MethodDelete, path+"?version=1", nil),
		} {
			testkit.RequireError(t, res, http.StatusConflict, apierror.CodeStaleVersion)
		}
		require.Equal(t, "active", d.get(t, added.ID).Status)
		require.Equal(t, []string{"location.added", "location.changed"}, app.AuditActions(t, added.ID))
	})
}

// BR11, AC12, N3: a later module points at a Location with a foreign key. This table stands for it.
func TestAUsedLocationIsNotDeleted(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		ptA := app.NewCompany(t)
		d := m.admin(t, app, ptA)
		added := d.add(t, newBody("A-1"))
		_, err := app.Owner.Exec(t.Context(), `CREATE TABLE later_records (
			company_id uuid NOT NULL, location_id uuid NOT NULL,
			FOREIGN KEY (company_id, location_id) REFERENCES locations (company_id, id) ON DELETE RESTRICT)`)
		require.NoError(t, err)
		_, err = app.Owner.Exec(t.Context(), `INSERT INTO later_records VALUES ($1, $2)`, ptA, added.ID)
		require.NoError(t, err)

		testkit.RequireError(t, d.do(t, http.MethodDelete, "/"+added.ID.String()+"?version=1", nil),
			http.StatusConflict, apierror.CodeInUse)
		require.Equal(t, added, d.get(t, added.ID))
		require.Equal(t, []string{"location.added"}, app.AuditActions(t, added.ID))
	})
}

// A Company has at most 500 Locations, inactive ones included (data.md → Limits).
func TestACompanyHasAtMostFiveHundredLocations(t *testing.T) {
	app := testkit.NewApp(t)
	ptA := app.NewCompany(t)
	_, err := app.Owner.Exec(t.Context(), `
		INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone, status)
		SELECT gen_random_uuid(), $1, 'K-' || n, 'Lokasi ' || n, 'other', 'Jalan', '31.71.01', 'Asia/Jakarta', 'inactive'
		FROM generate_series(1, 499) n`, ptA)
	require.NoError(t, err)
	d := companyMode.admin(t, app, ptA)

	d.add(t, newBody("Terakhir"))
	testkit.RequireError(t, d.do(t, http.MethodPost, "", newBody("Lebih")), http.StatusConflict, apierror.CodeLimitReached)
	require.Equal(t, 500, app.Count(t, `SELECT count(*) FROM locations`))
}

func TestTheListSearchesFiltersSortsAndPages(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		require.NotNil(t, d.list(t, "").Items)
		// The ids rise in this order, which is not the order of the names.
		d.add(t, with(newBody("GD-1"), body{"name": "Cakung", "kind": "warehouse"}))
		d.add(t, with(newBody("TK-1"), body{"name": "Ancol", "kind": "store"}))
		closed := d.add(t, with(newBody("TK-2"), body{"name": "Blok M", "kind": "store"}))
		require.Equal(t, http.StatusOK, d.do(t, http.MethodPost, "/"+closed.ID.String()+"/deactivate", body{"version": 1}).Status)
		names := func(query string) []string {
			t.Helper()
			found := []string{}
			for _, one := range d.list(t, query).Items {
				found = append(found, one.Name)
			}
			return found
		}

		require.Equal(t, []string{"Ancol", "Blok M", "Cakung"}, names(""))
		require.Equal(t, []string{"Cakung", "Blok M", "Ancol"}, names("?sort=-name"))
		require.Equal(t, []string{"Ancol", "Blok M"}, names("?kind=store"))
		require.Equal(t, []string{"Blok M"}, names("?status=inactive"))
		require.Equal(t, []string{"Ancol", "Cakung"}, names("?status=active"))
		require.Equal(t, []string{"Blok M"}, names("?q=blo"), "start of the name")
		require.Equal(t, []string{"Ancol", "Blok M"}, names("?q=tk-"), "start of the code")
		require.Empty(t, names("?q=contoh"), "the address is not searched")

		for _, sort := range []string{"name", "-name"} {
			var paged []string
			cursor := ""
			for {
				page := d.list(t, "?limit=1&sort="+sort+cursor)
				require.Len(t, page.Items, 1)
				paged = append(paged, page.Items[0].Name)
				if page.NextCursor == nil {
					break
				}
				cursor = "&cursor=" + *page.NextCursor
			}
			require.Equal(t, names("?sort="+sort), paged)
		}
		for _, bad := range []string{"?cursor=abc", "?sort=code", "?limit=101", "?kind=kebun", "?status=x", "?q=" + strings.Repeat("a", 65)} {
			testkit.RequireError(t, d.do(t, http.MethodGet, bad, nil), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		}
	})
}

// H02: null passes for each optional field, and a wrong value answers 422 at its own path with its own text.
func TestAnOptionalFieldTakesNullAndRefusesAWrongValue(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		app := testkit.NewApp(t)
		d := m.admin(t, app, app.NewCompany(t))
		added := d.add(t, newBody("JKT-01"))
		path := "/" + added.ID.String()

		version := added.Version
		for i, field := range []string{"village_code", "postal_code", "phone", "point", "time_zone"} {
			d.add(t, with(newBody(fmt.Sprintf("N-%d", i)), body{field: nil}))
			version = d.replace(t, added.ID, with(newBody("JKT-01"), body{field: nil, "version": version})).Version
		}

		for name, one := range map[string]struct {
			changes body
			detail  apierror.Detail
		}{
			"postal code of 6": {body{"postal_code": "552711"},
				apierror.Detail{Path: "postal_code", Code: "invalid", Message: `expected string to match pattern ^[0-9]{5}$`}},
			"unknown zone": {body{"time_zone": "Asia/Pontianak"},
				apierror.Detail{Path: "time_zone", Code: "invalid",
					Message: `harus salah satu dari "Asia/Jakarta, Asia/Makassar, Asia/Jayapura"`}},
			"radius of 10": {body{"point": body{"latitude": -6.2, "longitude": 106.8, "radius_m": 10}},
				apierror.Detail{Path: "point.radius_m", Code: "invalid", Message: "minimal 50"}},
		} {
			bad := with(newBody("JKT-02"), one.changes)
			for method, res := range map[string]testkit.Response{
				http.MethodPost: d.do(t, http.MethodPost, "", bad),
				http.MethodPut:  d.do(t, http.MethodPut, path, with(bad, body{"version": version})),
			} {
				got := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
				require.Equal(t, []apierror.Detail{one.detail}, got.Details, "%s %s", method, name)
			}
		}
	})
}
