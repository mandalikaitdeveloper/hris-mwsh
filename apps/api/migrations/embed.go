// Package migrations embeds the goose migrations, so a deploy needs only the migrate binary.
package migrations

import "embed"

// Files holds every file that decides the schema or its rows: the SQL migrations, the Go migration, and its data.
//
//go:embed *.sql provider.go regions.go regions.tsv
var Files embed.FS
