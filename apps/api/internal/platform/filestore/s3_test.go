package filestore

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testS3(t *testing.T, endpoint string) *S3 {
	t.Helper()
	return NewS3(S3Config{
		Endpoint: endpoint, Region: "us-east-1", Bucket: "contoh", AccessKey: "kunci-contoh", SecretKey: "rahasia-contoh",
	})
}

func queryOf(t *testing.T, address string) url.Values {
	t.Helper()
	parsed, err := url.Parse(address)
	require.NoError(t, err)
	return parsed.Query()
}

func TestASignedPutCoversTheSizeAndTheTypeAndLivesFiveMinutes(t *testing.T) {
	signed, err := testS3(t, "http://127.0.0.1:9000").SignPut(t.Context(), "a/uploads/1", "image/png", 512)
	require.NoError(t, err)

	require.True(t, strings.HasPrefix(signed.URL, "http://127.0.0.1:9000/contoh/a/uploads/1?"), "path style")
	query := queryOf(t, signed.URL)
	require.Equal(t, "content-length;content-type;host", query.Get("X-Amz-SignedHeaders"))
	require.Equal(t, "300", query.Get("X-Amz-Expires"))
	require.NotContains(t, signed.URL, "checksum", "a browser sends no checksum of the SDK")
	require.Equal(t, http.Header{"Content-Type": {"image/png"}}, signed.Header)
	require.WithinDuration(t, time.Now().Add(5*time.Minute), signed.ExpiresAt, time.Minute)
}

func TestASignedGetStartsAtAQuarterHourSoABrowserReusesIt(t *testing.T) {
	storage := testS3(t, "http://127.0.0.1:9000")
	storage.now = func() time.Time { return time.Date(2027, 1, 5, 10, 16, 0, 0, time.UTC) }
	first, err := storage.SignGet(t.Context(), "a/1")
	require.NoError(t, err)
	storage.now = func() time.Time { return time.Date(2027, 1, 5, 10, 29, 59, 0, time.UTC) }
	again, err := storage.SignGet(t.Context(), "a/1")
	require.NoError(t, err)

	require.Equal(t, first, again)
	query := queryOf(t, first)
	require.Equal(t, "20270105T101500Z", query.Get("X-Amz-Date"))
	require.Equal(t, "1800", query.Get("X-Amz-Expires"))
	require.Equal(t, "attachment", query.Get("response-content-disposition"), "S19")
}

// The answers of the storage are not trusted (S23): a size limit, a timeout, and fixed errors.
func TestAnAnswerOfTheStorageBecomesAFixedError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/big"):
			_, _ = w.Write([]byte("123456"))
		case strings.HasSuffix(r.URL.Path, "/unannounced"):
			_, _ = w.Write([]byte("123"))
			w.(http.Flusher).Flush() //nolint:errcheck // no length in the header
			_, _ = w.Write([]byte("456"))
		case strings.HasSuffix(r.URL.Path, "/missing"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<Error><Code>NoSuchKey</Code></Error>`))
		case strings.HasSuffix(r.URL.Path, "/slow"):
			<-r.Context().Done()
		default:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<Error><Code>AccessDenied</Code></Error>`))
		}
	}))
	t.Cleanup(server.Close)
	storage := testS3(t, server.URL)
	storage.timeout = 300 * time.Millisecond

	for _, key := range []string{"big", "unannounced"} {
		_, err := storage.Get(t.Context(), key, 5)
		require.ErrorIs(t, err, ErrTooLarge, key)
	}
	data, err := storage.Get(t.Context(), "big", 6)
	require.NoError(t, err)
	require.Equal(t, []byte("123456"), data)
	_, err = storage.Get(t.Context(), "missing", 5)
	require.ErrorIs(t, err, ErrNotFound)
	for _, key := range []string{"denied", "slow"} {
		_, err = storage.Get(t.Context(), key, 5)
		require.ErrorIs(t, err, ErrUnavailable, key)
		require.NotContains(t, err.Error(), "rahasia-contoh")
	}
	require.ErrorIs(t, storage.Put(t.Context(), "denied", "image/png", []byte("1")), ErrUnavailable)
	require.ErrorIs(t, storage.Delete(t.Context(), "denied"), ErrUnavailable)
}

func TestAPutIsConditionalAndARefusalMeansCompleted(t *testing.T) {
	condition := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		condition <- r.Header.Get("If-None-Match")
		w.WriteHeader(http.StatusPreconditionFailed)
		_, _ = w.Write([]byte(`<Error><Code>PreconditionFailed</Code></Error>`))
	}))
	t.Cleanup(server.Close)

	err := testS3(t, server.URL).Put(t.Context(), "a/1", "image/jpeg", []byte("1"))

	require.ErrorIs(t, err, ErrUploadCompleted)
	require.NotErrorIs(t, err, ErrUnavailable)
	require.Equal(t, "*", <-condition)
}
