package filestore

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Fake keeps objects in memory, for tests. It refuses another size or type than the signed one.
type Fake struct {
	mu      sync.Mutex
	objects map[string][]byte
	signed  map[string]signedPut
}

type signedPut struct {
	key, contentType string
	size             int64
}

// NewFake makes an empty storage.
func NewFake() *Fake {
	return &Fake{objects: map[string][]byte{}, signed: map[string]signedPut{}}
}

// SignPut returns an address that only Upload understands.
func (f *Fake) SignPut(_ context.Context, key, contentType string, size int64) (SignedRequest, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	address := "fake://put/" + strconv.Itoa(len(f.signed)) + "/" + key
	f.signed[address] = signedPut{key: key, contentType: contentType, size: size}
	return SignedRequest{
		URL: address, Header: http.Header{"Content-Type": {contentType}}, ExpiresAt: time.Now().Add(putLifetime),
	}, nil
}

// Upload is the PUT of the browser to a signed address.
func (f *Fake) Upload(address, contentType string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	put, ok := f.signed[address]
	if !ok || put.contentType != contentType || put.size != int64(len(data)) {
		return errors.New("filestore fake: the request does not match a signature")
	}
	f.objects[put.key] = bytes.Clone(data)
	return nil
}

// Get reads an object of at most limit bytes.
func (f *Fake) Get(_ context.Context, key string, limit int64) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, ok := f.objects[key]
	if !ok {
		return nil, ErrNotFound
	}
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return bytes.Clone(data), nil
}

// Put stores a new object, as the S3 variant does.
func (f *Fake) Put(_ context.Context, key, _ string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.objects[key]; exists {
		return ErrUploadCompleted
	}
	f.objects[key] = bytes.Clone(data)
	return nil
}

// Delete removes an object.
func (f *Fake) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	return nil
}

// SignGet returns an address that names the key.
func (f *Fake) SignGet(_ context.Context, key string) (string, error) {
	return "fake://get/" + key, nil
}

// Keys returns the keys of the stored objects, sorted.
func (f *Fake) Keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Sorted(maps.Keys(f.objects))
}
