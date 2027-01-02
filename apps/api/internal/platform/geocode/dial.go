package geocode

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/netip"
	"syscall"
)

// resolve is the shape of net.Resolver.LookupNetIP.
type resolve func(ctx context.Context, network, host string) ([]netip.Addr, error)

// reason is a cause that we wrote ourselves, so a log line may hold its text.
type reason string

func (r reason) Error() string { return string(r) }

const errForbiddenAddress = reason("address not allowed")

// dial resolves the host, checks every address, and connects to a checked address. So a name cannot point the
// call at an internal host (S21).
func (c *Client) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := c.lookup(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, found := range addresses {
		if !c.allowed(found) {
			return nil, errForbiddenAddress
		}
	}
	var dialer net.Dialer
	err = reason("no address")
	for _, found := range addresses {
		var conn net.Conn
		// The next address of the same host, as the dialer of the standard library does. No call is repeated.
		if conn, err = dialer.DialContext(ctx, network, net.JoinHostPort(found.String(), port)); err == nil {
			return conn, nil
		}
	}
	return nil, err
}

// thisMachine is the rule of a setting that names this machine: the call stays on it.
func thisMachine(address netip.Addr) bool { return address.Unmap().IsLoopback() }

// public is the rule of every other setting.
func public(address netip.Addr) bool {
	address = address.Unmap()
	// The shared range of RFC 6598 is not public either, and some providers serve their metadata from it.
	shared := netip.PrefixFrom(netip.AddrFrom4([4]byte{100, 64, 0, 0}), 10)
	return address.IsGlobalUnicast() && !address.IsPrivate() && !shared.Contains(address)
}

// cause names a failure without the text of the error: that text can quote the address with the search text, or a
// header of the answer (S03).
func cause(err error) string {
	if ours, ok := errors.AsType[reason](err); ok {
		return ours.Error()
	}
	if timed, ok := errors.AsType[net.Error](err); ok && timed.Timeout() {
		return "timeout"
	}
	if number, ok := errors.AsType[syscall.Errno](err); ok {
		return number.Error()
	}
	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); ok {
		return "certificate not valid"
	}
	if _, ok := errors.AsType[*net.DNSError](err); ok {
		return "name not resolved"
	}
	return "request failed"
}
