package location_test

import (
	"context"
	"crypto/rand"
	"net/netip"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/testkit"
)

// countedService is the module on pool, with a limiter and an address search on a local service. Only a statement of
// the pool kit.App is counted, and only that pool has the policies.
func countedService(t *testing.T, deps location.Deps, search geocode.Config) *location.Service {
	t.Helper()
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	deps.Limiter = ratelimit.New(cache, key)
	deps.Geocoder, err = geocode.New(search, deps.Limiter)
	require.NoError(t, err)
	deps.Companies = companies.New(companies.Deps{Pool: deps.Pool})
	deps.Zones, err = geozone.NewFinder()
	require.NoError(t, err)
	return location.New(deps)
}

// groupActor is a person without a Company, as a request of the Group mode has.
func groupActor(t *testing.T, kit *testkit.DB) actor.Actor {
	t.Helper()
	return actor.Actor{AccountID: kit.NewAccount(t), Audience: actor.AudienceHR}
}

// T09, D09: one page costs the same statements for 1 Location and for 50, with a village and its postal code in each.
func TestTheLocationListRunsTheSameStatementsForOneAndFiftyRows(t *testing.T) {
	for _, m := range []mode{companyMode, groupMode} {
		t.Run(m.name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			ptA := kit.NewCompany(t)
			svc := countedService(t, location.Deps{Pool: kit.App}, geocode.Config{})
			caller := groupActor(t, kit)
			if m.name == companyMode.name {
				caller = companyActor(t, kit, ptA, permission.LocationRead)
			}
			add := func(from, to int) {
				t.Helper()
				_, err := kit.Owner.Exec(t.Context(), `
					INSERT INTO locations (id, company_id, code, name, kind, address, district_code, village_code, postal_code, time_zone)
					SELECT gen_random_uuid(), $1, 'K-' || n, 'Lokasi ' || n, 'office', 'Jalan', '34.71.05', '34.71.05.1001',
						'55271', 'Asia/Jakarta'
					FROM generate_series($2::int, $3::int) n`, ptA, from, to)
				require.NoError(t, err)
			}
			count := func(rows int) int64 {
				t.Helper()
				return testkit.CountStatements(t.Context(), func(ctx context.Context) {
					page, err := svc.List(ctx, caller, ptA, location.ListInput{Limit: 100})
					require.NoError(t, err)
					require.Len(t, page.Items, rows)
					require.NotNil(t, page.Items[0].VillageName)
				})
			}

			add(1, 1)
			one := count(1)
			add(2, 50)

			require.Positive(t, one)
			require.Equal(t, one, count(50), "T09")
		})
	}
}

// T09, D09: the search of a region costs the same statements for 1 result and for the 20 of its limit.
func TestTheRegionSearchRunsTheSameStatementsForOneAndTwentyResults(t *testing.T) {
	for _, m := range []mode{companyMode, groupMode} {
		t.Run(m.name, func(t *testing.T) {
			kit := testkit.NewDB(t)
			ptA := kit.NewCompany(t)
			svc := countedService(t, location.Deps{Pool: kit.App}, geocode.Config{})
			caller := groupActor(t, kit)
			if m.name == companyMode.name {
				caller = companyActor(t, kit, ptA, permission.LocationWrite)
			}
			count := func(query string, results int) int64 {
				t.Helper()
				return testkit.CountStatements(t.Context(), func(ctx context.Context) {
					found, err := svc.Regions(ctx, caller, ptA, query, netip.Addr{})
					require.NoError(t, err)
					require.Len(t, found.Items, results, query)
				})
			}

			one := count("gedongtengen kota yogyakarta sosromenduran", 1)

			require.Positive(t, one)
			require.Equal(t, one, count("sukamaju", 20), "T09")
		})
	}
}
