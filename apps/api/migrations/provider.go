package migrations

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

// NewProvider makes the provider of every migration, SQL and Go. Each program and each test uses it, so none of them
// can miss one. The Go migration is named here and never registered globally.
func NewProvider(db *sql.DB, options ...goose.ProviderOption) (*goose.Provider, error) {
	own := []goose.ProviderOption{goose.WithDisableGlobalRegistry(true), goose.WithGoMigrations(regionsMigration())}
	return goose.NewProvider(goose.DialectPostgres, db, Files, append(own, options...)...)
}
