package company

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

func smallImage(t testing.TB, encode func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, encode(&out, image.NewGray(image.Rect(0, 0, 4, 4))))
	return out.Bytes()
}

// Two running rewrites fill every slot. The next one waits, and leaves with its request (C01).
func TestAThirdRewriteWaitsForASlotUntilItsRequestEnds(t *testing.T) {
	images := New(Deps{}).images
	require.Equal(t, 2, cap(images.slots))
	data := smallImage(t, func(w *bytes.Buffer, img image.Image) error { return png.Encode(w, img) })
	images.slots <- struct{}{}
	_, err := images.rewrite(t.Context(), data)
	require.NoError(t, err, "one slot is free")
	images.slots <- struct{}{}
	gone, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = images.rewrite(gone, data)
	require.ErrorIs(t, err, context.Canceled)

	<-images.slots
	_, err = images.rewrite(t.Context(), data)
	require.NoError(t, err)
	require.Len(t, images.slots, 1, "a rewrite gives its slot back")
}

func TestARewrittenImageKeepsItsFormat(t *testing.T) {
	images := newLogoImages(1)
	for contentType, data := range map[string][]byte{
		"image/png":  smallImage(t, func(w *bytes.Buffer, img image.Image) error { return png.Encode(w, img) }),
		"image/jpeg": smallImage(t, func(w *bytes.Buffer, img image.Image) error { return jpeg.Encode(w, img, nil) }),
	} {
		found, err := images.rewrite(t.Context(), data)
		require.NoError(t, err)
		require.Equal(t, contentType, found.contentType)
		again, err := images.rewrite(t.Context(), found.data)
		require.NoError(t, err)
		require.Equal(t, contentType, again.contentType)
	}
}

// No bytes of a stranger stop the process, and each accepted file can be read again (T13).
func FuzzRewrite(f *testing.F) {
	f.Add(smallImage(f, func(w *bytes.Buffer, img image.Image) error { return png.Encode(w, img) }))
	f.Add(smallImage(f, func(w *bytes.Buffer, img image.Image) error { return jpeg.Encode(w, img, nil) }))
	f.Add([]byte("ini teks biasa"))
	images := newLogoImages(1)
	f.Fuzz(func(t *testing.T, data []byte) {
		// The time of a big image is no question of this test.
		if size, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && size.Width*size.Height > 1<<16 {
			return
		}
		found, err := images.rewrite(t.Context(), data)
		if err != nil {
			require.True(t, err == ErrLogoUnreadable || err == ErrLogoPixels, "%v", err) //nolint:errorlint // the exact values
			return
		}
		_, err = images.rewrite(t.Context(), found.data)
		require.NoError(t, err)
	})
}
