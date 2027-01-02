package geocode_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/geocode"
)

const onePoint = `{"address":{"road":"Jalan Malioboro","house_number":"52-58","suburb":"Suryatmajan",` +
	`"city_district":"Danurejan","city":"Kota Yogyakarta","state":"DI Yogyakarta","postcode":"55213"}}`

func TestAPointIsSentWithFiveDecimalsAndTheNameOfTheApplication(t *testing.T) {
	var got *http.Request
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		answer(onePoint)(w, r)
	})

	address, err := client(t, s.url+"/base").Reverse(t.Context(), -7.7926114, 110.3656)

	require.NoError(t, err)
	require.Equal(t, geocode.Address{
		Street: "Jalan Malioboro 52-58", Names: []string{"Suryatmajan", "Danurejan", "Kota Yogyakarta"},
	}, address)
	require.Equal(t, "/base/reverse", got.URL.Path)
	require.Equal(t, url.Values{
		"format": {"jsonv2"}, "lat": {"-7.79261"}, "lon": {"110.36560"}, "zoom": {"18"}, "addressdetails": {"1"},
		"layer": {"address"}, "accept-language": {"id"},
	}, got.URL.Query())
	require.Equal(t, agent, got.UserAgent())
	require.Empty(t, got.Referer())
}

// Every field that can name a level gives its name, whatever the level is.
func TestEveryFieldThatCanNameALevelGivesItsName(t *testing.T) {
	s := serve(t, answer(`{"address":{"neighbourhood":"a","suburb":"b","village":"c","town":"d","municipality":"e",`+
		`"city_district":"f","district":"g","county":"h","city":"i","regency":"j","state":"k","country":"l",`+
		`"city_block":"m","postcode":"55213"}}`))

	address, err := client(t, s.url).Reverse(t.Context(), -6.2, 106.8)

	require.NoError(t, err)
	require.Equal(t, []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}, address.Names)
}

// S23, AB12: the street passes the check of a label, and a name that no region can have is left out.
func TestAForeignTextThatCannotBeUsedIsLeftOut(t *testing.T) {
	longest := strings.Repeat("é", 500)
	for name, one := range map[string]struct{ fields, street string }{
		"no road":                   {`"house_number":"1"`, ""},
		"no house number":           {`"road":" Jalan Contoh "`, "Jalan Contoh"},
		"the longest":               {`"road":"` + longest + `"`, longest},
		"too long with its number":  {`"road":"` + longest + `","house_number":"1"`, ""},
		"a control character":       {`"road":"Jalan\u0000Contoh"`, ""},
		"a line break in a number":  {`"road":"Jalan","house_number":"1\n2"`, ""},
		"a name with a control":     {`"village":"a\u0007b"`, ""},
		"a name that is too long":   {`"village":"` + strings.Repeat("a", 151) + `"`, ""},
		"an empty and a blank name": {`"village":"","suburb":"  "`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := serve(t, answer(`{"address":{`+one.fields+`}}`))

			address, err := client(t, s.url).Reverse(t.Context(), -6.2, 106.8)

			require.NoError(t, err)
			require.Equal(t, one.street, address.Street)
			require.Empty(t, address.Names)
		})
		nextWindow()
	}
}

// "Nothing found" is an answer with the field error: it is empty, no failure, and it is kept.
func TestNothingFoundIsAnEmptyAddress(t *testing.T) {
	s := serve(t, answer(`{"error":"Unable to geocode"}`))
	c := client(t, s.url)

	for range 2 {
		address, err := c.Reverse(t.Context(), -6.2, 106.8)

		require.NoError(t, err)
		require.Equal(t, geocode.Address{}, address)
	}
	require.Equal(t, int64(1), s.requests.Load())
}

