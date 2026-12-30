# SSE: API

PostgreSQL `NOTIFY` → one listener per API process → the open streams of that process. The code was compiled and run on
2026-12-30 with Go 1.27, pgx 5.14, and Huma 2.41 on a real PostgreSQL. The package is `internal/platform/live` (planned).

The hub sends no content, only "something changed". So many events become one signal, and a lost event costs one extra read.

## Hub

```go
// Package live tells open streams that a record changed. An event never carries data.
package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	channel     = "live"
	maxPerLogin = 4
)

// ErrTooManyStreams means that the session already has all its streams.
var ErrTooManyStreams = errors.New("live: too many streams for this session")

// Topic names one record. It is also the payload of the notification.
type Topic struct {
	Kind      string    `json:"kind"`
	CompanyID uuid.UUID `json:"company_id"`
	ID        uuid.UUID `json:"id"`
}

// Notify announces a change. PostgreSQL sends it only when tx commits.
func Notify(ctx context.Context, tx pgx.Tx, topic Topic) error {
	payload, err := json.Marshal(topic)
	if err != nil {
		return fmt.Errorf("live: encode topic: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT pg_notify($1, $2)", channel, string(payload)); err != nil {
		return fmt.Errorf("live: notify: %w", err)
	}
	return nil
}

// Stream is one open connection of a browser.
type Stream struct {
	topic   Topic
	session uuid.UUID
	changed chan struct{} // capacity 1: many events become one signal
}

// Hub connects one database listener with every open stream of this process.
type Hub struct {
	mu      sync.Mutex
	streams map[*Stream]struct{}
	logins  map[uuid.UUID]int
	stop    chan struct{}
	once    sync.Once
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{streams: map[*Stream]struct{}{}, logins: map[uuid.UUID]int{}, stop: make(chan struct{})}
}

// Close ends every stream. Pass it to http.Server.RegisterOnShutdown.
func (h *Hub) Close() { h.once.Do(func() { close(h.stop) }) }

// Open takes a place for one stream. The caller must call release.
func (h *Hub) Open(session uuid.UUID, topic Topic) (s *Stream, release func(), err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.logins[session] >= maxPerLogin {
		return nil, nil, ErrTooManyStreams
	}
	s = &Stream{topic: topic, session: session, changed: make(chan struct{}, 1)}
	h.logins[session]++
	h.streams[s] = struct{}{}
	return s, sync.OnceFunc(func() { h.remove(s) }), nil
}

func (h *Hub) remove(s *Stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.streams, s)
	if h.logins[s.session]--; h.logins[s.session] <= 0 {
		delete(h.logins, s.session)
	}
}

// signal wakes the streams that match. A nil topic wakes all of them.
func (h *Hub) signal(topic *Topic) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.streams {
		if topic != nil && s.topic != *topic {
			continue
		}
		select {
		case s.changed <- struct{}{}:
		default: // a signal already waits
		}
	}
}

// Listen forwards notifications until ctx ends. It connects again after each error.
func (h *Hub) Listen(ctx context.Context, databaseURL string, log *slog.Logger) {
	for ctx.Err() == nil {
		if err := h.forward(ctx, databaseURL); err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "live: listener lost, connecting again", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

func (h *Hub) forward(ctx context.Context, databaseURL string) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = conn.Close(closeCtx) // the connection is already lost or no longer needed
	}()
	if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	h.signal(nil) // events during the gap are lost, so every client reads once
	for {
		note, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("wait: %w", err)
		}
		var topic Topic
		if err := json.Unmarshal([]byte(note.Payload), &topic); err != nil {
			continue // not our payload
		}
		h.signal(&topic)
	}
}
```

- Call `Notify` in the transaction that writes the change. A rollback announces nothing. The payload holds ids only, and
  PostgreSQL refuses 8000 bytes or more.
