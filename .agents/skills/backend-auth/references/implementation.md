# Sessions: Implementation

Planned module `internal/modules/auth`. `token.go`, `password.go`, and `repository.go` were compiled and tested on 2026-12-31. The
table and the
`Authenticator` below are a sketch: they wait for the open decisions.

| File | Owns |
|---|---|
| `internal/platform/actor/` | `Actor`, `Audience`, route groups, the function type `Authenticator` |
| `internal/platform/permission/` | the registry of keys (`rbac`) |
| `internal/modules/auth/token.go`, `password.go` | token and password functions |
| `internal/modules/auth/service.go` | sign-in, sign-out, revoke, the `Authenticator` |

`platform` does not import the module. `internal/app` passes `auths.Authenticate` to `actor.NewRoutes` (A03).

## `token.go`

```go
// Package auth holds the sign-in, the sessions, and the Authenticator of the route groups.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const tokenBytes = 32

// newToken returns the token for the client and the hash for the table. The token itself is never stored.
func newToken() (token string, hash []byte) {
	raw := make([]byte, tokenBytes)
	rand.Read(raw) // never fails: it stops the process when the system has no randomness (Go 1.24 and later)
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token)
}

// hashToken needs no salt and no slow hash: a token is 256 random bits, so nobody can guess it from the hash.
// The lookup compares hashes in an index, so its time tells nothing about the token.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
```

## `password.go`

```go
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	saltBytes = 16
	keyBytes  = 32
	// The limits refuse a damaged row that would cost the process its memory (KiB) or its CPU.
	maxMemory, maxTime, maxThreads = 256 * 1024, 10, 16
)

type argonParams struct {
	memory, time uint32
	threads      uint8
}

// current follows the second recommendation of RFC 9106: 64 MiB, 3 passes, 4 lanes.
var current = argonParams{memory: 64 * 1024, time: 3, threads: 4}

var errPasswordHash = errors.New("stored password hash is not valid")

// passwords limits the parallel hashes: each one takes 64 MiB (S22).
type passwords struct {
	slots chan struct{}
	dummy string
}

func newPasswords(parallel int) *passwords {
	p := &passwords{slots: make(chan struct{}, parallel)}
	p.dummy = encode(current, []byte("0123456789abcdef"), derive(current, "no account has this password", []byte("0123456789abcdef")))
	return p
}

func (p *passwords) hash(ctx context.Context, password string) (string, error) {
	if err := p.acquire(ctx); err != nil {
		return "", err
	}
	defer func() { <-p.slots }()
	salt := make([]byte, saltBytes)
	rand.Read(salt) // never fails
	return encode(current, salt, derive(current, password, salt)), nil
}

// verify checks the password. An empty stored hash means "no such account": it does the same work, so the time of
// the answer does not tell whether an account exists (S15). stale means that the hash has older parameters: after a
// correct password, the sign-in stores a new hash.
func (p *passwords) verify(ctx context.Context, password, stored string) (ok, stale bool, err error) {
	if err := p.acquire(ctx); err != nil {
		return false, false, err
	}
	defer func() { <-p.slots }()
	known := stored != ""
	if !known {
		stored = p.dummy
	}
	params, salt, want, err := decode(stored)
	if err != nil {
		return false, false, err
	}
	ok = subtle.ConstantTimeCompare(derive(params, password, salt), want) == 1 && known
	return ok, ok && params != current, nil
}

func (p *passwords) acquire(ctx context.Context) error {
	select {
	case p.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func derive(p argonParams, password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, p.time, p.memory, p.threads, keyBytes)
}

func encode(p argonParams, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.memory, p.time, p.threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

// decode reads the parameters from the text, so a change of current does not lock out an existing account.
func decode(stored string) (p argonParams, salt, key []byte, err error) {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return p, nil, nil, errPasswordHash
	}
	_, scanErr := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.time, &p.threads)
	exact := parts[3] == fmt.Sprintf("m=%d,t=%d,p=%d", p.memory, p.time, p.threads) // no text after the numbers
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	inLimits := p.memory >= 1 && p.memory <= maxMemory && p.time >= 1 && p.time <= maxTime &&
		p.threads >= 1 && p.threads <= maxThreads
	if scanErr != nil || saltErr != nil || keyErr != nil || !exact || !inLimits || len(key) != keyBytes {
		return p, nil, nil, errPasswordHash
	}
	return p, salt, key, nil
}
```

- One hash takes 64 MiB and some 100 ms. Start with 2 to 4 slots per process and measure on the server.
- To raise the parameters, change `current`. An old hash still verifies with its own parameters, and `stale` tells the sign-in to
  store a new one. Test both: an old hash signs in, and the stored text then has the new parameters.

## Session table (sketch)

```sql
-- Delete strategy: hard, by a schedule, after the end of the session. No company_id: a session belongs to an Account.
CREATE TABLE sessions (
    id           UUID PRIMARY KEY,
    account_id   UUID NOT NULL CONSTRAINT sessions_account_fk REFERENCES accounts (id),
    audience     TEXT NOT NULL CONSTRAINT sessions_audience_ck CHECK (audience IN ('hr', 'employee')),
    token_hash   BYTEA NOT NULL CONSTRAINT sessions_token_hash_ck CHECK (octet_length(token_hash) = 32),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    revoked_at   TIMESTAMPTZ,
    CONSTRAINT sessions_expires_ck CHECK (expires_at > created_at)
);
CREATE UNIQUE INDEX sessions_token_hash_uq ON sessions (token_hash);
CREATE INDEX sessions_account_idx ON sessions (account_id);
```

## Authenticator (sketch)

