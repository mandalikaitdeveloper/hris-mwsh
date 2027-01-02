// Package testkit gives a test a real database. Only _test.go files import it, and a test that uses it lives in the
// external package <name>_test.
package testkit

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver of goose
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/migrations"
)

// Every database of a test starts with this name. The kit never creates or drops another one (ADR 0002).
const prefix = "hris_core_test_"

// DB is one fresh, migrated database.
type DB struct {
	Owner *pgxpool.Pool // fixtures and assertions; a superuser sees every Company
	App   *pgxpool.Pool // the code under test; the role hris_app, with the policies active

	accounts atomic.Uint32 // the next username
}

// NewDB makes a database for one test and drops it at the end. A missing server fails the test (T05).
func NewDB(t *testing.T) *DB {
	t.Helper()
	ctx := t.Context()
	ownerURL, appURL := env(t, "TEST_DATABASE_URL"), env(t, "TEST_APP_DATABASE_URL")
	template := ensureTemplate(t, ownerURL)

	name := prefix + strings.ReplaceAll(uuid.New().String(), "-", "")
	// The template holds all regions, and a file copy is faster than the default WAL copy.
	exec(t, ownerURL, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()+` TEMPLATE `+pgx.Identifier{template}.Sanitize()+
		` STRATEGY FILE_COPY`)
	t.Cleanup(func() {
		exec(t, ownerURL, `DROP DATABASE `+pgx.Identifier{name}.Sanitize()+` WITH (FORCE)`)
	})

	owner, err := pgxpool.New(ctx, withDatabase(t, ownerURL, name))
	require.NoError(t, err)
	t.Cleanup(owner.Close)
	app, err := db.Open(ctx, withDatabase(t, appURL, name), 10, func(c *pgxpool.Config) {
		c.ConnConfig.Tracer = statementCounter{}
	})
	require.NoError(t, err)
	t.Cleanup(app.Close)
	return &DB{Owner: owner, App: app}
}

// ensureTemplate migrates one template per state of the migrations. All test packages share it.
func ensureTemplate(t *testing.T, ownerURL string) string {
	t.Helper()
	ctx := t.Context()
	name := prefix + "template_" + filesHash(t, migrations.Files)
	conn, err := pgx.Connect(ctx, ownerURL)
	require.NoError(t, err, "PostgreSQL must run")
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }() // the lock ends with the connection

	// Test packages run in parallel processes, so a lock in PostgreSQL lets one of them migrate.
	_, err = conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext($1))`, name)
	require.NoError(t, err)
	var exists bool
	require.NoError(t, conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists))
	if exists {
		return name
	}
	// The name becomes final after the last migration, so a broken run never leaves a half template.
	draft := name + "_draft"
	exec(t, ownerURL, `DROP DATABASE IF EXISTS `+pgx.Identifier{draft}.Sanitize()+` WITH (FORCE)`)
	exec(t, ownerURL, `CREATE DATABASE `+pgx.Identifier{draft}.Sanitize())
	migrate(t, withDatabase(t, ownerURL, draft))
	exec(t, ownerURL, `ALTER DATABASE `+pgx.Identifier{draft}.Sanitize()+` RENAME TO `+pgx.Identifier{name}.Sanitize())
	return name
}

func migrate(t *testing.T, databaseURL string) {
	t.Helper()
	conn, err := sql.Open("pgx", databaseURL)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	provider, err := migrations.NewProvider(conn)
	require.NoError(t, err)
	_, err = provider.Up(t.Context())
	require.NoError(t, err)
}

// filesHash covers the name and the content of every file, so a changed SQL, Go, or data file makes a new template.
func filesHash(t *testing.T, fsys fs.FS) string {
	t.Helper()
	sum := sha256.New()
	require.NoError(t, fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(fsys, path)
		sum.Write([]byte(path))
		sum.Write(content)
		return err
	}))
	return hex.EncodeToString(sum.Sum(nil))[:12]
}

func exec(t *testing.T, databaseURL, statement string) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context()) // a cleanup runs after the test context ended
	conn, err := pgx.Connect(ctx, databaseURL)
	require.NoError(t, err)
	defer func() { _ = conn.Close(ctx) }() // a short admin connection
	_, err = conn.Exec(ctx, statement)
	require.NoError(t, err)
}

func env(t *testing.T, name string) string {
	t.Helper()
	value := os.Getenv(name)
	require.NotEmpty(t, value, "%s is not set (AGENTS.md → Local setup)", name)
	return value
}

func withDatabase(t *testing.T, raw, name string) string {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	u.Path = "/" + name
	return u.String()
}
