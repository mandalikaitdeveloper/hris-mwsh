package testkit

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// The name of the template follows every file, so a changed migration or data file never meets an old database.
func TestTheHashOfTheMigrationsFollowsEveryFile(t *testing.T) {
	files := func(name, content string) fstest.MapFS {
		all := fstest.MapFS{
			"1_a.sql":     {Data: []byte("a")},
			"regions.go":  {Data: []byte("b")},
			"regions.tsv": {Data: []byte("c")},
		}
		if name != "" {
			all[name] = &fstest.MapFile{Data: []byte(content)}
		}
		return all
	}
	before := filesHash(t, files("", ""))

	require.Equal(t, before, filesHash(t, files("", "")))
	for _, name := range []string{"1_a.sql", "regions.go", "regions.tsv", "2_new.sql"} {
		require.NotEqual(t, before, filesHash(t, files(name, "changed")), name)
	}
}
