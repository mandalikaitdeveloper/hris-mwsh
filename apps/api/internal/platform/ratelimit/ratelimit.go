// Package ratelimit counts attempts in fixed windows in Redis (S15).
package ratelimit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"time"

	"github.com/redis/go-redis/v9"

	"hris/api/internal/platform/apierror"
)

// The expiry is set with the first count in one step, so a crash never leaves a counter without an end.
var countScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return count`)

// reserveScript takes a place only while one is free, so a refused attempt never fills the counter further.
var reserveScript = redis.NewScript(`
if tonumber(redis.call('GET', KEYS[1]) or '0') >= tonumber(ARGV[1]) then return 0 end
if redis.call('INCR', KEYS[1]) == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[2]) end
return 1`)

// refundScript gives a place back only while the window lives: a new key would have no end.
var refundScript = redis.NewScript(`
if tonumber(redis.call('GET', KEYS[1]) or '0') > 0 then redis.call('DECR', KEYS[1]) end
return 0`)

// Key names one counter. Only NewKey makes it, so no name of a person reaches Redis (S03).
type Key struct{ value string }

// Limiter allows a number of attempts per window.
type Limiter struct {
	redis     *redis.Client
	serverKey []byte
}

// New takes the server key of the subject hashes (RATE_LIMIT_KEY). A name has three letters, so without the key
// anybody who reads Redis could try all of them.
func New(client *redis.Client, serverKey []byte) *Limiter {
	return &Limiter{redis: client, serverKey: slices.Clone(serverKey)}
}

// NewKey keeps the operation readable and hashes the subject: a name, a client bucket, or both.
func (l *Limiter) NewKey(operation string, subject ...string) Key {
	hash := hmac.New(sha256.New, l.serverKey)
	for _, part := range subject {
		// The length keeps ("ab", "c") apart from ("a", "bc"). A hash never returns a write error.
		_, _ = fmt.Fprintf(hash, "%d:%s", len(part), part)
	}
	return Key{value: "ratelimit:" + operation + ":" + hex.EncodeToString(hash.Sum(nil))}
}

// Allow counts one attempt and returns rate_limited above the limit.
// An unreachable Redis returns unavailable: a sign-in then fails closed.
func (l *Limiter) Allow(ctx context.Context, key Key, limit int64, window time.Duration) error {
	count, err := countScript.Run(ctx, l.redis, []string{key.value}, window.Milliseconds()).Int64()
	if err != nil {
		// The answer is fixed, so the cause is logged here, its only place (E04, E05).
		slog.ErrorContext(ctx, "rate limit unavailable", "request_id", apierror.RequestID(ctx), "error", err)
		return apierror.Overloaded()
	}
	if count > limit {
		return apierror.RateLimited()
	}
	return nil
}

// Reserve takes one of the places of a window before an attempt, and returns rate_limited when none is free. A
// caller that counts failures only gives the place back with Refund. Taking it first means that parallel attempts
// cannot all pass the check before one of them is counted.
// An unreachable Redis returns unavailable.
func (l *Limiter) Reserve(ctx context.Context, key Key, limit int64, window time.Duration) error {
	taken, err := reserveScript.Run(ctx, l.redis, []string{key.value}, limit, window.Milliseconds()).Int64()
	if err != nil {
		slog.ErrorContext(ctx, "rate limit unavailable", "request_id", apierror.RequestID(ctx), "error", err)
		return apierror.Overloaded()
	}
	if taken == 0 {
		return apierror.RateLimited()
	}
	return nil
}

// Refund gives back a place that Reserve took. A failure is logged and changes no answer: the place then counts
// until the window ends.
func (l *Limiter) Refund(ctx context.Context, key Key) {
	// The attempt is over also when the client left, so the refund does not end with the request.
	if err := refundScript.Run(context.WithoutCancel(ctx), l.redis, []string{key.value}).Err(); err != nil {
		slog.WarnContext(ctx, "rate limit refund failed", "request_id", apierror.RequestID(ctx), "error", err)
	}
}

// ClientBucket is the key part of a client address. An IPv6 client controls a whole /64, so the /64 counts.
func ClientBucket(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return "unknown"
	}
	return prefix.String()
}
