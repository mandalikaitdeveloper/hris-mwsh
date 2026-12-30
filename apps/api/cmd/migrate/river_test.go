package main

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/migrations"
)

// River's own migrator does not run (ADR 0003), so our copy of its SQL can fall behind a River update.
func TestRiverMigrationHoldsTheSQLOfTheRiverVersionInUse(t *testing.T) {
	names, err := fs.Glob(migrations.Files, "*_create_river.sql")
	require.NoError(t, err)
	require.Len(t, names, 1)
	raw, err := fs.ReadFile(migrations.Files, names[0])
	require.NoError(t, err)
	up, down, found := strings.Cut(string(raw), "-- +goose Down")
	require.True(t, found)

	migrator, err := rivermigrate.New(riverpgxv5.New(nil), nil)
	require.NoError(t, err)
	versions := migrator.AllVersions()
	require.Greater(t, len(versions), 1)
	// Version 1 only holds River's own migration table.
	for _, version := range versions[1:] {
		assert.Contains(t, normalize(up), normalize(version.SQLUp), "up of version %d", version.Version)
		assert.Contains(t, normalize(down), normalize(version.SQLDown), "down of version %d", version.Version)
	}
}

// normalize drops the schema placeholder, blank lines, and trailing spaces, which do not change the SQL.
func normalize(sql string) string {
	var out strings.Builder
	for line := range strings.Lines(strings.ReplaceAll(sql, "/* TEMPLATE: schema */", "")) {
		if line = strings.TrimRight(line, " \t\r\n"); line != "" {
			out.WriteString(line + "\n")
		}
	}
	return out.String()
}
