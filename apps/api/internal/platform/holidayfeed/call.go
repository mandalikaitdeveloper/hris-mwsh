package holidayfeed

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"
)

// resolve is the shape of net.Resolver.LookupNetIP.
type resolve func(ctx context.Context, network, host string) ([]netip.Addr, error)

// reason is a cause that we wrote ourselves, so an error may hold its text.
type reason string

func (r reason) Error() string { return string(r) }

const (
	errForbiddenAddress = reason("address not allowed")
	errNotReadable      = reason("answer not readable")
)

// source is one outside system, with its checked address. Without an address it is off.
type source struct {
	address *url.URL
	allowed func(netip.Addr) bool // the rule for a resolved address
	http    *http.Client
	lookup  resolve
}

// newSource checks the setting of one source.
func newSource(variable, raw string) (*source, error) {
	s := &source{allowed: public, lookup: net.DefaultResolver.LookupNetIP}
	s.http = &http.Client{
		Timeout: callTimeout,
		// No proxy: a proxy would connect for us, and the check of the address would see the proxy only.
		Transport: &http.Transport{
			DialContext: s.dial, ForceAttemptHTTP2: true, IdleConnTimeout: time.Minute, MaxResponseHeaderBytes: maxHeader,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	if raw == "" {
		return s, nil
	}
	u, err := url.Parse(raw)
	// The parse error quotes the address with its password, so the text here is our own.
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New(variable + " is not a plain address with a host")
	}
	host := u.Hostname()
	local := host == "127.0.0.1" || host == "::1" || host == "localhost"
	if local {
		s.allowed = thisMachine
	}
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return nil, errors.New(variable + " is not an https address, or an http address of this machine")
	}
	// The check at the dial refuses such an address too. Here a wrong setting stops the start.
	if address, err := netip.ParseAddr(host); err == nil && !s.allowed(address) {
		return nil, errors.New(variable + " names an internal address")
	}
	s.address = u
	return s, nil
}

// fetch sends one GET to the address, or to a path below it, and returns the body of a 200 answer of at most maxBody
// bytes.
func (s *source) fetch(ctx context.Context, path ...string) ([]byte, error) {
	if s.address == nil {
		return nil, ErrOff
	}
	target := s.address
	for _, element := range path {
		target = target.JoinPath(url.PathEscape(element))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, failed(ctx, err)
	}
	response, err := s.http.Do(request)
	if err != nil {
		return nil, failed(ctx, err)
	}
	defer func() { _ = response.Body.Close() }() // the data is read
	if status := response.StatusCode; status != http.StatusOK {
		kind := ErrRefused
		if status == http.StatusTooManyRequests || status >= http.StatusInternalServerError {
			kind = ErrUnavailable
		}
		return nil, fmt.Errorf("%w: status %d", kind, status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil {
		return nil, failed(ctx, err)
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("%w: answer too large", ErrRefused)
	}
	return body, nil
}

// failed tells the end of the caller from a fault of the source.
func failed(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("ask holiday source: %w", ctx.Err())
	}
	return fmt.Errorf("%w: %s", ErrUnavailable, cause(err))
}

// cause names a failure without the text of the error: that text can quote the address, or a header of the answer.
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

// dial resolves the host, checks every address, and connects to a checked address. So a name cannot point the call at
// an internal host (S21).
func (s *source) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := s.lookup(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, found := range addresses {
		if !s.allowed(found) {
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
	// A prefix never holds an address with a zone, so the zone goes first.
	address = address.Unmap().WithZone("")
	return address.IsGlobalUnicast() && !address.IsPrivate() &&
		!slices.ContainsFunc(refusedRanges(), func(r netip.Prefix) bool { return r.Contains(address) })
}

// refusedRanges lists what the checks of netip let through, although it is not a public host.
func refusedRanges() []netip.Prefix {
	v4 := func(a, b byte, bits int) netip.Prefix { return netip.PrefixFrom(netip.AddrFrom4([4]byte{a, b}), bits) }
	v6 := func(start [16]byte, bits int) netip.Prefix { return netip.PrefixFrom(netip.AddrFrom16(start), bits) }
	return []netip.Prefix{
		v4(0, 0, 8),     // "this network"
		v4(100, 64, 10), // shared range of RFC 6598: some providers serve their metadata from it
		v4(240, 0, 4),   // reserved
		// The next ones carry an IPv4 address, so a translator can reach an internal host through them.
		v6([16]byte{}, 96),                             // ::/96, IPv4-compatible
		v6([16]byte{0x00, 0x64, 0xff, 0x9b}, 96),       // 64:ff9b::/96, NAT64
		v6([16]byte{0x00, 0x64, 0xff, 0x9b, 0, 1}, 48), // 64:ff9b:1::/48, local NAT64
		v6([16]byte{0x20, 0x02}, 16),                   // 2002::/16, 6to4
	}
}
