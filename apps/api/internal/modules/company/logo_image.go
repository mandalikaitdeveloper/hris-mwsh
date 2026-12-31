package company

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

const (
	parallelRewrites = 2 // per process: a decoded image takes up to 8 bytes per pixel, and an encoder more (C01)
	maxLogoPixels    = 16_000_000
	maxJPEGScans     = 30 // an encoder writes about 10; the decoder walks the whole image for each one
	readStep         = 64 // bytes: an almost empty scan has about 42, so ctx is asked between two scans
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
// was hidden behind them (S19). It waits for a free slot until ctx ends, and the end of ctx also stops the work.
// Errors: ErrLogoUnreadable, ErrLogoPixels, ErrLogoResultTooLarge.
func (l *logoImages) rewrite(ctx context.Context, data []byte) (logoImage, error) {
	for _, format := range imageFormats {
		if !bytes.HasPrefix(data, []byte(format.start)) {
			continue
		}
		// Before the full decode: a small file can hold a huge image, or very many scans of one.
		size, err := format.readSize(bytes.NewReader(data))
		if err != nil || size.Width <= 0 || size.Height <= 0 {
			return logoImage{}, ErrLogoUnreadable
		}
		if size.Width > maxLogoPixels/size.Height {
			return logoImage{}, ErrLogoPixels
		}
		if format.contentType == "image/jpeg" && jpegScans(data) > maxJPEGScans {
			return logoImage{}, ErrLogoUnreadable
		}
		select {
		case l.slots <- struct{}{}:
		case <-ctx.Done():
			return logoImage{}, ctx.Err()
		}
		defer func() { <-l.slots }()
		return format.rewrite(ctx, data)
	}
	return logoImage{}, ErrLogoUnreadable
}

func (f imageFormat) rewrite(ctx context.Context, data []byte) (logoImage, error) {
	img, err := f.decode(readUntilDone(ctx, data))
	if err != nil {
		// A decoder can hide the error of its reader.
		if ended := ctx.Err(); ended != nil {
			return logoImage{}, ended
		}
		return logoImage{}, ErrLogoUnreadable
	}
	var out bytes.Buffer
	err = f.encode(writeUntilDone(ctx, &out), img)
	switch {
	case errors.Is(err, ErrLogoResultTooLarge):
		return logoImage{}, ErrLogoResultTooLarge
	case err != nil:
		return logoImage{}, fmt.Errorf("encode logo: %w", err)
	}
	return logoImage{contentType: f.contentType, data: out.Bytes()}, nil
}

type (
	readFunc  func([]byte) (int, error)
	writeFunc func([]byte) (int, error)
)

func (f readFunc) Read(p []byte) (int, error)   { return f(p) }
func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

// readUntilDone gives the data in small steps and fails when ctx ends, because a decoder knows no ctx (C01).
func readUntilDone(ctx context.Context, data []byte) io.Reader {
	in := bytes.NewReader(data)
	return readFunc(func(p []byte) (int, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return in.Read(p[:min(len(p), readStep)])
	})
}

// writeUntilDone fails when ctx ends, and before out grows above the limit of a logo (S22).
func writeUntilDone(ctx context.Context, out *bytes.Buffer) io.Writer {
	return writeFunc(func(p []byte) (int, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if out.Len()+len(p) > maxLogoBytes {
			return 0, ErrLogoResultTooLarge
		}
		return out.Write(p)
	})
}

// jpegScans returns at least the number of scans that the decoder runs. Up to the first scan it walks the segments, because
// metadata can hold the bytes of a scan marker. From there on it counts these bytes everywhere: a walk would have to find
// the end of damaged scan data exactly as the decoder does, and each difference could hide a scan.
func jpegScans(data []byte) int {
	const startOfScan, endOfImage, firstRestart, lastRestart = 0xda, 0xd9, 0xd0, 0xd7
	rest := data[2:] // behind the start of the image
	for {
		start := bytes.IndexByte(rest, 0xff)
		if start < 0 {
			return 0
		}
		rest = rest[start:]
		for len(rest) > 0 && rest[0] == 0xff { // a marker can have fill bytes
			rest = rest[1:]
		}
		if len(rest) == 0 {
			return 0
		}
		marker := rest[0]
		switch {
		case marker == startOfScan:
			return 1 + bytes.Count(rest, []byte{0xff, startOfScan})
		case marker == endOfImage:
			return 0
		case marker == 0 || marker >= firstRestart && marker <= lastRestart: // these have no length
			rest = rest[1:]
			continue
		}
		if len(rest) < 3 {
			return 0
		}
		size := 1 + int(binary.BigEndian.Uint16(rest[1:])) // the marker, and the length with its own two bytes
		if size > len(rest) {
			return 0
		}
		rest = rest[size:]
	}
}
