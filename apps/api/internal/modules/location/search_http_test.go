package location_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/testkit"
)

// searchService stands for the public service. No test calls the real one.
type searchService struct {
	mu     sync.Mutex
	calls  []url.Values
	agents []string
	// held is the number of database connections in use while each call ran (D03).
	held   []int32
	status int
	kit    *testkit.DB
	server *httptest.Server
}

func (s *searchService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls, s.agents = append(s.calls, r.URL.Query()), append(s.agents, r.UserAgent())
	s.held = append(s.held, s.kit.App.Stat().AcquiredConns())
	w.WriteHeader(s.status)
	_, _ = io.WriteString(w, `[{"lat":"-6.2","lon":"106.8","display_name":"Jalan Contoh, Jakarta"}]`)
}

func (s *searchService) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

// searchApp is the real router with a local search service. testkit.NewApp has no setting for one, so this wires the
// app itself and uses the sessions of testkit.
type searchApp struct {
	sessions *testkit.App
	handler  http.Handler
	service  *searchService
}

// withoutSearch is a deployment without the settings of the search.
func withoutSearch(deps *app.Deps) { deps.Geocoder = geocode.Config{} }

func newSearchApp(t *testing.T, changes ...func(*app.Deps)) searchApp {
	t.Helper()
	kit := testkit.NewDB(t)
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	service := &searchService{status: http.StatusOK, kit: kit}
	service.server = httptest.NewServer(service)
	t.Cleanup(service.server.Close)
	// A key of its own: the counters in the shared Redis live for a minute.
	rateLimitKey := make([]byte, 32)
	_, _ = rand.Read(rateLimitKey) // never fails
	deps := app.Deps{
		Pool: kit.App, Redis: cache, RateLimitKey: rateLimitKey,
		Geocoder: geocode.Config{URL: service.server.URL, UserAgent: "contoh-test/1"},
	}
	for _, change := range changes {
		change(&deps)
	}
	wired, err := app.New(deps)
	require.NoError(t, err)
	return searchApp{sessions: &testkit.App{DB: kit}, handler: wired.Handler, service: service}
}

// get calls a path below the base of the mode.
func (a searchApp) get(t *testing.T, m mode, companyID uuid.UUID, session testkit.Session, path string) testkit.Response {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, m.base(companyID)+path, nil)
	r.Header.Set("Authorization", "Bearer "+session.Token)
	r.Header.Set("X-Company-Id", companyID.String())
	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)
	return testkit.Response{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
}

func (a searchApp) writer(t *testing.T, m mode, companyID uuid.UUID) testkit.Session {
	t.Helper()
	return m.signIn(t, a.sessions, companyID, m.write)
}

func search(text string) string { return "/places?q=" + url.QueryEscape(text) }

// AB4, D03, S03, S28: the text is only a parameter, no transaction is open during the call, and neither the log nor the
// audit holds the text.
func TestTheSearchSendsTheTextAndKeepsItOutOfTheLog(t *testing.T) {
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	inBothModes(t, func(t *testing.T, m mode) {
		a := newSearchApp(t)
		ptA := a.sessions.NewCompany(t)
		who := a.writer(t, m, ptA)

		res := a.get(t, m, ptA, who, search("  Jalan Rahasia 7&format=xml "))

		found := answer[location.PlaceList](t, res, http.StatusOK)
		require.Equal(t, []location.PlaceDTO{{Label: "Jalan Contoh, Jakarta", Latitude: -6.2, Longitude: 106.8}}, found.Items)
		require.Equal(t, 1, a.service.count())
		require.Equal(t, "Jalan Rahasia 7&format=xml", a.service.calls[0].Get("q"))
		require.Equal(t, "jsonv2", a.service.calls[0].Get("format"))
		require.Equal(t, []string{"contoh-test/1"}, a.service.agents)
		require.Equal(t, []int32{0}, a.service.held, "no connection is held during the call")
		require.Zero(t, a.sessions.Count(t, `SELECT count(*) FROM audit_logs`))
	})
	require.Contains(t, logged.String(), "request finished")
	require.NotContains(t, logged.String(), "Rahasia")
}

// AC14, BR13: without the setting the search answers 503, and a Location is still saved.
func TestWithoutTheSettingOnlyTheSearchIsOff(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		a := newSearchApp(t, withoutSearch)
		ptA := a.sessions.NewCompany(t)
		who := a.writer(t, m, ptA)

		testkit.RequireError(t, a.get(t, m, ptA, who, search("Jalan Contoh")), http.StatusServiceUnavailable,
			apierror.CodeUnavailable)

		raw, err := json.Marshal(newBody("A-1"))
		require.NoError(t, err)
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, m.base(ptA), bytes.NewReader(raw))
		r.Header.Set("Authorization", "Bearer "+who.Token)
		r.Header.Set("X-Company-Id", ptA.String())
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.handler.ServeHTTP(w, r)
		require.Equal(t, http.StatusCreated, w.Code, "body: %s", w.Body)
		require.Zero(t, a.service.count())
	})
}

