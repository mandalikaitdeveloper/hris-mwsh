// Package migrations embeds the goose migrations, so a deploy needs only the migrate binary.
package migrations

import "embed"

// Files holds every migration of the database.
//
//go:embed *.sql
var Files embed.FS
