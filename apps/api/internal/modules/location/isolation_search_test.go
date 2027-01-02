package location_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// T10, S09: each search of an actor of PT A for PT B are refused on the owner pool, which passes every policy. So
// the module itself binds the actor to its Company. Nothing reaches the address search.
func TestTheSearchesKeepTheCompaniesApartWithoutThePolicies(t *testing.T) {
	kit := testkit.NewDB(t)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = io.WriteString(w, `[]`)
	}))
	t.Cleanup(server.Close)
	svc := countedService(t, location.Deps{Pool: kit.Owner}, geocode.Config{URL: server.URL, UserAgent: "contoh-test/1"})
	ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
	who := companyActor(t, kit, ptA, permission.LocationWrite)

	_, err := svc.Places(t.Context(), who, ptB, "Jalan Contoh", netip.Addr{})
	require.ErrorIs(t, err, location.ErrCompanyNotFound)
	_, err = svc.Regions(t.Context(), who, ptB, "gedongtengen", netip.Addr{})
	require.ErrorIs(t, err, location.ErrCompanyNotFound)
	_, err = svc.PlaceAt(t.Context(), who, ptB, -6.2, 106.8, netip.Addr{})
	require.ErrorIs(t, err, location.ErrCompanyNotFound)
	require.Zero(t, calls.Load())
}

// T10, S09: a session of PT A that names PT B gets no search, as hris_app.
func TestASearchForAForeignCompanyIsNotFound(t *testing.T) {
	a := newSearchApp(t)
	ptA, ptB := a.sessions.NewCompany(t), a.sessions.NewCompany(t)
	who := a.writer(t, companyMode, ptA)

	for _, path := range []string{search("Jalan Contoh"), "/regions?q=gedongtengen", placeAt("-6.2", "106.8")} {
		testkit.RequireError(t, a.get(t, companyMode, ptB, who, path), http.StatusNotFound, apierror.CodeNotFound)
	}
	require.Zero(t, a.service.count())
}
