package geocode_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/ratelimit"
)

const agent = "contoh-app/1.0"

const oneResult = `[{"lat":"-6.2000000","lon":"106.8000000","display_name":"Jalan Contoh, Jakarta"}]`

// limiter counts in Redis index 7. A random server key gives each test its own counter of the application.
func limiter(t *testing.T) *ratelimit.Limiter {
	t.Helper()
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	if err != nil {
		t.Fatal("REDIS_TEST_URL is not set or not valid") // the cause can quote the password
	}
	client := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	key := make([]byte, 32)
	_, err = rand.Read(key)
	require.NoError(t, err)
	return ratelimit.New(client, key)
}

// service is a local search service that counts its connections and its requests.
type service struct {
	url                   string
	connections, requests atomic.Int64
}

func serve(t *testing.T, handle http.HandlerFunc) *service {
	t.Helper()
	s := &service{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		handle(w, r)
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			s.connections.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	s.url = server.URL
	return s
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

func client(t *testing.T, address string) *geocode.Client {
	t.Helper()
	c, err := geocode.New(geocode.Config{URL: address, UserAgent: agent}, limiter(t))
	require.NoError(t, err)
	return c
}

// nextWindow waits until the application may send again.
func nextWindow() { time.Sleep(1100 * time.Millisecond) }

func status(t *testing.T, err error) int {
	t.Helper()
	body, ok := errors.AsType[*apierror.ErrorBody](err)
	require.True(t, ok, err)
	return body.GetStatus()
}

func TestASearchSendsTheTextAndTheNameOfTheApplication(t *testing.T) {
	var got *http.Request
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		answer(oneResult)(w, r)
	})

	places, err := client(t, s.url+"/base").Search(t.Context(), "jalan contoh & q=lain")

	require.NoError(t, err)
	require.Equal(t, []geocode.Place{{Label: "Jalan Contoh, Jakarta", Latitude: -6.2, Longitude: 106.8}}, places)
	require.Equal(t, "/base/search", got.URL.Path)
	require.Equal(t, url.Values{
		"q": {"jalan contoh & q=lain"}, "format": {"jsonv2"}, "limit": {"5"}, "countrycodes": {"id"},
	}, got.URL.Query())
	require.Equal(t, agent, got.UserAgent())
	require.Empty(t, got.Referer())
}

// AB4: the address comes from the setting. An address in the text is only a parameter.
func TestATextWithAnAddressGoesToTheConfiguredServiceOnly(t *testing.T) {
	other := serve(t, answer(oneResult))
	s := serve(t, answer(`[]`))
	text := other.url + "/search?q=x#@" + strings.TrimPrefix(other.url, "http://")

	places, err := client(t, s.url).Search(t.Context(), text)

	require.NoError(t, err)
	require.Empty(t, places)
	require.Equal(t, int64(1), s.requests.Load())
	require.Zero(t, other.connections.Load())
}

// AB5: no second request follows a redirect.
func TestARedirectIsNotFollowed(t *testing.T) {
	target := serve(t, answer(oneResult))
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.url, http.StatusFound)
	})

	_, err := client(t, s.url).Search(t.Context(), "jalan contoh")

	require.ErrorIs(t, err, geocode.ErrUnavailable)
	require.Equal(t, int64(1), s.requests.Load())
	require.Zero(t, target.connections.Load())
}

// AB5: a host whose name resolves to an internal address gets no connection.
func TestAHostWithAnInternalAddressGetsNoConnection(t *testing.T) {
	s := serve(t, answer(oneResult))
	port := s.url[strings.LastIndex(s.url, ":"):]

	for _, address := range []string{"127.0.0.1", "10.0.0.5", "169.254.169.254", "::1", "0.0.0.0", "::ffff:127.0.0.1"} {
		t.Run(address, func(t *testing.T) {
			c := client(t, "https://search.example"+port)
			c.SetLookup(func(context.Context, string, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr(address)}, nil
			})

			_, err := c.Search(t.Context(), "jalan contoh")

			require.ErrorIs(t, err, geocode.ErrUnavailable)
		})
		nextWindow()
	}
	require.Zero(t, s.connections.Load())
}

