package imports_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/imports"
)

// exists reports whether the run is still stored.
func (f fixture) exists(t *testing.T, ref imports.Ref) bool {
	t.Helper()
	return f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE id = $1`, ref.ID) == 1
}

// A new upload of the Company mode takes only the unstarted previews of this module, Company, and person.
func TestReplacePreviewsTakesOnlyTheOwnUnstartedPreviews(t *testing.T) {
	f := newFixture(t)
	other := f
	other.who.AccountID = f.kit.NewAccount(t)
	own, second := f.newRun(t, f.ptA), f.newRun(t, f.ptA)
	theirs := other.newRun(t, f.ptA)
	elsewhere := f.newRun(t, f.ptB)
	module2 := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.Module = "lain" })
	_, batchRuns := f.newBatch(t, 0, 0, f.ptA)
	done := f.running(t, f.ptA)
	require.NoError(t, f.finish(t, done))

	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		return imports.ReplacePreviews(ctx, tx, module, f.ptA, f.who.AccountID)
	}))

	assert.False(t, f.exists(t, own))
	assert.False(t, f.exists(t, second))
	for name, ref := range map[string]imports.Ref{
		"another person": theirs, "another Company": elsewhere, "another module": module2,
		"a run of a batch": batchRuns[0], "an ended run": done,
	} {
		assert.True(t, f.exists(t, ref), name)
	}
}

// A new upload of the Group mode takes the previews of the earlier ready batches of this module and person, and each
// of these batches without a run.
func TestReplaceBatchPreviewsTakesOnlyTheOwnReadyBatches(t *testing.T) {
	f := newFixture(t)
	other := f
	other.who.AccountID = f.kit.NewAccount(t)
	gone, goneRuns := f.newBatch(t, 0, 0, f.ptA, f.ptB)
	unknownOnly, _ := f.newBatch(t, 1, 0)
	half, halfRuns := f.newBatch(t, 0, 0, f.ptA, f.ptB)
	require.NoError(t, f.start(t, halfRuns[0], imports.Skip))
	theirs, theirRuns := other.newBatch(t, 0, 0, f.ptA)
	unready := f.unreadyBatch(t, f.ptA)
	running := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.BatchID = &unready })
	company := f.newRun(t, f.ptA)
	fresh := f.unreadyBatch(t, f.ptA)
	freshRun := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.BatchID = &fresh })
	var replaced imports.Replaced
	require.NoError(t, f.inTx(t, func(ctx context.Context, tx pgx.Tx) (err error) {
		replaced, err = imports.ReadyBatch(ctx, tx, f.who, module, fresh, 0, 0)
		return err
	}))

	require.NoError(t, f.store().ReplaceBatchPreviews(t.Context(), replaced))

	for _, ref := range append(goneRuns, halfRuns[1]) {
		assert.False(t, f.exists(t, ref))
	}
	for name, ref := range map[string]imports.Ref{
		"a started run": halfRuns[0], "another person": theirRuns[0], "an upload that runs": running,
		"a Company upload": company, "the new upload": freshRun,
	} {
		assert.True(t, f.exists(t, ref), name)
	}
	var kept []uuid.UUID
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `SELECT array_agg(id ORDER BY id) FROM import_batches`).Scan(&kept))
	assert.Equal(t, []uuid.UUID{half, theirs, unready, fresh}, kept, "gone: %s, %s", gone, unknownOnly)
}
