package company

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

const (
	parallelRewrites = 2 // per process: a decoded image takes up to 8 bytes per pixel, and an encoder more (C01)
	maxLogoPixels    = 16_000_000
	jpegQuality      = 90 // a logo has sharp edges
)

// logoImages limits how many images are decoded at once.
type logoImages struct {
	slots chan struct{}
}

func newLogoImages(parallel int) *logoImages {
	return &logoImages{slots: make(chan struct{}, parallel)}
}

type logoImage struct {
	contentType string
	data        []byte
}

type imageFormat struct {
	contentType string
	start       string // the first bytes of a file of this format
	readSize    func(io.Reader) (image.Config, error)
	decode      func(io.Reader) (image.Image, error)
	encode      func(io.Writer, image.Image) error
}

// A PNG stays a PNG, so a logo keeps its clear background.
var imageFormats = [...]imageFormat{
	{"image/jpeg", "\xff\xd8\xff", jpeg.DecodeConfig, jpeg.Decode, func(w io.Writer, img image.Image) error {
		return jpeg.Encode(w, img, &jpeg.Options{Quality: jpegQuality})
	}},
	{"image/png", "\x89PNG\r\n\x1a\n", png.DecodeConfig, png.Decode, png.Encode},
}

// rewrite decodes the image and encodes it again. The result holds the pixels only: no place, no device, and nothing that
// was hidden behind them (S19). It waits for a free slot until ctx ends. Errors: ErrLogoUnreadable, ErrLogoPixels.
func (l *logoImages) rewrite(ctx context.Context, data []byte) (logoImage, error) {
	for _, format := range imageFormats {
		if !bytes.HasPrefix(data, []byte(format.start)) {
			continue
		}
		// Before the full decode: a small file can hold a huge image.
		size, err := format.readSize(bytes.NewReader(data))
		if err != nil || size.Width <= 0 || size.Height <= 0 {
			return logoImage{}, ErrLogoUnreadable
		}
		if size.Width > maxLogoPixels/size.Height {
			return logoImage{}, ErrLogoPixels
		}
		select {
		case l.slots <- struct{}{}:
		case <-ctx.Done():
			return logoImage{}, ctx.Err()
		}
		defer func() { <-l.slots }()
		return format.rewrite(data)
	}
	return logoImage{}, ErrLogoUnreadable
}

func (f imageFormat) rewrite(data []byte) (logoImage, error) {
	img, err := f.decode(bytes.NewReader(data))
	if err != nil {
		return logoImage{}, ErrLogoUnreadable
	}
	var out bytes.Buffer
	if err := f.encode(&out, img); err != nil {
		return logoImage{}, fmt.Errorf("encode logo: %w", err)
	}
	return logoImage{contentType: f.contentType, data: out.Bytes()}, nil
}