// A name of this machine in the setting may reach this machine only.
func TestAnAddressOfThisMachineMustStayOnThisMachine(t *testing.T) {
	s := serve(t, answer(oneResult))
	c := client(t, strings.Replace(s.url, "127.0.0.1", "localhost", 1))
	c.SetLookup(func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("203.0.113.7")}, nil
	})

	_, err := c.Search(t.Context(), "jalan contoh")

	require.ErrorIs(t, err, geocode.ErrUnavailable)
	require.Zero(t, s.connections.Load())
}

func TestOnlyAPublicAddressIsAllowedForAPublicHost(t *testing.T) {
	for _, address := range []string{
		"127.0.0.1", "::1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "fd00::1", "169.254.169.254", "fe80::1",
		"0.0.0.0", "::", "224.0.0.1", "ff02::1", "255.255.255.255", "100.100.100.200", "::ffff:10.0.0.1",
		// Ranges that reach an IPv4 address through a translator, or that are reserved.
		"0.1.2.3", "240.0.0.1", "::a00:5", "64:ff9b::a00:5", "64:ff9b:1::a00:5", "2002:a00:5::",
		"64:ff9b::a00:5%en0",
	} {
		require.False(t, geocode.Public(netip.MustParseAddr(address)), address)
	}
	for _, address := range []string{"203.0.113.7", "100.128.0.1", "1.0.0.1", "2001:db8::1", "2003::1"} {
		require.True(t, geocode.Public(netip.MustParseAddr(address)), address)
	}
}

func TestAWrongSettingIsRefused(t *testing.T) {
	for name, config := range map[string]geocode.Config{
		"http to another machine": {URL: "http://search.example", UserAgent: agent},
		"a private address":       {URL: "https://10.0.0.5", UserAgent: agent},
		"a metadata address":      {URL: "https://169.254.169.254/latest", UserAgent: agent},
		"a unique local address":  {URL: "https://[fd00::1]:8443", UserAgent: agent},
		"a translated address":    {URL: "https://[64:ff9b::a00:5]", UserAgent: agent},
		"a link local with zone":  {URL: "https://[fe80::1%25en0]", UserAgent: agent},
		"another scheme":          {URL: "ftp://search.example", UserAgent: agent},
		"no host":                 {URL: "https://", UserAgent: agent},
		"a port without a host":   {URL: "https://:443", UserAgent: agent},
		"no scheme":               {URL: "search.example", UserAgent: agent},
		"a password":              {URL: "https://user:zqsecret@search.example", UserAgent: agent},
		"a query":                 {URL: "https://search.example?key=zqsecret", UserAgent: agent},
		"a fragment":              {URL: "https://search.example#zqsecret", UserAgent: agent},
		"a broken address":        {URL: "https://zqsecret:%zz@search.example", UserAgent: agent},
		"a line break in a name":  {URL: "https://search.example", UserAgent: "zqsecret\r\nX-Other: 1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := geocode.New(config, nil)

			require.Error(t, err)
			require.NotContains(t, err.Error(), "zqsecret") // S04
		})
	}
}

func TestAnAddressLiteralOfThisMachineOrAPublicOneIsAccepted(t *testing.T) {
	for _, address := range []string{
		"https://203.0.113.7", "https://[2001:db8::1]", "https://127.0.0.2", "http://127.0.0.1:8080", "http://[::1]:8080",
	} {
		_, err := geocode.New(geocode.Config{URL: address, UserAgent: agent}, nil)

		require.NoError(t, err, address)
	}
}

func TestWithoutASettingTheSearchIsOff(t *testing.T) {
	for _, config := range []geocode.Config{{}, {URL: "https://search.example"}, {UserAgent: agent}} {
		c, err := geocode.New(config, nil)
		require.NoError(t, err)

		_, err = c.Search(t.Context(), "jalan contoh")

		require.ErrorIs(t, err, geocode.ErrUnavailable)
	}
}

