package holidayfeed_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/holidayfeed"
)

// source is a local server that counts its connections and its requests.
type source struct {
	url                   string
	connections, requests atomic.Int64
}

func serve(t *testing.T, handle http.HandlerFunc) *source {
	t.Helper()
	s := &source{}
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

// client asks one address for both sources.
func client(t *testing.T, address string) *holidayfeed.Client {
	t.Helper()
	c, err := holidayfeed.New(holidayfeed.Config{NationalURL: address, CalendarURL: address})
	require.NoError(t, err)
	return c
}

// calls are the two functions that send a request. Each guard of the connection holds for both.
var calls = map[string]func(context.Context, *holidayfeed.Client) error{
	"national": func(ctx context.Context, c *holidayfeed.Client) error {
		_, err := c.National(ctx, 2027)
		return err
	},
	"calendar": func(ctx context.Context, c *holidayfeed.Client) error {
		_, err := c.Public(ctx, 2027)
		return err
	},
}

func TestEachSourceIsAskedAtItsAddress(t *testing.T) {
	var got []string
	s := serve(t, func(_ http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.EscapedPath())
	})
	c, err := holidayfeed.New(holidayfeed.Config{
		NationalURL: s.url + "/api/v3",
		CalendarURL: s.url + "/ical/id.contoh%23holiday%40group.example/public/basic.ics",
	})
	require.NoError(t, err)

	for _, name := range []string{"national", "calendar"} {
		require.ErrorIs(t, calls[name](t.Context(), c), holidayfeed.ErrRefused) // the body is empty
	}

	require.Equal(t, []string{
		"GET /api/v3/PublicHolidays/2027/ID", "GET /ical/id.contoh%23holiday%40group.example/public/basic.ics",
	}, got)
}

func TestASourceWithoutItsAddressIsOff(t *testing.T) {
	s := serve(t, answer(""))
	for off, config := range map[string]holidayfeed.Config{
		"national": {CalendarURL: s.url}, "calendar": {NationalURL: s.url},
	} {
		c, err := holidayfeed.New(config)
		require.NoError(t, err)
		for name, call := range calls {
			if name == off {
				require.ErrorIs(t, call(t.Context(), c), holidayfeed.ErrOff)
			} else {
				require.ErrorIs(t, call(t.Context(), c), holidayfeed.ErrRefused, "the other source still answers")
			}
		}
	}
}

// AB8: no second request follows a redirect.
func TestTheClientFollowsNoRedirect(t *testing.T) {
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			target := serve(t, answer(""))
			s := serve(t, func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, target.url, http.StatusFound)
			})

			err := call(t.Context(), client(t, s.url))

			require.ErrorIs(t, err, holidayfeed.ErrRefused)
			require.ErrorContains(t, err, "status 302")
			require.Equal(t, int64(1), s.requests.Load())
			require.Zero(t, target.connections.Load())
		})
	}
}

// S21: the setting decides which addresses its host may have. One forbidden address refuses the whole host.
func TestAHostWithAForbiddenAddressGetsNoConnection(t *testing.T) {
	s := serve(t, answer(""))
	port := s.url[strings.LastIndex(s.url, ":"):]
	for name, test := range map[string]struct {
		setting string
		found   []string
	}{
		"this machine":                 {"https://libur.example" + port, []string{"127.0.0.1"}},
		"a mapped address":             {"https://libur.example" + port, []string{"::ffff:127.0.0.1"}},
		"internal behind a public one": {"https://libur.example" + port, []string{"203.0.113.7", "10.0.0.5"}},
		"metadata":                     {"https://libur.example" + port, []string{"169.254.169.254"}},
		"public, for this machine":     {"http://localhost" + port, []string{"203.0.113.7"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := client(t, test.setting)
			c.SetTimeout(200 * time.Millisecond) // ends the try of a broken check
			c.SetLookup(func(context.Context, string, string) ([]netip.Addr, error) {
				found := make([]netip.Addr, len(test.found))
				for i, address := range test.found {
					found[i] = netip.MustParseAddr(address)
				}
				return found, nil
			})

			for _, call := range calls {
				err := call(t.Context(), c)
				require.ErrorIs(t, err, holidayfeed.ErrUnavailable)
				require.ErrorContains(t, err, "address not allowed")
			}
		})
	}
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
		require.False(t, holidayfeed.PublicAddress(netip.MustParseAddr(address)), address)
	}
	for _, address := range []string{"203.0.113.7", "100.128.0.1", "1.0.0.1", "2001:db8::1", "2003::1"} {
		require.True(t, holidayfeed.PublicAddress(netip.MustParseAddr(address)), address)
	}
}