- A job announces once per chunk, not once per row.
- The listener has its own connection, outside the pool, for the life of the process. Count it (`docs/conventions/operations.md`).
  `LISTEN` needs a direct connection, not a pooler in transaction mode.
- `internal/app` starts `Listen` with the context of the process, and registers `server.RegisterOnShutdown(hub.Close)`.
  Without it, `Shutdown` waits for the open streams until its limit.
- A new stream over the limit is refused. Never end an old one: its browser would connect again and push out the next one.

## Stream

```go
package live

import (
	"context"
	"io"
	"net/http"
	"time"
)

const (
	maxLife      = 15 * time.Minute
	sessionCheck = 25 * time.Second
	keepAlive    = 15 * time.Second
	writeWait    = 10 * time.Second
)

// Serve writes the stream until the client leaves, the session ends, or the server stops.
func (h *Hub) Serve(ctx context.Context, w http.ResponseWriter, s *Stream, valid func(context.Context) bool) {
	ctx, cancel := context.WithTimeout(ctx, maxLife)
	defer cancel()

	head := w.Header()
	head.Set("Content-Type", "text/event-stream")
	head.Set("Cache-Control", "no-store")
	head.Set("X-Accel-Buffering", "no")

	rc := http.NewResponseController(w)
	send := func(text string) bool {
		// A server WriteTimeout would cut the stream, so each write sets its own deadline.
		if err := rc.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
			return false
		}
		if _, err := io.WriteString(w, text); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !send(": open\n\n") {
		return
	}

	alive, check := time.NewTicker(keepAlive), time.NewTicker(sessionCheck)
	defer alive.Stop()
	defer check.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.stop:
			return
		case <-check.C:
			if !valid(ctx) {
				return
			}
		case <-alive.C:
			if !send(": ping\n\n") {
				return
			}
		case <-s.changed:
			if !send("data: changed\n\n") {
				return
			}
		}
	}
}
```

The middleware chain must pass `Flush` and `SetWriteDeadline`. A wrapper of the `http.ResponseWriter` needs an
`Unwrap() http.ResponseWriter` method for `http.ResponseController`. `http.TimeoutHandler` buffers the answer and breaks a
stream. A request timeout in the context would end it after seconds, so exempt this route.

## Operation

```go
func (h *handlers) importEvents(ctx context.Context, in *importEventsInput) (*huma.StreamResponse, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.EmployeeImport); err != nil {
		return nil, toAPIError(err)
	}
	if _, err := h.svc.GetImport(ctx, act, in.ID); err != nil { // another Company: 404
		return nil, toAPIError(err)
	}
	topic := live.Topic{Kind: "import", CompanyID: act.CompanyID, ID: in.ID}
	stream, release, err := h.live.Open(act.SessionID, topic)
	if err != nil {
		return nil, toAPIError(err) // 429 rate_limited; the client then polls
	}
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		defer release()
		_, w := humago.Unwrap(hctx)
		h.live.Serve(hctx.Context(), w, stream, h.sessionStillValid(act))
	}}, nil
}
```

- `GET <base>/{id}/events`, one subject per stream. The stream holds no database connection and no transaction.
- `sessionStillValid` returns a function that reads the session: not ended, and the key is still there (C06).
- Document the answer as `text/event-stream` in `Responses`, with the normal 401, 403, and 404.
- The limits are defaults: 4 streams per session and process, 15 minutes of life, a session check every 25 seconds.
- Keep compression off for this content type.

## Tests

- [ ] An event of another id or another Company does not wake the stream.
- [ ] A rollback sends nothing.
- [ ] An ended session ends the stream after the next check (use a short interval in the test).
- [ ] `Shutdown` returns while a stream is open (C06).
- [ ] The fifth stream of a session is refused, and the first four stay. A closed one frees its place.
- [ ] End the listener with `pg_terminate_backend`: the open streams get one signal, and later events arrive.
- [ ] A stream lives longer than the `WriteTimeout` of the server.