1. Read the session with one statement:
   `WHERE token_hash = @hash AND audience = @audience AND revoked_at IS NULL AND expires_at > now()`, joined with an active Account.
   Nothing → `apierror.Unauthenticated()`. The answer does not say why.
2. Audience `employee`: find the Company and the Employee of the Account. The policy hides `employees` until the Company is set,
   so this needs the
   link table and the second policy of ADR 0015 (proposed; its SQL was tested). Then check in `db.InCompany` that the Employee is
   active.
3. Audience `hr` with a claimed Company: check that the Account may work there → else `apierror.NotFound`. Load its keys for this
   Company.
4. Audience `hr` without a Company (Group operation): load the Group keys.
5. The session query is ready and tested. It also moves the idle time, at most once a minute, and never for a background read (S31):

```go
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
)

type session struct {
	ID, AccountID uuid.UUID
}

// liveSession finds the session of the token and moves its idle time, but not for a background read (S31).
// idle is the setting of the audience. An idle, ended, or foreign-audience session is unauthenticated.
func liveSession(ctx context.Context, tx pgx.Tx, c actor.Credentials, idle time.Duration) (session, error) {
	var s session
	err := tx.QueryRow(ctx, `
		SELECT id, account_id FROM sessions
		WHERE token_hash = $1 AND audience = $2 AND revoked_at IS NULL
		  AND expires_at > now() AND last_seen_at > now() - $3::interval`,
		hashToken(c.Token), string(c.Audience), idle).Scan(&s.ID, &s.AccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return session{}, apierror.Unauthenticated()
	}
	if err != nil {
		return session{}, fmt.Errorf("find session: %w", err)
	}
	if c.Background {
		return s, nil
	}
	// At most one write per minute and session.
	_, err = tx.Exec(ctx, `
		UPDATE sessions SET last_seen_at = now() WHERE id = $1 AND last_seen_at < now() - interval '1 minute'`, s.ID)
	if err != nil {
		return session{}, fmt.Errorf("move idle time: %w", err)
	}
	return s, nil
}

// sessionEnds reads both ends after liveSession moved the idle time, so a normal read returns the new idle end.
func sessionEnds(ctx context.Context, tx pgx.Tx, id uuid.UUID, idle time.Duration) (SessionEnds, error) {
	var ends SessionEnds
	err := tx.QueryRow(ctx, `SELECT expires_at, last_seen_at + $2::interval FROM sessions WHERE id = $1`, id, idle).
		Scan(&ends.ExpiresAt, &ends.IdleEndsAt)
	if err != nil {
		return SessionEnds{}, fmt.Errorf("read session ends: %w", err)
	}
	return ends, nil
}
```

The lifetime and the idle time are settings per audience; their values are an open decision. The test creates the table of the
sketch above;
`UPDATE (last_seen_at)` is one of its grants.

**The session answer (ADR 0019).** The sign-in, `GET /hr/session`, and `GET /me/session` all embed this type:

```go
package auth

import "time"

// SessionEnds is a part of the sign-in answer and of the session answer of both apps (ADR 0019).
// The session is over at the earlier of the two.
type SessionEnds struct {
	ExpiresAt  time.Time `json:"expires_at" doc:"Absolute end. Nothing extends it"`
	IdleEndsAt time.Time `json:"idle_ends_at" doc:"End without activity. A read without X-Background-Read moves it"`
}
```

- The web app warns 2 minutes before the earlier end. "Tetap Masuk" calls the session operation without `X-Background-Read`. That
  moves the idle end, and the
  answer holds the new one.
- With the mark, the same operation returns the ends and moves nothing. So a second tab can ask without keeping the session alive.
- Nothing moves the absolute end. In the last minutes before it, the warning cannot offer to stay: the person signs in again.
- Because of the limit of one write per minute, the idle end can be up to one minute older than the last click. The idle setting
  must be well above 3 minutes.

Steps 1 to 4 stay below a fixed number of statements (T09), because they run on every request.

## Sign-in

- Rate limit first: per client bucket and per account name (S15). Redis is down → refuse.
- A new password: at least 8 characters, better 15; allow 64 and more; no rule about character kinds and no forced change after a
  time. Refuse the
  3 000 most common ones, and names of the Company and the product (OWASP ASVS 5.0, 6.2.1 to 6.2.11). The owner sets the minimum.
- Log each attempt with its outcome code, the Account id when it exists, and the client bucket (S30).
- Read the Account, then `passwords.verify(ctx, password, stored)`. When it reports `stale`, store `hash(password)` in the same
  transaction as the session. Pass `""` for an unknown Account. Every failure is 401
  `invalid_credentials` with one text.
- Insert the session with the audience of the operation, write the audit entry, commit, answer with the token once.
- The web server keeps the token in its cookie (ADR 0010). A native app keeps it in the secure storage of the platform.
- The trusted client address comes with the secret of the web server; without the secret, use the address of the connection.

## Ending sessions

- Sign-out ends one session. A password change, a reset, a suspension of the Account, and "sign out everywhere" end all sessions
  of both
  audiences, in the transaction of the change.
- A lost phone: end the sessions with audience `employee` only.
- An actor cannot give a right that it does not hold, and cannot change its own Account in the HR area (S14).

## DTOs with a secret

```go
// Secret hides its value in every log and in %v (S03).
type Secret string

func (Secret) String() string       { return "[hidden]" }
func (Secret) GoString() string     { return "[hidden]" }
func (Secret) LogValue() slog.Value { return slog.StringValue("[hidden]") }

// MarshalText also covers a struct that holds a Secret: the JSON log handler encodes it without LogValue.
func (Secret) MarshalText() ([]byte, error) { return []byte("[hidden]"), nil }
```

A `Secret` still decodes from JSON as text. Convert it with `string(in.Password)` only at the call of the hash function.