func TestAWrongSettingIsRefusedAndNotQuoted(t *testing.T) {
	for name, address := range map[string]string{
		"http to another machine": "http://zqhost.example",
		"a private address":       "https://10.0.0.5/zqhost",
		"a metadata address":      "https://169.254.169.254/zqhost",
		"a translated address":    "https://[64:ff9b::a00:5]/zqhost",
		"another scheme":          "ftp://zqhost.example",
		"no host":                 "https:///zqhost",
		"a port without a host":   "https://:443/zqhost",
		"no scheme":               "zqhost.example",
		"a password":              "https://user:zqhost@libur.example",
		"a query":                 "https://libur.example?key=zqhost",
		"a fragment":              "https://libur.example#zqhost",
		"a broken address":        "https://zqhost:%zz@libur.example",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := holidayfeed.New(holidayfeed.Config{NationalURL: address, CalendarURL: address})

			require.Error(t, err)
			require.Regexp(t, "(?m)^HOLIDAY_NATIONAL_URL ", err.Error())
			require.Regexp(t, "(?m)^HOLIDAY_CALENDAR_URL ", err.Error())
			require.NotContains(t, err.Error(), "zqhost") // S04
		})
	}
}

// J05: a later try can help after 429 and 5xx. Any other status is an answer that we do not accept.
func TestAStatusSaysWhetherALaterTryCanHelp(t *testing.T) {
	for status, want := range map[int]error{
		http.StatusTooManyRequests: holidayfeed.ErrUnavailable, http.StatusInternalServerError: holidayfeed.ErrUnavailable,
		http.StatusServiceUnavailable: holidayfeed.ErrUnavailable, http.StatusNotFound: holidayfeed.ErrRefused,
		http.StatusNoContent: holidayfeed.ErrRefused, http.StatusForbidden: holidayfeed.ErrRefused,
	} {
		s := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
		for _, call := range calls {
			require.ErrorIs(t, call(t.Context(), client(t, s.url)), want, status)
		}
	}
}

// C04: a source that never ends its answer does not hold the job.
func TestASlowSourceEndsAtTheTimeLimit(t *testing.T) {
	s := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	})
	c := client(t, s.url)
	require.Equal(t, [2]time.Duration{10 * time.Second, 10 * time.Second}, c.Timeouts())
	c.SetTimeout(50 * time.Millisecond)

	for _, call := range calls {
		err := call(t.Context(), c)
		require.ErrorIs(t, err, holidayfeed.ErrUnavailable)
		require.ErrorContains(t, err, "timeout")
	}
}

// C07: the end of the caller is its own error, not a fault of the source.
func TestTheEndOfTheCallerEndsTheCall(t *testing.T) {
	s := serve(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	for _, call := range calls {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		err := call(ctx, client(t, s.url))
		cancel()
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.NotErrorIs(t, err, holidayfeed.ErrUnavailable)
	}
}

// S03: an error of the transport quotes the address, and ours does not.
func TestAFailedCallDoesNotQuoteTheAddress(t *testing.T) {
	s := serve(t, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	for _, call := range calls {
		err := call(t.Context(), client(t, s.url+"/zqpath"))
		require.ErrorIs(t, err, holidayfeed.ErrUnavailable)
		require.NotContains(t, err.Error(), "zqpath")
		require.NotContains(t, err.Error(), "127.0.0.1")
	}
}
