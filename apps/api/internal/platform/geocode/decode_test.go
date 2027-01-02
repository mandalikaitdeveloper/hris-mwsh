package geocode

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// FuzzDecode sends random bytes as the answer of the search service: no input may panic, and every accepted place can
// be saved (T13, S23).
func FuzzDecode(f *testing.F) {
	result := func(latitude, longitude, label string) string {
		return `{"lat":"` + latitude + `","lon":"` + longitude + `","display_name":"` + label + `"}`
	}
	one := result("-6.2", "106.8", "Jalan Contoh, Jakarta")
	f.Add([]byte("[" + one + "]"))
	f.Add([]byte("[" + strings.Repeat(one+",", 6) + one + "]"))
	f.Add([]byte(`[{"lat":`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`[null]`))
	f.Add([]byte(`{"error":"x"}`))
	f.Add([]byte(`[{"lat":-6.2,"lon":106.8,"display_name":"numbers"}]`))
	for _, label := range []string{
		"", strings.Repeat("é", 500), strings.Repeat("é", 501), `a\u0000b`, `a\nb`, `a\u0085b`, "a\xffb",
	} {
		f.Add([]byte("[" + result("-6", "106", label) + "]"))
	}
	for _, point := range [][2]string{
		{"90", "180"}, {"-90", "-180"}, {"89.9999999", "179.9999999"}, {"90.0000001", "106"}, {"-6", "180.0000001"},
		{"-90.0000001", "106"}, {"-6", "-180.0000001"}, {"NaN", "106"}, {"-6", "NaN"}, {"Inf", "106"}, {"-6", "-Inf"},
		{"1e400", "106"}, {"", ""},
	} {
		f.Add([]byte("[" + result(point[0], point[1], "Titik") + "]"))
	}

	f.Fuzz(func(t *testing.T, body []byte) {
		places, err := decode(body)

		if err != nil {
			require.Empty(t, places)
			return
		}
		require.LessOrEqual(t, len(places), 5)
		for _, place := range places {
			require.NotEmpty(t, place.Label)
			require.LessOrEqual(t, utf8.RuneCountInString(place.Label), 500)
			require.Equal(t, -1, strings.IndexFunc(place.Label, unicode.IsControl), "%q", place.Label)
			// InDelta also fails for NaN and for an endless value.
			require.InDelta(t, 0, place.Latitude, 90)
			require.InDelta(t, 0, place.Longitude, 180)
		}
	})
}

// FuzzDecodeAddress does the same for the answer of a point: every accepted text is free of control characters and
// has its limit (T13, S23, AB12).
func FuzzDecodeAddress(f *testing.F) {
	f.Add([]byte(`{"address":{"road":"Jalan Contoh","house_number":"1","city":"Bandung"}}`))
	f.Add([]byte(`{"error":"Unable to geocode"}`))
	f.Add([]byte(`{"address":null}`))
	f.Add([]byte(`{"address":{"road":"a\u0000","village":"` + strings.Repeat("é", 151) + `"}}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))

	f.Fuzz(func(t *testing.T, body []byte) {
		address, err := decodeAddress(body)

		if err != nil {
			require.Equal(t, Address{}, address)
			return
		}
		require.LessOrEqual(t, utf8.RuneCountInString(address.Street), 500)
		require.LessOrEqual(t, len(address.Names), 10)
		for _, name := range address.Names {
			require.NotEmpty(t, strings.TrimSpace(name))
			require.LessOrEqual(t, utf8.RuneCountInString(name), 150)
		}
		for _, text := range append(address.Names, address.Street) {
			require.Equal(t, -1, strings.IndexFunc(text, unicode.IsControl), "%q", text)
		}
	})
}
