package company_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/testkit"
)

const (
	pngType  = "image/png"
	jpegType = "image/jpeg"
	maxLogo  = 2 << 20
	ownLogo  = ownProfile + "/logo"
)

func logoOf(id uuid.UUID) string { return detail(id) + "/logo" }

// drawing is a small image. Its left half is clear, and shade makes two drawings differ.
func drawing(shade uint8) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := 4; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: shade, G: 80, B: 160, A: 255})
		}
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, img))
	return out.Bytes()
}

func jpegOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, jpeg.Encode(&out, img, nil))
	return out.Bytes()
}

func (c client) startLogo(t *testing.T, logo, contentType string, size int) company.CompanyLogoUploadDTO {
	t.Helper()
	res := c.do(t, http.MethodPost, logo+"/uploads", body{"content_type": contentType, "size": size})
	return decode[company.CompanyLogoUploadDTO](t, res, http.StatusCreated)
}

// sendLogo starts an upload and does the PUT of the browser.
func (c client) sendLogo(t *testing.T, fake *filestore.Fake, logo, contentType string, data []byte) company.CompanyLogoUploadDTO {
	t.Helper()
	upload := c.startLogo(t, logo, contentType, len(data))
	require.NoError(t, fake.Upload(upload.URL, upload.Headers["Content-Type"], data))
	return upload
}

func (c client) completeLogo(t *testing.T, logo string, uploadID uuid.UUID) testkit.Response {
	t.Helper()
	return c.do(t, http.MethodPost, logo+"/uploads/"+uploadID.String()+"/complete", nil)
}

// setLogo runs all three steps and returns the Company with its new logo.
func (c client) setLogo(t *testing.T, fake *filestore.Fake, logo, contentType string, data []byte) company.CompanyDTO {
	t.Helper()
	upload := c.sendLogo(t, fake, logo, contentType, data)
	shown := decode[company.CompanyDTO](t, c.completeLogo(t, logo, upload.ID), http.StatusOK)
	require.NotNil(t, shown.LogoURL)
	return shown
}

func logoKey(shown company.CompanyDTO) string {
	return strings.TrimPrefix(*shown.LogoURL, "fake://get/")
}

// stored returns the object that the address of the logo shows.
func stored(t *testing.T, fake *filestore.Fake, shown company.CompanyDTO) []byte {
	t.Helper()
	data, err := fake.Get(t.Context(), logoKey(shown), maxLogo)
	require.NoError(t, err)
	return data
}

func uploadKey(t *testing.T, kit *testkit.DB, column string, uploadID uuid.UUID) string {
	t.Helper()
	var key string
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT `+column+` FROM file_uploads WHERE id = $1`, uploadID).Scan(&key))
	return key
}

// deletedLater returns the keys that the jobs of a Company will delete.
func deletedLater(t *testing.T, kit *testkit.DB, companyID uuid.UUID) []string {
	t.Helper()
	var keys []string
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `
		SELECT coalesce(array_agg(key ORDER BY id), '{}')
		FROM river_job, jsonb_array_elements_text(args->'keys') key
		WHERE kind = 'filestore.delete_objects' AND args->>'company_id' = $1::text`, companyID.String()).Scan(&keys))
	return keys
}

// faultyStorage is a fake that can stop to answer, and that can run a step of the test after a Put.
type faultyStorage struct {
	*filestore.Fake

	getDown, putDown bool
	afterPut         func()
}

func (s *faultyStorage) Get(ctx context.Context, key string, limit int64) ([]byte, error) {
	if s.getDown {
		return nil, filestore.ErrUnavailable
	}
	return s.Fake.Get(ctx, key, limit)
}

func (s *faultyStorage) Put(ctx context.Context, key, contentType string, data []byte) error {
	if s.putDown {
		return filestore.ErrUnavailable
	}
	err := s.Fake.Put(ctx, key, contentType, data)
	if s.afterPut != nil {
		s.afterPut()
	}
	return err
}
