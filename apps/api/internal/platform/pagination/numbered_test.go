package pagination_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/testkit"
)

type numberedRow struct {
	ID   int
	Name string
}

// Five rows: two pairs share a name, and the ids sort the other way than the names.
const numberedSQL = `SELECT id, name FROM (VALUES (5, 'a'), (4, 'b'), (3, 'b'), (2, 'c'), (1, 'c')) AS v(id, name) WHERE id > @least`

func readPage(t *testing.T, kit *testkit.DB, sort pagination.Sort, page, least int) (rows []numberedRow, total int, statements int64) {
	t.Helper()
	statements = testkit.CountStatements(t.Context(), func(ctx context.Context) {
		require.NoError(t, db.ListRead(ctx, kit.App, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
			rows, total, err = pagination.ReadNumbered[numberedRow](
				ctx, tx, numberedSQL, pgx.NamedArgs{"least": least}, sort, pagination.Number{Page: page, Limit: 2})
			return err
		}))
	})
	return rows, total, statements
}

// D05, AC6, AC9: equal names keep one order over the pages, and each page has the same total.
func TestNumberedPagesHoldEachRowOnceInBothDirections(t *testing.T) {
	kit := testkit.NewDB(t)
	byName := pagination.Sort{Column: pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}}
	for name, test := range map[string]struct {
		desc bool
		want []int
	}{
		"up":   {false, []int{5, 3, 4, 1, 2}},
		"down": {true, []int{2, 1, 4, 3, 5}},
	} {
		t.Run(name, func(t *testing.T) {
			byName.Desc = test.desc
			var ids []int
			for page := 1; page <= 3; page++ {
				rows, total, _ := readPage(t, kit, byName, page, 0)
				require.Equal(t, 5, total)
				for _, row := range rows {
					ids = append(ids, row.ID)
				}
			}
			require.Equal(t, test.want, ids)
		})
	}
}

// AC10: the total is true also when nothing is on the page, and the rows are not asked for then.
func TestAPageAfterTheLastOneReadsTheCountOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	byName := pagination.Sort{Column: pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}}

	_, _, full := readPage(t, kit, byName, 3, 0)
	rows, total, after := readPage(t, kit, byName, 4, 0)
	require.Empty(t, rows)
	require.Equal(t, 5, total)
	require.Equal(t, full-1, after)

	rows, total, none := readPage(t, kit, byName, 1, 9)
	require.Empty(t, rows)
	require.Zero(t, total)
	require.Equal(t, full-1, none)
}

func TestANumberedPageNeverHoldsNull(t *testing.T) {
	page := pagination.Numbered(nil, 0, pagination.Number{Page: 1, Limit: 20}, func(row numberedRow) string { return row.Name })
	require.Equal(t, pagination.NumberedPage[string]{Items: []string{}, Total: 0, Page: 1, Limit: 20}, page)
}
