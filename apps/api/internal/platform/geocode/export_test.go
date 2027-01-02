package geocode

import (
	"context"
	"net/netip"
	"time"
)

// SetLookup replaces the name resolution, so a test can name an address that no real host has.
func (c *Client) SetLookup(lookup func(context.Context, string, string) ([]netip.Addr, error)) {
	c.lookup = lookup
}

// SetTimeout shortens the limit of one call.
func (c *Client) SetTimeout(timeout time.Duration) { c.http.Timeout = timeout }

// SetNow moves the clock of the cache.
func (c *Client) SetNow(now func() time.Time) { c.cache.now = now }

// Public is the rule for the addresses of a public host.
var Public = public
