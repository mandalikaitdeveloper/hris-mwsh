package company_test

import (
	"crypto/rand"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/ratelimit"
)

// newLimiter has a key of its own, so the counters of another run in the shared Redis do not count here.
func newLimiter(t *testing.T) *ratelimit.Limiter {
	t.Helper()
	settings, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(settings)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	return ratelimit.New(cache, key)
}
