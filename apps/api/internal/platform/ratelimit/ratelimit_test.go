package ratelimit_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
	"sync/atomic"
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

// serverKey stands for RATE_LIMIT_KEY. It is not a secret.
var serverKey = []byte("test server key of thirty-two by")

func status(t *testing.T, err error) int {
	t.Helper()
	body, ok := errors.AsType[*apierror.ErrorBody](err)
	require.True(t, ok, err)
	return body.GetStatus()
}

func TestTheAttemptAboveTheLimitWaitsUntilTheWindowEnds(t *testing.T) {
	client, operation := cache(t)
	limiter := ratelimit.New(client, serverKey)
	key := limiter.NewKey(operation, "bds", "192.0.2.1")
	const window = 300 * time.Millisecond

	for range 3 {
		require.NoError(t, limiter.Allow(t.Context(), key, 3, window))
	}
	require.Equal(t, http.StatusTooManyRequests, status(t, limiter.Allow(t.Context(), key, 3, window)))
	require.NoError(t, limiter.Allow(t.Context(), limiter.NewKey(operation, "bds", "192.0.2.2"), 3, window),
		"another client is not blocked")

	require.Eventually(t, func() bool { return limiter.Allow(t.Context(), key, 3, window) == nil },
		5*time.Second, 50*time.Millisecond)
}

func TestNoSubjectReachesRedisAndEveryCounterEnds(t *testing.T) {
	client, operation := cache(t)

	limiter := ratelimit.New(client, serverKey)

	require.NoError(t, limiter.Allow(t.Context(), limiter.NewKey(operation, "zqname"), 3, time.Minute))

	keys, err := client.Keys(t.Context(), "ratelimit:"+operation+":*").Result()
	require.NoError(t, err)
	require.Len(t, keys, 1)
	require.NotContains(t, strings.ToLower(keys[0]), "zqname")
	// Three letters can be tried out, so no hash that anybody can compute without the server key is in Redis.
	for _, guess := range []string{"zqname", "6:zqname"} {
		sum := sha256.Sum256([]byte(guess))
		require.NotContains(t, keys[0], hex.EncodeToString(sum[:]))
	}
	left, err := client.PTTL(t.Context(), keys[0]).Result()
	require.NoError(t, err)
	require.Positive(t, left)
	require.LessOrEqual(t, left, time.Minute)
}

func TestTwoServerKeysGiveTwoCounters(t *testing.T) {
	client, operation := cache(t)
	one := ratelimit.New(client, serverKey)
	two := ratelimit.New(client, []byte("another server key of thirty-two"))

	require.NoError(t, one.Allow(t.Context(), one.NewKey(operation, "bds"), 1, time.Minute))
	require.NoError(t, two.Allow(t.Context(), two.NewKey(operation, "bds"), 1, time.Minute))

	keys, err := client.Keys(t.Context(), "ratelimit:"+operation+":*").Result()
	require.NoError(t, err)
	require.Len(t, keys, 2)
}

func TestSubjectsDoNotRunIntoEachOther(t *testing.T) {
	limiter := ratelimit.New(nil, serverKey)

	require.NotEqual(t, limiter.NewKey("op", "ab", "c"), limiter.NewKey("op", "a", "bc"))
	require.NotEqual(t, limiter.NewKey("op", "a"), limiter.NewKey("other", "a"))
	first := limiter.NewKey("op", "a", "b")
	require.Equal(t, first, limiter.NewKey("op", "a", "b"), "the same subject counts in the same place")
}

func TestAnUnreachableRedisAnswers503(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialerRetries: 1})
	t.Cleanup(func() { require.NoError(t, client.Close()) })

	limiter := ratelimit.New(client, serverKey)

	err := limiter.Allow(t.Context(), limiter.NewKey("sign-in", "bds"), 3, time.Minute)

	require.Equal(t, http.StatusServiceUnavailable, status(t, err))
	require.NotContains(t, err.Error(), "127.0.0.1")
}

func TestAReservedPlaceThatComesBackCountsForNothing(t *testing.T) {
	client, operation := cache(t)
	limiter := ratelimit.New(client, serverKey)
	key := limiter.NewKey(operation, "bds")

	for range 10 {
		require.NoError(t, limiter.Reserve(t.Context(), key, 3, time.Minute))
		limiter.Refund(t.Context(), key)
	}
	for range 3 {
		require.NoError(t, limiter.Reserve(t.Context(), key, 3, time.Minute))
	}
	require.Equal(t, http.StatusTooManyRequests, status(t, limiter.Reserve(t.Context(), key, 3, time.Minute)))

	// A refused attempt took no place, so one refund opens exactly one.
	limiter.Refund(t.Context(), key)
	require.NoError(t, limiter.Reserve(t.Context(), key, 3, time.Minute))
	require.Equal(t, http.StatusTooManyRequests, status(t, limiter.Reserve(t.Context(), key, 3, time.Minute)))
}

func TestParallelReservationsNeverPassTheLimit(t *testing.T) {
	client, operation := cache(t)
	limiter := ratelimit.New(client, serverKey)
	key := limiter.NewKey(operation, "bds")
	var taken atomic.Int64
	var group sync.WaitGroup

	for range 30 {
		group.Go(func() {
			if limiter.Reserve(t.Context(), key, 5, time.Minute) == nil {
				taken.Add(1)
			}
		})
	}
	group.Wait()

	require.Equal(t, int64(5), taken.Load())
}

func TestAReservationEndsWithItsWindowAndARefundAfterItAddsNoKey(t *testing.T) {
	client, operation := cache(t)
	limiter := ratelimit.New(client, serverKey)
	key := limiter.NewKey(operation, "bds")
	const window = 100 * time.Millisecond

	require.NoError(t, limiter.Reserve(t.Context(), key, 1, window))
	require.Eventually(t, func() bool {
		keys, err := client.Keys(t.Context(), "ratelimit:"+operation+":*").Result()
		return err == nil && len(keys) == 0
	}, 5*time.Second, 20*time.Millisecond)
	limiter.Refund(t.Context(), key)

	keys, err := client.Keys(t.Context(), "ratelimit:"+operation+":*").Result()
	require.NoError(t, err)
	require.Empty(t, keys, "a counter below zero with no end would give free attempts for ever")
}

func TestAReservationWithoutRedisAnswers503(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialerRetries: 1})
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	limiter := ratelimit.New(client, serverKey)

	err := limiter.Reserve(t.Context(), limiter.NewKey("sign-in", "bds"), 3, time.Minute)

	require.Equal(t, http.StatusServiceUnavailable, status(t, err))
}

func TestAnIPv6ClientCountsAsItsNetwork(t *testing.T) {
	bucket := func(addr string) string { return ratelimit.ClientBucket(netip.MustParseAddr(addr)) }

	require.Equal(t, bucket("2001:db8:1:2::1"), bucket("2001:db8:1:2:ffff::9"))
	require.NotEqual(t, bucket("2001:db8:1:2::1"), bucket("2001:db8:1:3::1"))
	require.Equal(t, "192.0.2.1", bucket("::ffff:192.0.2.1"))
}
