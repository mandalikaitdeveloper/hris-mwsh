package app_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/company"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// uploader sends the requests of one test through every middleware of the real app, as one person.
type uploader struct {
	handler        http.Handler
	token, company string
}

func (u uploader) send(t *testing.T, method, path, contentType string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	r.Header.Set("Authorization", "Bearer "+u.token)
	r.Header.Set("X-Company-Id", u.company)
	w := httptest.NewRecorder()
	u.handler.ServeHTTP(w, r)
	return w
}

// file uploads content as the part "file" of a form.
func (u uploader) file(t *testing.T, path string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, err := writer.CreateFormFile("file", "contoh.csv")
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return u.send(t, http.MethodPost, path, writer.FormDataContentType(), form.Bytes())
}

// ownTemp gives the test a temporary folder of its own. The returned check fails when a part of a form is in it.
func ownTemp(t *testing.T) (noFile func()) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return func() {
		t.Helper()
		left, err := filepath.Glob(filepath.Join(dir, "multipart-*"))
		require.NoError(t, err)
		require.Empty(t, left)
	}
}

// S06, S28, ADR 0030: the file of an upload is not kept. A part above the memory limit of the parser lands in a
// temporary file that nothing removes, so no part may reach that limit, whatever the answer is.
func TestNoPartOfAnUploadReachesTheDisk(t *testing.T) {
	kit := testkit.NewApp(t)
	companyID := kit.NewCompany(t)
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	rateLimitKey := make([]byte, 32)
	_, _ = rand.Read(rateLimitKey) // never fails
	storage := filestore.NewFake()
	wired, err := app.New(app.Deps{Pool: kit.App, Redis: cache, RateLimitKey: rateLimitKey, FileStorage: storage})
	require.NoError(t, err)

	for _, mode := range []struct {
		name, path string
		who        testkit.Session
	}{
		{"import of a Company", "/hr/locations/imports", kit.HR(t, companyID, permission.LocationImport)},
		{"import of the Group", "/hr/group/locations/imports", kit.Group(t, permission.LocationSetupImport)},
	} {
		t.Run(mode.name, func(t *testing.T) {
			noFile := ownTemp(t)
			u := uploader{handler: wired.Handler, token: mode.who.Token, company: companyID.String()}
			template := u.send(t, http.MethodGet, mode.path+"/template", "", nil)
			require.Equal(t, http.StatusOK, template.Code, template.Body.String())
			var rows strings.Builder
			rows.Write(template.Body.Bytes())
			for n := range 300 {
				fmt.Fprintf(&rows, "K%d;Lokasi %d;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;\r\n", n, n)
			}
			good := []byte(rows.String())
			require.Greater(t, len(good), 16<<10, "above the memory limit of Huma")
			bad := append([]byte("PK\x03\x04"), bytes.Repeat([]byte("a"), 20<<10)...)

			res := u.file(t, mode.path, good)
			require.Equal(t, http.StatusCreated, res.Code, res.Body.String())
			noFile()
			res = u.file(t, mode.path, bad)
			require.Equal(t, http.StatusUnprocessableEntity, res.Code, res.Body.String())
			noFile()
			for range 8 { // 10 uploads per minute per Account
				res = u.file(t, mode.path, bad)
				require.Equal(t, http.StatusUnprocessableEntity, res.Code, res.Body.String())
			}
			res = u.file(t, mode.path, good)
			require.Equal(t, http.StatusTooManyRequests, res.Code, res.Body.String())
			noFile()
		})
	}

	// The logo of a Company is the other upload. The browser sends it to the storage (ADR 0024), so the API gets no form.
	t.Run("logo of a Company", func(t *testing.T) {
		noFile := ownTemp(t)
		who := kit.HR(t, companyID, permission.CompanyWrite)
		u := uploader{handler: wired.Handler, token: who.Token, company: companyID.String()}
		var drawing bytes.Buffer
		require.NoError(t, png.Encode(&drawing, image.NewNRGBA(image.Rect(0, 0, 8, 8))))

		res := u.send(t, http.MethodPost, "/hr/company/logo/uploads", "application/json",
			fmt.Appendf(nil, `{"content_type":"image/png","size":%d}`, drawing.Len()))
		require.Equal(t, http.StatusCreated, res.Code, res.Body.String())
		var upload company.CompanyLogoUploadDTO
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &upload))
		require.NoError(t, storage.Upload(upload.URL, upload.Headers["Content-Type"], drawing.Bytes()))
		res = u.send(t, http.MethodPost, "/hr/company/logo/uploads/"+upload.ID.String()+"/complete", "", nil)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		noFile()
	})
}
