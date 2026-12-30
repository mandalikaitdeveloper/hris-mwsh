package ratelimit_test

import (
	"errors"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/ratelimit"
)

// cache is Redis index 7. Each test uses its own random operation name, so no test sees the keys of another.
func cache(t *testing.T) (*redis.Client, string) {
	t.Helper()
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	if err != nil {
		t.Fatal("REDIS_TEST_URL is not set or not valid") // the cause can quote the password
	}
	client := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return client, "test-" + uuid.NewV7().String()
}

func status(t *testing.T, err error) int {
	t.Helper()
	body, ok := errors.AsType[*apierror.ErrorBody](err)
	require.True(t, ok, err)
	return body.GetStatus()
}

func TestTheAttemptAboveTheLimitWaitsUntilTheWindowEnds(t *testing.T) {
	client, operation := cache(t)
	limiter := ratelimit.New(client)
	key := ratelimit.NewKey(operation, "bds", "192.0.2.1")
	const window = 300 * time.Millisecond

	for range 3 {
		require.NoError(t, limiter.Allow(t.Context(), key, 3, window))
	}
	require.Equal(t, http.StatusTooManyRequests, status(t, limiter.Allow(t.Context(), key, 3, window)))
	require.NoError(t, limiter.Allow(t.Context(), ratelimit.NewKey(operation, "bds", "192.0.2.2"), 3, window),
		"another client is not blocked")

	require.Eventually(t, func() bool { return limiter.Allow(t.Context(), key, 3, window) == nil },
		5*time.Second, 50*time.Millisecond)
}

func TestNoSubjectReachesRedisAndEveryCounterEnds(t *testing.T) {
	client, operation := cache(t)

	require.NoError(t, ratelimit.New(client).Allow(t.Context(), ratelimit.NewKey(operation, "zqname"), 3, time.Minute))

	keys, err := client.Keys(t.Context(), "ratelimit:"+operation+":*").Result()
	require.NoError(t, err)
	require.Len(t, keys, 1)
	require.NotContains(t, strings.ToLower(keys[0]), "zqname")
	left, err := client.PTTL(t.Context(), keys[0]).Result()
	require.NoError(t, err)
	require.Positive(t, left)
	require.LessOrEqual(t, left, time.Minute)
}

func TestSubjectsDoNotRunIntoEachOther(t *testing.T) {
	require.NotEqual(t, ratelimit.NewKey("op", "ab", "c"), ratelimit.NewKey("op", "a", "bc"))
	require.NotEqual(t, ratelimit.NewKey("op", "a"), ratelimit.NewKey("other", "a"))
	first := ratelimit.NewKey("op", "a", "b")
	require.Equal(t, first, ratelimit.NewKey("op", "a", "b"), "the same subject counts in the same place")
}

func TestAnUnreachableRedisAnswers503(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialerRetries: 1})
	t.Cleanup(func() { require.NoError(t, client.Close()) })

	err := ratelimit.New(client).Allow(t.Context(), ratelimit.NewKey("sign-in", "bds"), 3, time.Minute)

	require.Equal(t, http.StatusServiceUnavailable, status(t, err))
	require.NotContains(t, err.Error(), "127.0.0.1")
}

func TestAnIPv6ClientCountsAsItsNetwork(t *testing.T) {
	bucket := func(addr string) string { return ratelimit.ClientBucket(netip.MustParseAddr(addr)) }

	require.Equal(t, bucket("2001:db8:1:2::1"), bucket("2001:db8:1:2:ffff::9"))
	require.NotEqual(t, bucket("2001:db8:1:2::1"), bucket("2001:db8:1:3::1"))
	require.Equal(t, "192.0.2.1", bucket("::ffff:192.0.2.1"))
}
