package httpserver_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
)

// logs catches the default logger of one test. Such a test is not parallel.
func logs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &out
}

func serve(t *testing.T, pattern string, handle http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc(pattern, handle)
	w := httptest.NewRecorder()
	httpserver.Wrap(mux).ServeHTTP(w, r)
	return w
}

func request(t *testing.T, method, path string, body io.Reader) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(t.Context(), method, path, body)
}

func errorBody(t *testing.T, w *httptest.ResponseRecorder) apierror.ErrorBody {
	t.Helper()
	var body apierror.ErrorBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	require.Equal(t, w.Header().Get("X-Request-Id"), body.RequestID)
	return body
}

func noContent(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }

func TestAnUnknownPathAndMethodGetTheCommonBody(t *testing.T) {
	w := serve(t, "GET /items", noContent, request(t, http.MethodGet, "/other", nil))
	require.Equal(t, http.StatusNotFound, w.Code)
	require.Equal(t, apierror.CodeNotFound, errorBody(t, w).Code)

	w = serve(t, "GET /items", noContent, request(t, http.MethodDelete, "/items", nil))
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
	require.Equal(t, "GET, HEAD", w.Header().Get("Allow"))
	require.Equal(t, apierror.CodeMethodNotAllowed, errorBody(t, w).Code)
}

func TestEveryAnswerHasTheSecurityHeadersAndNoCORS(t *testing.T) {
	r := request(t, http.MethodGet, "/items", nil)
	r.Header.Set("Origin", "https://contoh.invalid")

	w := serve(t, "GET /items", noContent, r)

	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.Equal(t, "default-src 'none'; frame-ancestors 'none'", w.Header().Get("Content-Security-Policy"))
	require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
	require.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestARequestIDIsKeptOnlyWhenItIsClean(t *testing.T) {
	for sent, kept := range map[string]bool{"request-1234": true, "bad id\nx": false, "": false} {
		r := request(t, http.MethodGet, "/items", nil)
		r.Header.Set("X-Request-Id", sent)

		got := serve(t, "GET /items", noContent, r).Header().Get("X-Request-Id")

		if kept {
			require.Equal(t, sent, got)
		} else {
			require.NotEqual(t, sent, got)
			_, err := uuid.Parse(got)
			require.NoError(t, err)
		}
	}
}

func TestAPanicIsA500WithoutItsValue(t *testing.T) {
	out := logs(t)

	w := serve(t, "GET /items", func(http.ResponseWriter, *http.Request) { panic("zqzq") },
		request(t, http.MethodGet, "/items", nil))

	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, apierror.CodeInternal, errorBody(t, w).Code)
	require.NotContains(t, w.Body.String(), "zqzq")
	require.NotContains(t, out.String(), "zqzq")
	require.Contains(t, out.String(), `"status":500`)
}

func TestTheRequestLogHasThePatternAndTheCallerButNoPathValue(t *testing.T) {
	out := logs(t)
	account, company := uuid.NewV7(), uuid.NewV7()

	serve(t, "GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		httpserver.SetCaller(r.Context(), account, company)
		w.WriteHeader(http.StatusNoContent)
	}, request(t, http.MethodGet, "/items/zqzq?q=zqzq", nil))

	require.Contains(t, out.String(), `"route":"GET /items/{id}"`)
	require.Contains(t, out.String(), account.String())
	require.Contains(t, out.String(), company.String())
	require.NotContains(t, out.String(), "zqzq")
}

func TestAHealthProbeIsNotLogged(t *testing.T) {
	out := logs(t)

	serve(t, "GET /health", noContent, request(t, http.MethodGet, "/health", nil))

	require.Empty(t, out.String())
}

func TestABodyAboveTheCeilingIsCut(t *testing.T) {
	var readErr error
	body := strings.NewReader(strings.Repeat("a", 25<<20+1))

	serve(t, "POST /items", func(_ http.ResponseWriter, r *http.Request) { _, readErr = io.Copy(io.Discard, r.Body) },
		request(t, http.MethodPost, "/items", body))

	var tooLarge *http.MaxBytesError
	require.ErrorAs(t, readErr, &tooLarge)
}

func TestARequestHasADeadlineAndAStreamHasNone(t *testing.T) {
	deadline := func(path string) (time.Duration, bool) {
		var left time.Duration
		var has bool
		serve(t, "GET /", func(_ http.ResponseWriter, r *http.Request) {
			var end time.Time
			end, has = r.Context().Deadline()
			left = time.Until(end)
		}, request(t, http.MethodGet, path, nil))
		return left, has
	}

	left, has := deadline("/items")
	require.True(t, has)
	require.LessOrEqual(t, left, 30*time.Second)
	require.Greater(t, left, 29*time.Second)

	_, has = deadline("/live/events")
	require.False(t, has)
}

// A file above the memory limit of the parser lands in a temporary file. net/http removes the ones of its own request,
// and the middleware hands a copy to the handler, so this layer removes them. The upload of an import is not kept.
func TestTheTemporaryFilesOfAnUploadGoAwayWithTheRequest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, err := writer.CreateFormFile("file", "contoh.csv")
	require.NoError(t, err)
	_, err = part.Write(bytes.Repeat([]byte("a"), 20<<10))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	r := request(t, http.MethodPost, "/berkas", &form)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	during := 0
	var parsed, listed error

	serve(t, "POST /berkas", func(_ http.ResponseWriter, r *http.Request) {
		parsed = r.ParseMultipartForm(1 << 10)
		var found []os.DirEntry
		found, listed = os.ReadDir(dir)
		during = len(found)
	}, r)

	require.NoError(t, parsed)
	require.NoError(t, listed)
	require.Equal(t, 1, during, "the file went to the temporary folder")
	left, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, left)
}
