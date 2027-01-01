package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"hris/api/internal/platform/apierror"
)

// Check is one dependency of the readiness probe.
type Check func(ctx context.Context) error

// Probe tells the proxy whether this process takes new requests.
type Probe struct {
	stopping atomic.Bool
}

// AddHealth registers the two probes. They are not part of the contract.
func AddHealth(mux *http.ServeMux, checks map[string]Check) *Probe {
	probe := &Probe{}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if probe.stopping.Load() {
			WriteError(w, r, apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable, "Layanan sedang berhenti."))
			return
		}
		for name, check := range checks {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			err := check(ctx)
			cancel()
			if err != nil {
				slog.WarnContext(r.Context(), "not ready", "dependency", name, "error", err)
				WriteError(w, r, apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable, "Layanan belum siap."))
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return probe
}
