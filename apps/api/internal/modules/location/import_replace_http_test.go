package location_test

import (
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

// fileOf is a file of right rows of the mode. The Group mode names the Company with the code PTA.
func (i importer) fileOf(t *testing.T, codes ...string) []byte {
	t.Helper()
	rows := make([]string, len(codes))
	for n, code := range codes {
		if rows[n] = lokasi(code); i.m.name == groupMode.name {
			rows[n] = "PTA;" + rows[n]
		}
	}
	return csvOf(headerOf(i.m), rows...)
}

func replacer(t *testing.T, m mode) importer {
	t.Helper()
	i := newImporter(t, m)
	giveCode(t, i.kit, i.company, "PTA", "PT A")
	return i
}

// S15: a person has one unstarted upload in a mode. A new one replaces it, so previews do not fill the database.
func TestANewUploadReplacesThePreviewOfTheSamePerson(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		theirs := i.colleague(t).preview(t, i.fileOf(t, "Z")).ID
		old := i.preview(t, i.fileOf(t, "A")).ID

		fresh := i.preview(t, i.fileOf(t, "B")).ID

		testkit.RequireError(t, i.get(t, "/"+old), http.StatusNotFound, apierror.CodeNotFound)
		testkit.RequireError(t, i.start(t, old, "skip"), http.StatusNotFound, apierror.CodeNotFound)
		require.Equal(t, http.StatusOK, i.get(t, "/"+fresh).Status)
		require.Equal(t, http.StatusOK, i.get(t, "/"+theirs).Status, "the preview of another person stays")
		require.Equal(t, 2, i.count(t, `SELECT count(*) FROM import_runs`))
		if m.name == groupMode.name {
			require.Equal(t, 2, i.count(t, `SELECT count(*) FROM import_batches`), "a batch goes with its last run")
		}
	})
}

// A refused file deletes nothing.
func TestARefusedFileKeepsThePreview(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		old := i.preview(t, i.fileOf(t, "A")).ID

		testkit.RequireError(t, i.upload(t, []byte("PK\x03\x04")), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)

		require.Equal(t, http.StatusOK, i.get(t, "/"+old).Status)
	})
}

// A started run stays, and so does its batch; only what is still a preview goes.
func TestANewUploadKeepsTheStartedRunAndItsBatch(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := replacer(t, m)
		started := i.preview(t, i.fileOf(t, "A")).ID
		i.started(t, started, "skip")

		i.preview(t, i.fileOf(t, "B"))

		require.Equal(t, http.StatusOK, i.get(t, "/"+started).Status)
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'pending'`))
		require.Len(t, i.jobs(t), 1)
	})
}

// D12: a start of the old preview and the new upload meet on its row. The first one wins, and no run is left without
// its job or a job without its run.
func TestAStartAgainstTheNextUpload(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		for name, startFirst := range map[string]bool{"the start first": true, "the upload first": false} {
			t.Run(name, func(t *testing.T) {
				i := replacer(t, m)
				old := i.preview(t, i.fileOf(t, "A")).ID
				next := i.fileOf(t, "B")
				release := i.holdRuns(t)

				var started, uploaded testkit.Response
				var wg sync.WaitGroup
				calls := []func(){
					func() { started = i.start(t, old, "skip") },
					func() { uploaded = i.upload(t, next) },
				}
				if !startFirst {
					calls[0], calls[1] = calls[1], calls[0]
				}
				for n, call := range calls {
					wg.Go(call)
					i.kit.WaitForLockWaiters(t, n+1)
				}
				release()
				wg.Wait()

				require.Equal(t, http.StatusCreated, uploaded.Status, "%s", uploaded.Body)
				require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'previewed'`), "the new one")
				pending := i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'pending'`)
				require.Len(t, i.jobs(t), pending)
				if startFirst {
					require.Equal(t, http.StatusAccepted, started.Status, "%s", started.Body)
					require.Equal(t, 1, pending)
					return
				}
				require.Contains(t, []int{http.StatusNotFound, http.StatusConflict}, started.Status, "%s", started.Body)
				require.Zero(t, pending)
			})
		}
	})
}
