package geocode

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The refusal comes before any connection, so these tests need no network.
func TestOneForbiddenAddressRefusesTheWholeHost(t *testing.T) {
	for name, check := range map[string]struct {
		setting string
		found   []string
	}{
		"internal behind a public one": {"https://search.example", []string{"203.0.113.7", "10.0.0.5"}},
		"metadata address":             {"https://search.example", []string{"169.254.169.254"}},
		"this machine, public setting": {"https://search.example", []string{"127.0.0.1"}},
		"public, setting of a machine": {"http://localhost:1", []string{"203.0.113.7"}},
	} {
		t.Run(name, func(t *testing.T) {
			c, err := New(Config{URL: check.setting, UserAgent: "contoh-app/1.0"}, nil)
			require.NoError(t, err)
			c.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
				found := make([]netip.Addr, len(check.found))
				for i, address := range check.found {
					found[i] = netip.MustParseAddr(address)
				}
				return found, nil
			}
			// A missing check would try to connect, and this limit then ends the try.
			ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancel()

			_, err = c.dial(ctx, "tcp", "search.example:443")

			require.ErrorIs(t, err, errForbiddenAddress)
		})
	}
}

// C04: one call ends after 5 seconds.
func TestOneCallHasATimeLimit(t *testing.T) {
	c, err := New(Config{}, nil)
	require.NoError(t, err)

	require.Equal(t, 5*time.Second, c.http.Timeout)
}
