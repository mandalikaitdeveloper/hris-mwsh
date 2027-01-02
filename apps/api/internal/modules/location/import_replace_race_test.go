package location_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// holdAt makes each statement of the event on the table wait until release runs. The event is for example
// "INSERT ON import_runs".
func (i importer) holdAt(t *testing.T, event string) (release func()) {
	t.Helper()
	i.exec(t, `CREATE FUNCTION hold_event() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			PERFORM pg_advisory_xact_lock_shared(4242); RETURN NEW; END $$;
		CREATE TRIGGER hold_event BEFORE `+event+` FOR EACH ROW EXECUTE FUNCTION hold_event()`)
	tx, err := i.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) })
	_, err = tx.Exec(t.Context(), `SELECT pg_advisory_xact_lock(4242)`)
	require.NoError(t, err)
	return func() {
		t.Helper()
		require.NoError(t, tx.Commit(t.Context()))
	}
}

// BR28, AB13: two uploads of one person at the same moment leave the preview of the one that ends last, only.
func TestTwoUploadsAtOnceLeaveOnePreview(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		// The first upload waits in its last write, before its commit. The second one then runs beside it.
		event := "INSERT ON import_runs"
		if m.name == groupMode.name {
			event = "UPDATE ON import_batches"
		}
		release := i.holdAt(t, event)

		files := [][]byte{i.fileOf(t, "A"), i.fileOf(t, "B")}
		answers := make([]testkit.Response, len(files))
		var wg sync.WaitGroup
		for n, file := range files {
			wg.Go(func() { answers[n] = i.upload(t, file) })
		}
		i.kit.WaitForLockWaiters(t, 2)
		release()
		wg.Wait()

		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs`))
		if m.name == groupMode.name {
			require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_batches`))
		}
		// The replaced upload can be gone already when it reads its own answer.
		statuses := []int{answers[0].Status, answers[1].Status}
		require.Contains(t, statuses, http.StatusCreated, "%s %s", answers[0].Body, answers[1].Body)
		require.Subset(t, []int{http.StatusCreated, http.StatusNotFound}, statuses, "%s %s", answers[0].Body, answers[1].Body)
	})
}

// BR28: an upload that fails after the file was read keeps the old preview.
func TestAFailedUploadKeepsThePreview(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		old := i.preview(t, i.fileOf(t, "A")).ID
		i.exec(t, `CREATE FUNCTION refuse_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
				RAISE EXCEPTION 'refused'; END $$;
			CREATE TRIGGER refuse_insert BEFORE INSERT ON import_runs FOR EACH ROW EXECUTE FUNCTION refuse_insert()`)

		require.Equal(t, http.StatusInternalServerError, i.upload(t, i.fileOf(t, "B")).Status)

		require.Equal(t, http.StatusOK, i.get(t, "/"+old).Status)
	})
}

// The new batch of the Group mode is stored before the old previews go. A failure of that deletion does not fail the
// upload: the clean-up takes what stays.
func TestAGroupUploadSucceedsWhenTheOldPreviewCannotGo(t *testing.T) {
	i := replacer(t, groupMode)
	old := i.preview(t, i.fileOf(t, "A")).ID
	i.exec(t, `CREATE FUNCTION refuse_delete() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse_delete BEFORE DELETE ON import_runs FOR EACH ROW EXECUTE FUNCTION refuse_delete()`)

	fresh := i.preview(t, i.fileOf(t, "B")).ID

	require.Equal(t, http.StatusOK, i.get(t, "/"+fresh).Status)
	require.Equal(t, http.StatusOK, i.get(t, "/"+old).Status)
}
