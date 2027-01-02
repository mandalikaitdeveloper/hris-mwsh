package location_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

func placeAt(latitude, longitude string) string {
	return "/places/at?latitude=" + latitude + "&longitude=" + longitude
}

// The answers of the service for public places, cut to the fields that count.
const (
	suryatmajan = `{"address":{"road":"Jalan Malioboro","house_number":"52-58","suburb":"Suryatmajan",` +
		`"city_district":"Danurejan","city":"Kota Yogyakarta","postcode":"55271"}}`
	ketabang = `{"address":{"road":"Jalan Kanginan I","neighbourhood":"RW 01","village":"Ketabang",` +
		`"municipality":"Genteng","city":"Surabaya","state":"Jawa Timur","postcode":"60136"}}`
)

func pointOfSuryatmajan() location.PlaceAtDTO {
	address, village, name, postal := "Jalan Malioboro 52-58", "34.71.04.1001", "Suryatmajan", "55213"
	return location.PlaceAtDTO{Address: &address, Region: &location.RegionDTO{
		ProvinceCode: "34", ProvinceName: "DI Yogyakarta", RegencyCode: "34.71", RegencyName: "Kota Yogyakarta",
		DistrictCode: "34.71.04", DistrictName: "Danurejan", VillageCode: &village, VillageName: &name,
		PostalCode: &postal, TimeZone: "Asia/Jakarta",
	}}
}

// AC31, BR30, D03, S03, S28: the answer holds the street and the region of the own data, with the own postal code. The
// service gets the point only, no transaction is open during the call, and neither the log nor the audit holds a value.
func TestAPointGivesItsAddressAndItsRegion(t *testing.T) {
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	inBothModes(t, func(t *testing.T, m mode) {
		a := newSearchApp(t)
		a.service.point = suryatmajan
		ptA := a.sessions.NewCompany(t)
		who := a.writer(t, m, ptA)

		res := a.get(t, m, ptA, who, placeAt("-7.7926114", "110.3658"))

		require.Equal(t, pointOfSuryatmajan(), answer[location.PlaceAtDTO](t, res, http.StatusOK))
		require.Equal(t, []string{"/reverse"}, a.service.paths)
		require.Equal(t, "-7.79261", a.service.calls[0].Get("lat"))
		require.Equal(t, "110.36580", a.service.calls[0].Get("lon"))
		require.Len(t, a.service.calls[0], 7, "no person and no Company go to the service")
		require.Equal(t, []string{"contoh-test/1"}, a.service.agents)
		require.Equal(t, []int32{0}, a.service.held, "no connection is held during the call")
		require.Zero(t, a.sessions.Count(t, `SELECT count(*) FROM audit_logs`))
	})
	require.Contains(t, logged.String(), "request finished")
	for _, value := range []string{"7.79261", "110.3658", "Malioboro", "Suryatmajan"} {
		require.NotContains(t, logged.String(), value)
	}
}

// N20, AB12: the region comes from the own data only, by the names of the answer.
func TestTheRegionOfAPublicPlace(t *testing.T) {
	for name, one := range map[string]struct {
		answer, address, district, village string
	}{
		"a village beside a village with the name of the district": {
			ketabang, "Jalan Kanginan I", "35.78.07", "35.78.07.1004",
		},
		"a district with the name of the city": {
			`{"address":{"neighbourhood":"Lingk. Pajang Timur","suburb":"Kel. Pejanggik","village":"Pajang",` +
				`"city":"Mataram","county":"Kec. Selaparang"}}`, "", "52.71.05", "",
		},
		"a village that holds the name of its district": {
			`{"address":{"village":"Kebayoran Lama Selatan","suburb":"Kebayoran Lama","city_district":"Jakarta Selatan",` +
				`"city":"Daerah Khusus Ibukota Jakarta"}}`, "", "31.74.05", "31.74.05.1006",
		},
		"one name for the village and the district": {
			`{"address":{"neighbourhood":"Gambir","suburb":"Gambir","city":"Jakarta Pusat"}}`, "", "31.71.01",
			"31.71.01.1001",
		},
		"no district of the names": {
			`{"address":{"road":"Jalan Soa Siu","suburb":"Imbi","village":"Ardipura","city":"Jayapura"}}`,
			"Jalan Soa Siu", "", "",
		},
		"a region that does not exist, and a road with a control character": {
			`{"address":{"road":"Jalan\u0007Contoh","suburb":"Negeri Dongeng","city":"x') OR true --"}}`, "", "", "",
		},
		"nothing found": {`{"error":"Unable to geocode"}`, "", "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			a := newSearchApp(t)
			a.service.point = one.answer
			ptA := a.sessions.NewCompany(t)

			res := a.get(t, companyMode, ptA, a.writer(t, companyMode, ptA), placeAt("-6.2", "106.8"))

			found := answer[location.PlaceAtDTO](t, res, http.StatusOK)
			if one.address == "" {
				require.Nil(t, found.Address)
				require.Contains(t, string(res.Body), `"address":null`)
			} else {
				require.Equal(t, &one.address, found.Address)
			}
			if one.district == "" {
				require.Nil(t, found.Region)
				require.Contains(t, string(res.Body), `"region":null`)
				return
			}
			require.NotNil(t, found.Region)
			require.Equal(t, one.district, found.Region.DistrictCode)
			if one.village == "" {
				require.Nil(t, found.Region.VillageCode)
				require.Nil(t, found.Region.PostalCode)
				return
			}
			require.NotNil(t, found.Region.VillageCode)
			require.Equal(t, one.village, *found.Region.VillageCode)
		})
	}
}

