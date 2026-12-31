package filestore

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

// The probe of the plan, note N3, against a real storage. It runs only with FILESTORE_PROBE=1 and the FILE_STORAGE_*
// variables, and it prints statuses only: never a key, and never a signed address. Run it again against the provider
// before the first deploy (ADR 0024).
func TestProbeTheStorage(t *testing.T) {
	if os.Getenv("FILESTORE_PROBE") != "1" {
		t.Skip("set FILESTORE_PROBE=1 to probe a real storage")
	}
	storage := NewS3(S3Config{
		Endpoint: os.Getenv("FILE_STORAGE_ENDPOINT"), Region: os.Getenv("FILE_STORAGE_REGION"),
		Bucket: os.Getenv("FILE_STORAGE_BUCKET"), AccessKey: os.Getenv("FILE_STORAGE_ACCESS_KEY"),
		SecretKey: os.Getenv("FILE_STORAGE_SECRET_KEY"),
	})
	const origin, foreign = "http://localhost:3201", "http://foreign.example"
	body := []byte("0123456789")
	prefix := "probe/" + uuid.New().String() + "/"

	send := func(name, method, address string, header http.Header, data []byte, unannounced bool) (http.Header, []byte) {
		t.Helper()
		var reader io.Reader
		if data != nil {
			reader = bytes.NewReader(data)
			if unannounced {
				reader = io.NopCloser(reader) // no Content-Length, so the body is sent in chunks
			}
		}
		request, err := http.NewRequestWithContext(t.Context(), method, address, reader)
		require.NoError(t, err)
		for key, values := range header {
			request.Header[key] = values
		}
		client := &http.Client{Timeout: 10 * time.Second}
		response, err := client.Do(request)
		if err != nil {
			require.FailNow(t, name+": the request failed") // the error would quote the signed address
		}
		defer func() { _ = response.Body.Close() }()
		answer, err := io.ReadAll(io.LimitReader(response.Body, 4096))
		require.NoError(t, err)
		code := ""
		if _, rest, found := strings.Cut(string(answer), "<Code>"); found {
			code, _, _ = strings.Cut(rest, "</Code>")
		}
		t.Logf("%-40s status=%d code=%q allow-origin=%q", name, response.StatusCode, code,
			response.Header.Get("Access-Control-Allow-Origin"))
		return response.Header, answer
	}
	signPut := func(key, contentType string, size int64) SignedRequest {
		t.Helper()
		signed, err := storage.SignPut(t.Context(), prefix+key, contentType, size)
		require.NoError(t, err)
		return signed
	}
	with := func(header http.Header, origin string) http.Header {
		clone := header.Clone()
		clone.Set("Origin", origin)
		return clone
	}

	right := signPut("right", "image/png", 10)
	send("PUT right body", http.MethodPut, right.URL, with(right.Header, origin), body, false)

	larger := signPut("larger", "image/png", 10)
	send("PUT larger body", http.MethodPut, larger.URL, larger.Header, append(body, "more"...), false)
	smaller := signPut("smaller", "image/png", 10)
	send("PUT smaller body", http.MethodPut, smaller.URL, smaller.Header, body[:4], false)
	chunked := signPut("chunked", "image/png", 10)
	send("PUT larger body in chunks", http.MethodPut, chunked.URL, chunked.Header, append(body, "more"...), true)

	wrongType := signPut("type", "image/png", 10)
	send("PUT wrong content type", http.MethodPut, wrongType.URL, http.Header{"Content-Type": {"text/html"}}, body, false)

	storage.now = func() time.Time { return time.Now().Add(-putLifetime - time.Minute) }
	expired := signPut("expired", "image/png", 10)
	storage.now = time.Now
	send("PUT expired address", http.MethodPut, expired.URL, expired.Header, body, false)

	preflight := http.Header{"Access-Control-Request-Method": {"PUT"}, "Access-Control-Request-Headers": {"content-type"}}
	address := signPut("preflight", "image/png", 10).URL
	send("preflight from "+origin, http.MethodOptions, address, with(preflight, origin), nil, false)
	send("preflight from a foreign origin", http.MethodOptions, address, with(preflight, foreign), nil, false)

	read, err := storage.SignGet(t.Context(), prefix+"right")
	require.NoError(t, err)
	headers, answer := send("GET signed", http.MethodGet, read, http.Header{"Origin": {origin}}, nil, false)
	t.Logf("GET signed: body equal=%t content-type=%q content-disposition=%q", bytes.Equal(answer, body),
		headers.Get("Content-Type"), headers.Get("Content-Disposition"))
	unsigned, _, _ := strings.Cut(read, "?")
	send("GET without a signature", http.MethodGet, unsigned, nil, nil, false)

	// The calls of the API itself.
	require.NoError(t, storage.Put(t.Context(), prefix+"server", "image/jpeg", body))
	data, err := storage.Get(t.Context(), prefix+"server", 10)
	require.NoError(t, err)
	require.Equal(t, body, data)
	_, err = storage.Get(t.Context(), prefix+"server", 9)
	require.ErrorIs(t, err, ErrTooLarge)
	// A final key is written once (If-None-Match). The second write is refused and changes nothing.
	require.ErrorIs(t, storage.Put(t.Context(), prefix+"server", "image/jpeg", []byte("abcdefghij")), ErrUploadCompleted)
	data, err = storage.Get(t.Context(), prefix+"server", 10)
	require.NoError(t, err)
	require.Equal(t, body, data)
	t.Log("second Put of one key: refused, object unchanged")
	results := make(chan error, 10)
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() { results <- storage.Put(t.Context(), prefix+"race", "image/jpeg", body) })
	}
	group.Wait()
	close(results)
	stored := 0
	for err := range results {
		if err == nil {
			stored++
			continue
		}
		require.ErrorIs(t, err, ErrUploadCompleted)
	}
	require.Equal(t, 1, stored)
	t.Logf("10 writes of one new key at once: %d stored", stored)
	for _, key := range []string{"right", "larger", "smaller", "chunked", "type", "expired", "server", "race", "missing"} {
		if key != "right" && key != "server" && key != "race" && key != "missing" {
			if _, err := storage.Get(t.Context(), prefix+key, 100); err == nil {
				t.Logf("object %q was stored", key)
			}
		}
		require.NoError(t, storage.Delete(t.Context(), prefix+key))
	}
	_, err = storage.Get(t.Context(), prefix+"right", 10)
	require.ErrorIs(t, err, ErrNotFound)
	t.Log("server Put, Get, the limit, Delete, and Delete of a missing object: ok")
}