func TestASlowAnswerEndsAtTheTimeLimit(t *testing.T) {
	release := make(chan struct{})
	s := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) }) // runs before the server closes
	c := client(t, s.url)
	c.SetTimeout(100 * time.Millisecond)

	_, err := c.Search(t.Context(), "jalan contoh")

	require.ErrorIs(t, err, geocode.ErrUnavailable)
	require.NotErrorIs(t, err, context.DeadlineExceeded, "the time limit of the search is not the one of the request")
}

func TestTheEndOfTheRequestEndsTheCall(t *testing.T) {
	release := make(chan struct{})
	s := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) })
	c := client(t, s.url)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	_, err := c.Search(ctx, "jalan contoh")

	require.ErrorIs(t, err, context.DeadlineExceeded)
}

// AB6: an answer that the service cannot be trusted with gives 503.
func TestAWrongAnswerIsUnavailable(t *testing.T) {
	huge := `[{"lat":"1","lon":"1","display_name":"` + strings.Repeat("a", 256<<10) + `"}]`
	for name, handle := range map[string]http.HandlerFunc{
		"a huge body": answer(huge),
		// The first 256 KB of this one are a good answer, so only the check of the size refuses it.
		"a huge tail":   answer("[]" + strings.Repeat(" ", 256<<10)),
		"not JSON":      answer(`<html>`),
		"another shape": answer(`{"error":"x"}`),
		"a huge header": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Large", strings.Repeat("a", 32<<10))
			answer(oneResult)(w, r)
		},
		"a refusal": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, oneResult)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := serve(t, handle)

			_, err := client(t, s.url).Search(t.Context(), "jalan contoh")

			require.ErrorIs(t, err, geocode.ErrUnavailable)
		})
	}
}

// AB6: a wrong coordinate is left out, and the list never holds more than 5 places.
func TestAWrongResultIsLeftOut(t *testing.T) {
	body := []string{
		`{"lat":"91","lon":"106","display_name":"latitude"}`,
		`{"lat":"-6","lon":"181","display_name":"longitude"}`,
		`{"lat":"NaN","lon":"106","display_name":"not a number"}`,
		`{"lat":"-6","lon":"+Inf","display_name":"endless"}`,
		`{"lat":"x","lon":"106","display_name":"text"}`,
		`{"lat":"-6","display_name":"no longitude"}`,
		`{"lat":"-6","lon":"106","display_name":""}`,
	}
	want := make([]geocode.Place, 0, 5)
	for i := range 7 {
		label := fmt.Sprintf("Tempat %d", i)
		body = append(body, `{"lat":"-6","lon":"106","display_name":"`+label+`"}`)
		if i < 5 {
			want = append(want, geocode.Place{Label: label, Latitude: -6, Longitude: 106})
		}
	}
	s := serve(t, answer("["+strings.Join(body, ",")+"]"))

	places, err := client(t, s.url).Search(t.Context(), "jalan contoh")

	require.NoError(t, err)
	require.Equal(t, want, places)
}

// AB6: a label that the address field cannot hold, or with a control character, is left out. The field counts
// characters, not bytes.
func TestALabelThatCannotBeSavedIsLeftOut(t *testing.T) {
	longest := strings.Repeat("é", 500)
	labels := []string{longest + "é", `a\u0000b`, `a\nb`, `a\u007fb`, `a\u0085b`, longest}
	body := make([]string, len(labels))
	for i, label := range labels {
		body[i] = `{"lat":"-6","lon":"106","display_name":"` + label + `"}`
	}
	s := serve(t, answer("["+strings.Join(body, ",")+"]"))

	places, err := client(t, s.url).Search(t.Context(), "jalan contoh")

	require.NoError(t, err)
	require.Equal(t, []geocode.Place{{Label: longest, Latitude: -6, Longitude: 106}}, places)
}

