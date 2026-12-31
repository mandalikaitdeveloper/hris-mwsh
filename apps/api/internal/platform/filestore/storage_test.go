package filestore_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/filestore"
)

func TestTheFakeRefusesAnotherSizeOrTypeThanTheSignedOne(t *testing.T) {
	fake := filestore.NewFake()
	signed, err := fake.SignPut(t.Context(), "a/uploads/1", "image/png", 4)
	require.NoError(t, err)
	require.Equal(t, "image/png", signed.Header.Get("Content-Type"))

	require.Error(t, fake.Upload(signed.URL, "image/png", []byte("12345")))
	require.Error(t, fake.Upload(signed.URL, "image/jpeg", []byte("1234")))
	require.Error(t, fake.Upload("fake://other", "image/png", []byte("1234")))
	require.Empty(t, fake.Keys())

	require.NoError(t, fake.Upload(signed.URL, "image/png", []byte("1234")))
	data, err := fake.Get(t.Context(), "a/uploads/1", 4)
	require.NoError(t, err)
	require.Equal(t, []byte("1234"), data)
}

func TestTheFakeKeepsTheLimitOfAReadAndTheDeleteOfAMissingObject(t *testing.T) {
	fake := filestore.NewFake()
	require.NoError(t, fake.Put(t.Context(), "a/1", "image/jpeg", []byte("12345")))

	_, err := fake.Get(t.Context(), "a/1", 4)
	require.ErrorIs(t, err, filestore.ErrTooLarge)
	_, err = fake.Get(t.Context(), "a/2", 4)
	require.ErrorIs(t, err, filestore.ErrNotFound)

	require.NoError(t, fake.Delete(t.Context(), "a/1"))
	require.NoError(t, fake.Delete(t.Context(), "a/1"), "a repeat is a success (J03)")
	require.Empty(t, fake.Keys())
}

func TestWithoutConfigurationEveryCallIsUnavailable(t *testing.T) {
	storage := filestore.Disabled()
	_, err := storage.SignPut(t.Context(), "k", "image/png", 1)
	require.ErrorIs(t, err, filestore.ErrUnavailable)
	_, err = storage.Get(t.Context(), "k", 1)
	require.ErrorIs(t, err, filestore.ErrUnavailable)
	require.ErrorIs(t, storage.Put(t.Context(), "k", "image/png", []byte("1")), filestore.ErrUnavailable)
	require.ErrorIs(t, storage.Delete(t.Context(), "k"), filestore.ErrUnavailable)
	_, err = storage.SignGet(t.Context(), "k")
	require.ErrorIs(t, err, filestore.ErrUnavailable)
}
