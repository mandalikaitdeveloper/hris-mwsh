// Package migrations embeds the goose migrations, so a deploy needs only the migrate binary.
package migrations

import "embed"

// Files holds every file that decides the schema or its rows: the SQL migrations, the Go migration, and its data. It
// also holds the licences of that data, so each copy of the data has its notice.
//
//go:embed *.sql provider.go regions.go regions.tsv LICENSE-wilayah LICENSE-kodepos
var Files embed.FS
