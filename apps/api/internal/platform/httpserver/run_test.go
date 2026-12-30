package httpserver_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/httpserver"
)

func TestReadinessFollowsTheDependenciesAndHidesTheCause(t *testing.T) {
	var broken error
	mux := http.NewServeMux()
	httpserver.AddHealth(mux, map[string]httpserver.Check{"cache": func(context.Context) error { return broken }})
	status := func(path string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		return w.Code, w.Body.String()
	}

	code, _ := status("/health/ready")
	require.Equal(t, http.StatusNoContent, code)

	broken = errors.New("dial zqzq: refused")
	code, body := status("/health/ready")
	require.Equal(t, http.StatusServiceUnavailable, code)
	require.NotContains(t, body, "zqzq")
	code, _ = status("/health")
	require.Equal(t, http.StatusNoContent, code, "liveness does not depend on a dependency")
}

func TestAStopTurnsTheProbeRedAndServesForTheDrainTime(t *testing.T) {
	addr := freeAddr(t)
	mux := http.NewServeMux()
	probe := httpserver.AddHealth(mux, nil)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- httpserver.Run(ctx, addr, mux, probe, time.Second) }()

	status := func() int {
		r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/health/ready", nil)
		require.NoError(t, err)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			return 0
		}
		require.NoError(t, res.Body.Close())
		return res.StatusCode
	}
	require.Eventually(t, func() bool { return status() == http.StatusNoContent }, 5*time.Second, 10*time.Millisecond)

	stop()

	require.Eventually(t, func() bool { return status() == http.StatusServiceUnavailable }, time.Second, 10*time.Millisecond)
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
}

func TestRunReportsAnAddressThatIsInUse(t *testing.T) {
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, listener.Close()) })
	mux := http.NewServeMux()

	err = httpserver.Run(t.Context(), listener.Addr().String(), mux, httpserver.AddHealth(mux, nil), 0)

	require.ErrorContains(t, err, "serve")
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()
	require.NoError(t, listener.Close())
	return addr
}
