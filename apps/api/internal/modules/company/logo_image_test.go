package company

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"slices"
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

// scan is one almost empty scan of the gray image of progressive: one code ends the band of each block.
var scan = slices.Concat([]byte{0xff, 0xda, 0, 8, 1, 1, 0, 1, 63, 0}, make([]byte, 4))

// progressive is a gray JPEG of 64 x 64 pixels. The parts follow its tables.
func progressive(parts ...[]byte) []byte {
	return slices.Concat(
		[]byte{0xff, 0xd8, 0xff, 0xdb, 0, 67, 0}, bytes.Repeat([]byte{1}, 64),
		[]byte{0xff, 0xc2, 0, 11, 8, 0, 64, 0, 64, 1, 1, 0x11, 0},
		[]byte{0xff, 0xc4, 0, 20, 0x10, 1}, make([]byte, 15), []byte{0xe0},
		slices.Concat(parts...), []byte{0xff, 0xd9})
}

func segment(marker byte, data []byte) []byte {
	size := len(data) + 2
	return slices.Concat([]byte{0xff, marker, byte(size >> 8), byte(size)}, data)
}

// Each scan walks the whole image, so the number of scans bounds the time of the decode (S22).
func TestAJPEGWithMoreThan30ScansIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"at the limit":     {progressive(bytes.Repeat(scan, 30)), nil},
		"above the limit":  {progressive(bytes.Repeat(scan, 31)), ErrLogoUnreadable},
		"with comments":    {progressive(bytes.Repeat(slices.Concat(segment(0xfe, []byte("x")), scan), 31)), ErrLogoUnreadable},
		"behind fill byte": {progressive(bytes.Repeat(append([]byte{0xff}, scan...), 31)), ErrLogoUnreadable},
		// The metadata of a photo can hold these two bytes, for example in a small preview.
		"no scan, but the bytes of one": {progressive(segment(0xe1, bytes.Repeat([]byte{0xff, 0xda}, 100)), scan), nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := jpeg.Decode(bytes.NewReader(c.data))
			require.NoError(t, err, "the decoder itself accepts the file")

			_, err = newLogoImages(1).rewrite(t.Context(), c.data)

			require.ErrorIs(t, err, c.want)
		})
	}
}

// endingContext ends after a number of questions, so a test can end a request at each step of a rewrite.
type endingContext struct {
	context.Context

	left int
}

func (c *endingContext) Err() error {
	if c.left == 0 {
		return context.DeadlineExceeded
	}
	c.left--
	return nil
}

// The end of the request stops the decode and the encode, and frees the slot (C01).
func TestAnEndedRequestStopsTheRewriteAtEachStep(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 64, 64))
	for i := range img.Pix {
		img.Pix[i] = uint8(rand.Uint32()) // the file needs several reads
	}
	var asPNG, asJPEG bytes.Buffer
	require.NoError(t, png.Encode(&asPNG, img))
	require.NoError(t, jpeg.Encode(&asJPEG, img, nil))
	for name, data := range map[string][]byte{"png": asPNG.Bytes(), "jpeg": asJPEG.Bytes()} {
		t.Run(name, func(t *testing.T) {
			images := newLogoImages(1)
			const enough = 1 << 20
			whole := &endingContext{t.Context(), enough}
			_, err := images.rewrite(whole, data)
			require.NoError(t, err)
			steps := enough - whole.left
			require.Greater(t, steps, 20)

			for step := range steps {
				_, err := images.rewrite(&endingContext{t.Context(), step}, data)
				require.ErrorIs(t, err, context.DeadlineExceeded, "step %d of %d", step, steps)
				require.Empty(t, images.slots)
			}
		})
	}
}

// The pixel data ends with the size of the image, however much more the file unpacks to.
func TestAPNGThatUnpacksToMoreThanItsPixelsIsRefused(t *testing.T) {
	var large bytes.Buffer
	require.NoError(t, png.Encode(&large, image.NewGray(image.Rect(0, 0, 4000, 4000))))
	small := smallImage(t, func(w *bytes.Buffer, img image.Image) error { return png.Encode(w, img) })
	// The header of the small image before the data of the large one.
	bomb := slices.Concat(small[:33], large.Bytes()[33:])

	_, err := newLogoImages(1).rewrite(t.Context(), bomb)

	require.ErrorIs(t, err, ErrLogoUnreadable)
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
