package pagination

import (
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// FuzzCursor sends random text: no input may panic, and every accepted cursor has the type of the column (T13).
func FuzzCursor(f *testing.F) {
	sort := Sort{Column: Column{Key: "created_at", SQL: "created_at", Kind: Time}, Desc: true}
	valid, err := encode(sort, time.Now(), uuid.NewV7())
	require.NoError(f, err)
	f.Add(valid)
	f.Add("")
	f.Add("eyJzIjoiLWNyZWF0ZWRfYXQifQ")
	f.Fuzz(func(t *testing.T, raw string) {
		seek, err := ParseCursor(raw, sort)
		if err == nil && seek.set {
			require.IsType(t, time.Time{}, seek.value)
		}
	})
}

func TestCursorOfAnotherSortIsRefused(t *testing.T) {
	byName := Sort{Column: Column{Key: "name", SQL: "name", Kind: Text}}
	raw, err := encode(byName, "Ani", uuid.NewV7())
	require.NoError(t, err)

	_, err = ParseCursor(raw, byName)
	require.NoError(t, err)
	byName.Desc = true
	_, err = ParseCursor(raw, byName)
	require.ErrorContains(t, err, "validation_failed")
}

type row struct {
	name string
	id   uuid.UUID
}

func positionOf(r row) (any, uuid.UUID) { return r.name, r.id }

func nameOf(r row) string { return r.name }

func TestAPageCutsTheExtraRowAndItsCursorStartsAfterTheLastShownRow(t *testing.T) {
	byName := Sort{Column: Column{Key: "name", SQL: "name", Kind: Text}}
	rows := []row{{"A", uuid.NewV7()}, {"B", uuid.NewV7()}, {"C", uuid.NewV7()}}

	page, err := Page(rows, 2, byName, positionOf, nameOf)
	require.NoError(t, err)
	require.Equal(t, []string{"A", "B"}, page.Items)
	require.NotNil(t, page.NextCursor)
	seek, err := ParseCursor(*page.NextCursor, byName)
	require.NoError(t, err)
	require.Equal(t, Seek{set: true, value: "B", id: rows[1].id}, seek)

	last, err := Page(rows, 3, byName, positionOf, nameOf)
	require.NoError(t, err)
	require.Len(t, last.Items, 3)
	require.Nil(t, last.NextCursor)

	empty, err := Page([]row{}, 3, byName, positionOf, nameOf)
	require.NoError(t, err)
	require.NotNil(t, empty.Items, "an empty page is [] and not null")
}

func TestOnlyASortOfTheWhitelistReachesTheQuery(t *testing.T) {
	name := Column{Key: "name", SQL: "name", Kind: Text}
	fallback := Sort{Column: name}

	for raw, want := range map[string]Sort{"": fallback, "name": fallback, "-name": {Column: name, Desc: true}} {
		got, err := ParseSort(raw, []Column{name}, fallback)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	_, err := ParseSort("id; DROP TABLE companies", []Column{name}, fallback)
	require.ErrorContains(t, err, "validation_failed")
}

func TestFinishAddsTheCursorTheOrderAndOneRowMore(t *testing.T) {
	byName := Sort{Column: Column{Key: "name", SQL: "name", Kind: Text}, Desc: true}
	args, id := pgx.NamedArgs{}, uuid.NewV7()

	sql := Finish("SELECT id, name FROM t WHERE true", args, byName, Seek{set: true, value: "B", id: id}, 20)

	require.Equal(t, "SELECT id, name FROM t WHERE true AND (name, id) < (@seek_value, @seek_id) ORDER BY name DESC, id DESC LIMIT @limit", sql)
	require.Equal(t, pgx.NamedArgs{"seek_value": "B", "seek_id": id, "limit": 21}, args)
}
