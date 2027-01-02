package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
	"hris/api/migrations"
)

// The command applies the SQL and the Go migrations: the region rows come from a Go one.
func TestTheCommandAppliesEveryMigration(t *testing.T) {
	kit := testkit.NewDB(t)
	url := kit.Owner.Config().ConnString()
	conn, err := sql.Open("pgx", url)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	provider, err := migrations.NewProvider(conn)
	require.NoError(t, err)
	_, err = provider.DownTo(context.WithoutCancel(t.Context()), 0)
	require.NoError(t, err)

	require.NoError(t, run(t.Context(), url))

	require.Equal(t, 83762, kit.Count(t, `SELECT count(*) FROM villages`))
}
