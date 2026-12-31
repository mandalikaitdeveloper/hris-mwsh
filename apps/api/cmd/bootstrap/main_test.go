package main

import (
	"bytes"
	"crypto/sha256"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

func ownerURL(kit *testkit.DB) string { return kit.Owner.Config().ConnString() }

// AC41: the command prints the username and the token once, and the log holds neither.
func TestTheCommandPrintsTheLinkOfTheFirstHolderOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	var out, logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	err := run(t.Context(), []string{"-name", "Rudi Hartono", "-email", "rudi@contoh.id"}, ownerURL(kit), &out)

	require.NoError(t, err)
	printed := regexp.MustCompile(`Nama pengguna: ([A-Z]{3})\nToken tautan aktivasi: (\S+)\n`).FindStringSubmatch(out.String())
	require.Len(t, printed, 3, "output: %s", out.String())
	hash := sha256.Sum256([]byte(printed[2]))
	require.Equal(t, 1, kit.Count(t, `
		SELECT count(*) FROM access_links l JOIN accounts a ON a.id = l.account_id
		WHERE a.username = $1 AND l.token_hash = $2`, strings.ToLower(printed[1]), hash[:]))
	require.NotContains(t, logged.String(), printed[2])

	out.Reset()
	require.Error(t, run(t.Context(), []string{"-name", "Sari Dewi"}, ownerURL(kit), &out))
	require.Empty(t, out.String())
}

// The command runs only once ever, so a wrong call must change nothing.
func TestAWrongCallOfTheCommandChangesNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	url := ownerURL(kit)

	for name, call := range map[string]struct {
		args []string
		url  string
		want string
	}{
		"a name without quotes": {args: []string{"-name", "Rudi", "Hartono"}, url: url, want: "tanda kutip"},
		"no name":               {url: url, want: "nama wajib diisi"},
		"unknown flag":          {args: []string{"-nama", "Rudi"}, url: url, want: "flag provided but not defined"},
		"no database":           {args: []string{"-name", "Rudi"}, want: "MIGRATE_DATABASE_URL is not set"},
		"a bad url":             {args: []string{"-name", "Rudi"}, url: "postgres://u:rahasia@[", want: "MIGRATE_DATABASE_URL is not valid"},
	} {
		var out bytes.Buffer
		err := run(t.Context(), call.args, call.url, &out)
		require.ErrorContains(t, err, call.want, name)
		require.NotContains(t, err.Error(), "rahasia", name) // S04
		require.Empty(t, out.String(), name)
	}

	require.Zero(t, kit.Count(t, `SELECT count(*) FROM accounts`))
}