// BR9, H02: a point outside Indonesia is 422 at "point", and a wrong input is 422, in each case without a call.
func TestARefusedPointSendsNothing(t *testing.T) {
	a := newSearchApp(t)
	ptA, inactive := a.sessions.NewCompany(t), a.sessions.NewCompany(t)
	_, err := a.sessions.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, inactive)
	require.NoError(t, err)

	for _, m := range []mode{companyMode, groupMode} {
		who := a.writer(t, m, ptA)
		for _, path := range []string{placeAt("1.35", "103.82"), placeAt("NaN", "106.8")} { // Singapore
			res := a.get(t, m, ptA, who, path)
			testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.Contains(t, string(res.Body), `"path":"point"`, path)
		}
		for _, path := range []string{
			"/places/at", "/places/at?latitude=-6.2", "/places/at?longitude=106.8", placeAt("-91", "106.8"),
			placeAt("-6.2", "181"), placeAt("x", "106.8"), placeAt("", "106.8"),
		} {
			testkit.RequireError(t, a.get(t, m, ptA, who, path), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		}
		reader := m.signIn(t, a.sessions, ptA, m.read)
		testkit.RequireError(t, a.get(t, m, ptA, reader, placeAt("-6.2", "106.8")), http.StatusForbidden,
			apierror.CodePermissionDenied)
	}
	// The Company is checked before the point.
	who := a.writer(t, groupMode, ptA)
	testkit.RequireError(t, a.get(t, groupMode, inactive, who, placeAt("1.35", "103.82")), http.StatusNotFound,
		apierror.CodeNotFound)
	require.Zero(t, a.service.count())
}

// BR13: a service that is off or fails is 503.
func TestAPointWithoutAServiceIsUnavailable(t *testing.T) {
	for name, a := range map[string]searchApp{"off": newSearchApp(t, withoutSearch), "failing": newSearchApp(t)} {
		t.Run(name, func(t *testing.T) {
			a.service.status = http.StatusBadGateway
			ptA := a.sessions.NewCompany(t)

			res := a.get(t, companyMode, ptA, a.writer(t, companyMode, ptA), placeAt("-6.2", "106.8"))

			testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
		})
	}
}

// S15: the address of a point has the limits of the address search.
func TestTheLimitsOfAPoint(t *testing.T) {
	a := newSearchApp(t)
	ptA := a.sessions.NewCompany(t)
	requireLimits(t, a, ptA, placeAt("-6.2", "106.8"), 20, 100)
	require.Equal(t, 1, a.service.count())
}

// S15, AB3: the search of a text and of a point are one limit of an Account, and one call per second of the whole
// application.
func TestATextAndAPointShareTheirLimits(t *testing.T) {
	a := newSearchApp(t)
	ptA := a.sessions.NewCompany(t)
	who := a.writer(t, companyMode, ptA)
	status := func(path string) int { return a.get(t, companyMode, ptA, who, path).Status }

	require.Equal(t, http.StatusOK, status(search("Jalan Contoh")))
	require.Equal(t, http.StatusTooManyRequests, status(placeAt("-6.2", "106.8")), "one call per second")
	time.Sleep(1100 * time.Millisecond)
	require.Equal(t, http.StatusOK, status(placeAt("-6.2", "106.8")))
	// Three calls are spent. Both answers are kept now.
	for call := range 17 {
		path := search("Jalan Contoh")
		if call%2 == 0 {
			path = placeAt("-6.2", "106.8")
		}
		require.Equal(t, http.StatusOK, status(path), "call %d", call+4)
	}
	for _, path := range []string{search("Jalan Contoh"), placeAt("-6.2", "106.8")} {
		testkit.RequireError(t, a.get(t, companyMode, ptA, who, path), http.StatusTooManyRequests, apierror.CodeRateLimited)
	}
	require.Equal(t, 2, a.service.count())
}

// T09, D09: one candidate and six candidates cost the same statements.
func TestThePointRunsTheSameStatementsForOneAndSixCandidates(t *testing.T) {
	for _, m := range []mode{companyMode, groupMode} {
		t.Run(m.name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			body := suryatmajan
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			t.Cleanup(server.Close)
			ptA := kit.NewCompany(t)
			svc := countedService(t, location.Deps{Pool: kit.App}, geocode.Config{URL: server.URL, UserAgent: "contoh-test/1"})
			caller := groupActor(t, kit)
			if m.name == companyMode.name {
				caller = companyActor(t, kit, ptA, permission.LocationWrite)
			}
			count := func(latitude float64) (statements int64, found location.PlaceAtDTO) {
				t.Helper()
				statements = testkit.CountStatements(t.Context(), func(ctx context.Context) {
					var err error
					found, err = svc.PlaceAt(ctx, caller, ptA, latitude, 106.8, netip.Addr{})
					require.NoError(t, err)
				})
				return statements, found
			}

			one, first := count(-6.2)
			require.NotNil(t, first.Region.VillageCode)
			body = `{"address":{"neighbourhood":"Gambir","suburb":"Cideng","village":"Petojo Utara","town":"Petojo Selatan",` +
				`"municipality":"Kebon Kelapa","district":"Duri Pulo","city_district":"Gambir","city":"Jakarta Pusat"}}`
			time.Sleep(1100 * time.Millisecond) // one call per second
			many, second := count(-6.3)

			require.Nil(t, second.Region.VillageCode, "six villages fit, so none is clear")
			require.Equal(t, "31.71.01", second.Region.DistrictCode)
			require.Positive(t, one)
			require.Equal(t, one, many, "T09")
		})
	}
}
