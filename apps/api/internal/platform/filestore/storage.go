// Package filestore keeps files in a private object storage and their transfers in file_uploads (ADR 0024).
// Owns: file_uploads. It knows no module.
//
// A transfer has three steps. The caller signs with Prepare and stores the row with Save. The browser sends the bytes
// to the storage. The completion reads them with Get, rewrites them, stores the result with Put under the final key,
// and calls Complete in the transaction that shows the result. No storage call runs inside a transaction (D03).
package filestore

import (
	"context"
	"errors"
	"net/http"
	"time"

	"hris/api/internal/platform/apierror"
)

var (
	// ErrUnavailable means that the storage is not configured or does not answer. It is the answer itself, so a
	// handler that returns it, also wrapped, answers 503 `unavailable`.
	ErrUnavailable error = apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable,
		"Penyimpanan berkas sedang tidak tersedia. Coba lagi sebentar lagi.")
	// ErrNotFound means that the storage holds no object under the key.
	ErrNotFound = errors.New("filestore: object not found")
	// ErrTooLarge means that the object is larger than the limit of the read.
	ErrTooLarge = errors.New("filestore: object too large")
)

// The lifetimes of the signed addresses (ADR 0024).
const (
	putLifetime = 5 * time.Minute
	getLifetime = 30 * time.Minute
	getStep     = 15 * time.Minute // the start of a read address, so a browser can reuse an image
)

// SignedRequest is one PUT that the browser may send. An address opens for each person who has it, so it never goes
// into a log or an audit row.
type SignedRequest struct {
	URL       string
	Header    http.Header // the browser sends these; it sets the size itself
	ExpiresAt time.Time
}

// Storage is the object storage. S3 is the real variant and Fake the one for tests (A07).
type Storage interface {
	// SignPut signs a transfer of exactly this size and content type.
	SignPut(ctx context.Context, key, contentType string, size int64) (SignedRequest, error)
	// Get reads an object of at most limit bytes. Errors: ErrNotFound, ErrTooLarge.
	Get(ctx context.Context, key string, limit int64) ([]byte, error)
	// Put stores a new object and never overwrites one, so of two completions one writes the final key (D12).
	// Error: ErrUploadCompleted. The S3 variant needs a provider that honors `If-None-Match: *`. A provider that
	// ignores the header leaves a small window between two completions; the probe before the first deploy covers it.
	Put(ctx context.Context, key, contentType string, data []byte) error
	// Delete removes an object. A missing object is a success.
	Delete(ctx context.Context, key string) error
	// SignGet returns a read address that lives a short time. The object comes as an attachment (S19).
	SignGet(ctx context.Context, key string) (string, error)
}

// Disabled is the storage of a deployment without one: each call fails with ErrUnavailable.
func Disabled() Storage { return disabled{} }

type disabled struct{}

func (disabled) SignPut(context.Context, string, string, int64) (SignedRequest, error) {
	return SignedRequest{}, ErrUnavailable
}
func (disabled) Get(context.Context, string, int64) ([]byte, error) { return nil, ErrUnavailable }
func (disabled) Put(context.Context, string, string, []byte) error  { return ErrUnavailable }
func (disabled) Delete(context.Context, string) error               { return ErrUnavailable }
func (disabled) SignGet(context.Context, string) (string, error)    { return "", ErrUnavailable }
