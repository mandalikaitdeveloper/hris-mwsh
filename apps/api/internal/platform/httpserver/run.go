package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// stopLimit is the time that running requests get. The supervisor must wait longer.
const stopLimit = 40 * time.Second

// Run serves until ctx ends. Then the readiness probe turns red, the server still answers for the drain time, so the
// proxy can send new requests elsewhere, and at last the running requests finish. Without a proxy, drain is 0.
func Run(ctx context.Context, addr string, handler http.Handler, probe *Probe, drain time.Duration) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }() // ends with Shutdown below
	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	probe.stopping.Store(true)
	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-time.After(drain):
	}
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopLimit)
	defer cancel()
	if err := server.Shutdown(stopCtx); err != nil {
		return fmt.Errorf("stop server: %w", errors.Join(err, server.Close()))
	}
	return nil
}