// AB3, AB5: a failing service is 503. A second search of the application in the same second is 429.
func TestAFailingServiceAndASecondSearchInOneSecond(t *testing.T) {
	a := newSearchApp(t)
	a.service.status = http.StatusBadGateway
	ptA := a.sessions.NewCompany(t)
	who := a.writer(t, companyMode, ptA)

	res := a.get(t, companyMode, ptA, who, search("Jalan Satu"))
	testkit.RequireError(t, res, http.StatusServiceUnavailable, apierror.CodeUnavailable)
	res = a.get(t, companyMode, ptA, who, search("Jalan Dua"))
	testkit.RequireError(t, res, http.StatusTooManyRequests, apierror.CodeRateLimited)
	require.Equal(t, 1, a.service.count())
}

// The right and the Company are checked before the call, and so is the length of the text (H02).
func TestARefusedSearchSendsNothing(t *testing.T) {
	a := newSearchApp(t)
	ptA, inactive := a.sessions.NewCompany(t), a.sessions.NewCompany(t)
	_, err := a.sessions.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, inactive)
	require.NoError(t, err)

	for _, m := range []mode{companyMode, groupMode} {
		reader := m.signIn(t, a.sessions, ptA, m.read)
		testkit.RequireError(t, a.get(t, m, ptA, reader, search("Jalan Contoh")), http.StatusForbidden,
			apierror.CodePermissionDenied)
		who := a.writer(t, m, ptA)
		for _, path := range []string{"/places", search("ab"), search("   ab   "), search(strings.Repeat("a", 201))} {
			testkit.RequireError(t, a.get(t, m, ptA, who, path), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		}
	}
	who := a.writer(t, groupMode, ptA)
	testkit.RequireError(t, a.get(t, groupMode, inactive, who, search("Jalan Contoh")), http.StatusNotFound,
		apierror.CodeNotFound)
	require.Zero(t, a.service.count())
}

// S15, AB3: 20 searches per minute per Account and 100 per client address. A kept answer counts as a search of the
// person too. Both modes share the counter.
func TestTheLimitsOfASearch(t *testing.T) {
	a := newSearchApp(t)
	ptA := a.sessions.NewCompany(t)
	requireLimits(t, a, ptA, search("Jalan Contoh"), 20, 100)
	require.Equal(t, 1, a.service.count())
}

// S15: the provinces have the limit of an options endpoint.
func TestTheLimitsOfTheProvinces(t *testing.T) {
	a := newSearchApp(t, withoutSearch)
	ptA := a.sessions.NewCompany(t)
	requireLimits(t, a, ptA, "/provinces", 120, 600)
}

// requireLimits spends the calls of one Account, then those of the address that all Accounts of a test share.
func requireLimits(t *testing.T, a searchApp, companyID uuid.UUID, path string, perAccount, perAddress int) {
	t.Helper()
	first := a.writer(t, companyMode, companyID)
	for call := range perAccount {
		require.Equal(t, http.StatusOK, a.get(t, companyMode, companyID, first, path).Status, "call %d", call+1)
	}
	testkit.RequireError(t, a.get(t, companyMode, companyID, first, path), http.StatusTooManyRequests, apierror.CodeRateLimited)
	// The refused call of the Account did not reach the counter of the address.
	for range perAddress/perAccount - 1 {
		other := a.writer(t, groupMode, companyID)
		for range perAccount {
			require.Equal(t, http.StatusOK, a.get(t, groupMode, companyID, other, path).Status)
		}
	}
	last := a.writer(t, companyMode, companyID)
	testkit.RequireError(t, a.get(t, companyMode, companyID, last, path), http.StatusTooManyRequests, apierror.CodeRateLimited)
}

// The 38 provinces, by name, with the zone of each.
func TestTheProvinces(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		a := newSearchApp(t, withoutSearch)
		ptA := a.sessions.NewCompany(t)

		res := a.get(t, m, ptA, a.writer(t, m, ptA), "/provinces")

		found := answer[location.ProvinceList](t, res, http.StatusOK)
		require.Len(t, found.Items, 38)
		require.Equal(t, location.ProvinceDTO{Code: "11", Name: "Aceh", TimeZone: "Asia/Jakarta"}, found.Items[0])
		require.Equal(t, location.ProvinceDTO{Code: "51", Name: "Bali", TimeZone: "Asia/Makassar"}, found.Items[1])
		require.Contains(t, found.Items, location.ProvinceDTO{Code: "31", Name: "DKI Jakarta", TimeZone: "Asia/Jakarta"})
	})
}