// AB5, AB6: the call of a point has the limits of the search.
func TestAWrongAnswerForAPointIsUnavailable(t *testing.T) {
	target := serve(t, answer(onePoint))
	for name, handle := range map[string]http.HandlerFunc{
		"a huge body":   answer(`{"address":{"road":"` + strings.Repeat("a", 256<<10) + `"}}`),
		"a huge tail":   answer(onePoint + strings.Repeat(" ", 256<<10)),
		"not JSON":      answer(`<html>`),
		"a list":        answer(`[]`),
		"nothing":       answer(`null`),
		"another shape": answer(`{"lat":"1"}`),
		"another type":  answer(`{"address":{"road":7}}`),
		"a refusal": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, onePoint)
		},
		"a redirect": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.url, http.StatusFound) },
	} {
		t.Run(name, func(t *testing.T) {
			s := serve(t, handle)

			_, err := client(t, s.url).Reverse(t.Context(), -6.2, 106.8)

			require.ErrorIs(t, err, geocode.ErrUnavailable)
		})
	}
	require.Zero(t, target.connections.Load())
}

func TestAPointGetsNoConnectionToAnInternalAddress(t *testing.T) {
	s := serve(t, answer(onePoint))
	c := client(t, "https://search.example"+s.url[strings.LastIndex(s.url, ":"):])
	c.SetLookup(func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("10.0.0.5")}, nil
	})

	_, err := c.Reverse(t.Context(), -6.2, 106.8)

	require.ErrorIs(t, err, geocode.ErrUnavailable)
	require.Zero(t, s.connections.Load())
}

func TestWithoutASettingAPointHasNoAnswer(t *testing.T) {
	c, err := geocode.New(geocode.Config{}, nil)
	require.NoError(t, err)

	_, err = c.Reverse(t.Context(), -6.2, 106.8)

	require.ErrorIs(t, err, geocode.ErrUnavailable)
}

// AB3: one call per second for both calls together. A kept answer takes no place, and the key of a point never
// equals the key of a text.
func TestOneCallPerSecondAndOneCacheForBothCalls(t *testing.T) {
	var paths atomic.Value
	paths.Store("")
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		seen, _ := paths.Load().(string)
		paths.Store(seen + r.URL.Path + " ")
		if r.URL.Path == "/reverse" {
			answer(onePoint)(w, r)
			return
		}
		answer(oneResult)(w, r)
	})
	c := client(t, s.url)

	first, err := c.Reverse(t.Context(), -6.2, 106.8)
	require.NoError(t, err)
	_, err = c.Search(t.Context(), "-6.20000,106.80000")
	require.Equal(t, http.StatusTooManyRequests, status(t, err), "the text has no answer in the cache")
	_, err = c.Reverse(t.Context(), -6.3, 106.8)
	require.Equal(t, http.StatusTooManyRequests, status(t, err))
	first.Names[0] = "changed by the caller"
	again, err := c.Reverse(t.Context(), -6.200001, 106.800004) // the same 5 decimals
	require.NoError(t, err)
	require.Equal(t, "Suryatmajan", again.Names[0])

	nextWindow()
	places, err := c.Search(t.Context(), "-6.20000,106.80000")
	require.NoError(t, err)
	require.Len(t, places, 1)
	_, err = c.Reverse(t.Context(), -6.2, 106.8) // still kept
	require.NoError(t, err)
	require.Equal(t, "/reverse /search ", paths.Load())
}

// S03: no coordinate and no name of the answer reaches a log line or an error.
func TestNoLogAndNoErrorHoldsThePoint(t *testing.T) {
	var lines bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&lines, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	down := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) })
	broken := serve(t, answer(`{"address":{"road":"zqroad",`))

	for _, address := range []string{"http://127.0.0.1:1", down.url, broken.url} {
		_, err := client(t, address).Reverse(t.Context(), -6.21234, 106.84321)

		require.ErrorIs(t, err, geocode.ErrUnavailable)
		require.NotContains(t, err.Error(), "6.21234")
	}
	require.Equal(t, 3, strings.Count(lines.String(), "address search failed"))
	for _, secret := range []string{"6.21234", "106.84321", "zqroad"} {
		require.NotContains(t, lines.String(), secret)
	}
}

func TestTheEndOfTheRequestEndsTheCallOfAPoint(t *testing.T) {
	release := make(chan struct{})
	s := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) })
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	_, err := client(t, s.url).Reverse(ctx, -6.2, 106.8)

	require.ErrorIs(t, err, context.DeadlineExceeded)
}
