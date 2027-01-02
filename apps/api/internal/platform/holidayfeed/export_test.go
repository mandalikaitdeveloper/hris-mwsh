package holidayfeed

import (
	"context"
	"net/netip"
	"time"
)

// SetLookup replaces the name resolution, so a test can name an address that no real host has.
func (c *Client) SetLookup(lookup func(context.Context, string, string) ([]netip.Addr, error)) {
	c.national.lookup, c.calendar.lookup = lookup, lookup
}

// SetTimeout shortens the limit of one call.
func (c *Client) SetTimeout(timeout time.Duration) {
	c.national.http.Timeout, c.calendar.http.Timeout = timeout, timeout
}

// Timeouts are the limits of one call to each source.
func (c *Client) Timeouts() [2]time.Duration {
	return [2]time.Duration{c.national.http.Timeout, c.calendar.http.Timeout}
}

// PublicAddress is the rule for the addresses of a public host.
var PublicAddress = public
