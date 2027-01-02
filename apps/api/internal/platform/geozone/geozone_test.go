package geozone_test

import (
	"math"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/geozone"
)

// finder is read only, and loading its data once keeps the tests fast.
var finder = sync.OnceValues(geozone.NewFinder)

func TestAPointInIndonesiaHasTheZoneOfItsClock(t *testing.T) {
	zones, err := finder()
	require.NoError(t, err)

	for _, place := range []struct {
		name                string
		latitude, longitude float64
		want                geozone.Zone
	}{
		{"Jakarta", -6.2, 106.8, "Asia/Jakarta"},
		{"Banyuwangi", -8.2192, 114.3691, "Asia/Jakarta"},
		{"Denpasar", -8.65, 115.22, "Asia/Makassar"},
		{"Gilimanuk", -8.1633, 114.4366, "Asia/Makassar"},
		{"Atambua", -9.1061, 124.8925, "Asia/Makassar"},
		{"Jayapura", -2.5337, 140.7181, "Asia/Jayapura"},
		{"Pontianak has the clock of Jakarta", -0.03, 109.34, "Asia/Jakarta"},
		{"Palangkaraya has the clock of Jakarta", -2.21, 113.92, "Asia/Jakarta"},
	} {
		t.Run(place.name, func(t *testing.T) {
			got, ok := zones.Zone(place.latitude, place.longitude)

			require.True(t, ok)
			require.Equal(t, place.want, got)
		})
	}
}

func TestAPointOutsideTheThreeZonesHasNone(t *testing.T) {
	zones, err := finder()
	require.NoError(t, err)

	for _, place := range []struct {
		name                string
		latitude, longitude float64
	}{
		{"Singapore", 1.35, 103.82},
		{"Dili", -8.5569, 125.5603},
		{"the open ocean", -20, 90},
		{"a latitude outside the range", 91, 106.8},
		{"a longitude outside the range", -6.2, 181},
		{"not a number", math.NaN(), 106.8},
		{"an endless number", -6.2, math.Inf(1)},
	} {
		t.Run(place.name, func(t *testing.T) {
			got, ok := zones.Zone(place.latitude, place.longitude)

			require.False(t, ok)
			require.Empty(t, got)
		})
	}
}