// AB3: one call per second for the whole application. A cache hit takes no place.
func TestOneCallPerSecondLeavesTheApplication(t *testing.T) {
	s := serve(t, answer(oneResult))
	c := client(t, s.url)

	first, err := c.Search(t.Context(), "satu")
	require.NoError(t, err)
	_, err = c.Search(t.Context(), "dua")
	require.Equal(t, http.StatusTooManyRequests, status(t, err))
	first[0].Label = "changed by the caller"
	again, err := c.Search(t.Context(), "satu")
	require.NoError(t, err)
	require.Equal(t, "Jalan Contoh, Jakarta", again[0].Label)
	require.Equal(t, int64(1), s.requests.Load())

	nextWindow()
	_, err = c.Search(t.Context(), "dua")
	require.NoError(t, err)
	require.Equal(t, int64(2), s.requests.Load())
}

func TestAnAnswerLives24HoursAndAFailureIsNotKept(t *testing.T) {
	var down atomic.Bool
	down.Store(true)
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		answer(oneResult)(w, r)
	})
	c := client(t, s.url)
	now := time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)
	c.SetNow(func() time.Time { return now })
	search := func() {
		t.Helper()
		_, err := c.Search(t.Context(), "satu")
		require.NoError(t, err)
	}

	_, err := c.Search(t.Context(), "satu")
	require.ErrorIs(t, err, geocode.ErrUnavailable)
	down.Store(false)
	nextWindow()
	search()
	now = now.Add(24*time.Hour - time.Second)
	search()
	require.Equal(t, int64(2), s.requests.Load())

	now = now.Add(time.Second)
	nextWindow()
	search()
	require.Equal(t, int64(3), s.requests.Load())
}

// The mutex of the cache never spans the network call (C02).
func TestAWaitingCallDoesNotBlockACacheHit(t *testing.T) {
	release := make(chan struct{})
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "lambat" {
			<-release
		}
		answer(oneResult)(w, r)
	})
	c := client(t, s.url)
	_, err := c.Search(t.Context(), "cepat")
	require.NoError(t, err)
	nextWindow()
	var slow sync.WaitGroup
	slow.Go(func() { _, _ = c.Search(t.Context(), "lambat") })
	defer slow.Wait()
	defer close(release)
	require.Eventually(t, func() bool { return s.requests.Load() == 2 }, 5*time.Second, 10*time.Millisecond)

	hit := make(chan error, 1)
	go func() {
		_, err := c.Search(t.Context(), "cepat")
		hit <- err
	}()

	select {
	case err := <-hit:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("a cache hit waits for the call of another person")
	}
}

// S03: neither the text nor the address with the text reaches a log line or an error.
func TestNoLogAndNoErrorHoldsTheSearchText(t *testing.T) {
	var lines bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&lines, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	const text = "zqtext"
	addresses := []string{"http://127.0.0.1:1"} // nothing listens there
	for _, handle := range []http.HandlerFunc{
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		answer(text),
		func(w http.ResponseWriter, _ *http.Request) { // the parse error of this header quotes it
			w.Header().Set("Location", "http://[::1/"+text)
			w.WriteHeader(http.StatusFound)
		},
	} {
		addresses = append(addresses, serve(t, handle).url)
	}
	unresolved := client(t, "https://search.example")
	unresolved.SetLookup(func(context.Context, string, string) ([]netip.Addr, error) { return nil, errors.New(text) })
	clients := []*geocode.Client{unresolved}
	for _, address := range addresses {
		clients = append(clients, client(t, address))
	}

	for _, c := range clients {
		_, err := c.Search(t.Context(), text)

		require.ErrorIs(t, err, geocode.ErrUnavailable)
		require.NotContains(t, err.Error(), text)
	}
	require.Equal(t, len(clients), strings.Count(lines.String(), "address search failed"))
	require.NotContains(t, lines.String(), text)
}
