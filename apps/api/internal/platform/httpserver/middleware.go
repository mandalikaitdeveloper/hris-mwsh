// Package httpserver holds the global middleware and the start and stop of the server (ADR 0004).
package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
	"uuid"

	"hris/api/internal/platform/apierror"
)

const (
	requestTimeout = 30 * time.Second
	// writeTimeout ends an answer that the client reads too slowly.
	writeTimeout = requestTimeout + 10*time.Second
	// maxBodyBytes is the ceiling for every route. Huma limits a JSON body to 1 MiB; a multipart operation sets
	// its own MaxBodyBytes, because Huma gives it no default (S06).
	maxBodyBytes = 25 << 20
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// Wrap adds the global middleware. The first line of the body is the outermost layer.
func Wrap(mux *http.ServeMux) http.Handler {
	return withRequestID(withLog(mux, withRecover(withHeaders(withLimits(withErrorBody(mux))))))
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !requestIDPattern.MatchString(id) {
			id = uuid.NewV7().String()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(apierror.WithRequestID(r.Context(), id)))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the deadline and flush of the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func withLog(mux *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ServeMux sets r.Pattern on a copy of the request, so this layer asks the mux itself.
		_, route := mux.Handler(r)
		start, sw, caller := time.Now(), &statusWriter{ResponseWriter: w}, &callerIDs{}
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), callerKey{}, caller)))
		if strings.HasPrefix(route, "GET /health") {
			return
		}
		level := slog.LevelInfo
		if sw.status == 401 || sw.status == 403 || sw.status == 429 || sw.status >= 500 {
			level = slog.LevelWarn
		}
		// The pattern, never the path or the query: both can hold personal data (S03).
		slog.LogAttrs(r.Context(), level, "request finished",
			slog.String("request_id", apierror.RequestID(r.Context())),
			slog.String("route", route),
			slog.Int("status", sw.status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("account_id", caller.account),
			slog.String("company_id", caller.company))
	})
}

type (
	callerKey struct{}
	callerIDs struct{ account, company string }
)

// SetCaller adds the ids of the caller to the request log. The route group knows them later than the log layer.
func SetCaller(ctx context.Context, accountID, companyID uuid.UUID) {
	if caller, ok := ctx.Value(callerKey{}).(*callerIDs); ok {
		caller.account, caller.company = accountID.String(), companyID.String()
	}
}

func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				// The value of a panic can hold data, so the log keeps the place only.
				slog.ErrorContext(r.Context(), "panic", "request_id", apierror.RequestID(r.Context()), "stack", string(debug.Stack()))
				WriteError(w, r, apierror.New(http.StatusInternalServerError, apierror.CodeInternal, "Terjadi kendala di sistem."))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func withLimits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		connection := http.NewResponseController(w)
		if strings.HasSuffix(r.URL.Path, "/events") { // a stream has its own maximum life (C06)
			_ = connection.SetWriteDeadline(time.Time{}) // clears the deadline of an earlier request; a test recorder has none
			next.ServeHTTP(w, r)
			return
		}
		_ = connection.SetWriteDeadline(time.Now().Add(writeTimeout)) // a test recorder has none
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		inner := r.WithContext(ctx)
		defer removeUploads(inner)
		next.ServeHTTP(w, inner)
	})
}

// removeUploads deletes the temporary files of a multipart body. net/http does this for its own request only, and the
// handler gets a copy of it.
func removeUploads(r *http.Request) {
	if r.MultipartForm == nil {
		return
	}
	if err := r.MultipartForm.RemoveAll(); err != nil {
		slog.WarnContext(r.Context(), "remove upload files", "request_id", apierror.RequestID(r.Context()), "error", err)
	}
}

// withErrorBody gives the plain-text 404 and 405 of ServeMux the common error body.
func withErrorBody(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		probe := &discardWriter{header: http.Header{}}
		handler.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			WriteError(w, r, apierror.New(http.StatusMethodNotAllowed, apierror.CodeMethodNotAllowed, "Metode tidak didukung."))
			return
		}
		WriteError(w, r, apierror.NotFound("Halaman tidak ditemukan."))
	})
}

type discardWriter struct {
	header http.Header
	status int
}

func (w *discardWriter) Header() http.Header         { return w.header }
func (w *discardWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *discardWriter) WriteHeader(status int)      { w.status = status }

// WriteError writes the error body outside Huma.
func WriteError(w http.ResponseWriter, r *http.Request, body *apierror.ErrorBody) {
	body.RequestID = apierror.RequestID(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(body.GetStatus())
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(r.Context(), "write error answer", "error", err)
	}
}
