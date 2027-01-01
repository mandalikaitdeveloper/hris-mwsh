package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/httpserver"
)

// The address counts in the rate limit, so a caller that is not the web server must not choose it (ADR 0010).
func TestTheClientAddressOfAHeaderCountsOnlyWithTheWebServerSecret(t *testing.T) {
	const connection = "198.51.100.9:51000"
	secret := strings.Repeat("s", 32)

	for _, test := range []struct {
		name, configured, given, address, want string
	}{
		{"the right secret", secret, secret, "203.0.113.7", "203.0.113.7"},
		{"an IPv6 address", secret, secret, "2001:db8::1", "2001:db8::1"},
		{"a mapped IPv4 address", secret, secret, "::ffff:203.0.113.7", "203.0.113.7"},
		{"a wrong secret", secret, strings.Repeat("x", 32), "203.0.113.7", "198.51.100.9"},
		{"a shorter secret", secret, secret[:31], "203.0.113.7", "198.51.100.9"},
		{"no secret header", secret, "", "203.0.113.7", "198.51.100.9"},
		{"a bad address", secret, secret, "203.0.113.7, 10.0.0.1", "198.51.100.9"},
		{"no address", secret, secret, "", "198.51.100.9"},
		{"no secret is configured", "", "", "203.0.113.7", "198.51.100.9"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var got string
			handler := httpserver.ClientAddress(test.configured, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = httpserver.ClientAddr(r.Context()).String()
			}))
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			r.RemoteAddr = connection
			if test.given != "" {
				r.Header.Set("X-Web-Server-Secret", test.given)
			}
			if test.address != "" {
				r.Header.Set("X-Client-Ip", test.address)
			}

			handler.ServeHTTP(httptest.NewRecorder(), r)

			require.Equal(t, test.want, got)
		})
	}
}

func TestAContextWithoutTheMiddlewareHasNoClientAddress(t *testing.T) {
	require.False(t, httpserver.ClientAddr(t.Context()).IsValid())
}
