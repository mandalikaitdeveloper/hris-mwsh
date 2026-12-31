package testkit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/filestore"
)

func TestWithFileStorageGivesTheStorageToTheApp(t *testing.T) {
	fake := filestore.NewFake()
	var setup appSetup

	WithFileStorage(fake)(&setup)

	require.Same(t, fake, setup.files)
}
