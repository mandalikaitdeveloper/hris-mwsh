package httpserver

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/netip"
)

const (
	clientIPHeader        = "X-Client-Ip"
	webServerSecretHeader = "X-Web-Server-Secret" //nolint:gosec // the name of a header, not a secret
)

type clientAddrKey struct{}

// ClientAddress puts the address of the client into the context (ADR 0010). The web server calls the API for its
// users, so it sends their address. That address counts only with the secret of the web server: anybody else could
// name a new address for each attempt and pass the rate limit. The address is personal data, so no log holds it (S03).
func ClientAddress(secret string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(secret))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		addr := connectionAddr(r)
		// Hashes have one length, so the time of the compare tells nothing about the secret.
		given := sha256.Sum256([]byte(r.Header.Get(webServerSecretHeader)))
		if secret != "" && subtle.ConstantTimeCompare(given[:], want[:]) == 1 {
			if claimed, err := netip.ParseAddr(r.Header.Get(clientIPHeader)); err == nil {
				addr = claimed.Unmap().WithZone("")
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientAddrKey{}, addr)))
	})
}

// ClientAddr returns the address that ClientAddress chose. It is not valid without that middleware.
func ClientAddr(ctx context.Context) netip.Addr {
	addr, _ := ctx.Value(clientAddrKey{}).(netip.Addr)
	return addr
}

func connectionAddr(r *http.Request) netip.Addr {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return peer.Addr().Unmap().WithZone("")
}
