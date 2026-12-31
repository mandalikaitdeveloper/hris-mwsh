package testkit

import "hris/api/internal/platform/filestore"

// WithFileStorage gives the app a storage, mostly filestore.NewFake(). Without it an upload answers 503.
func WithFileStorage(storage filestore.Storage) AppOption {
	return func(s *appSetup) { s.files = storage }
}
