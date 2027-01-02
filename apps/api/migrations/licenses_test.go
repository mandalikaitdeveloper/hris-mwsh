package migrations_test

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/migrations"
)

// ADR 0029: the MIT licence of the region data asks for its notice in each copy, so the binary carries it.
func TestTheBinaryCarriesTheLicencesOfTheRegionData(t *testing.T) {
	for _, name := range []string{"LICENSE-wilayah", "LICENSE-kodepos"} {
		content, err := fs.ReadFile(migrations.Files, name)
		require.NoError(t, err, name)
		require.Contains(t, string(content), "MIT License", name)
		require.Contains(t, string(content), "Copyright (c)", name)
	}
}
