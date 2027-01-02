package imports

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/db"
)

const batchPage = 500 // the batches of one step of the clean-up

// EndStale ends the runs without progress for 15 minutes as failed with the code stopped, with an audit entry each
// (J11). It returns how many it ended. It is safe to repeat (J03). An error in one Company does not stop the others.
func (s *Store) EndStale(ctx context.Context) (int64, error) {
	var ended int64
	err := s.eachCompany(ctx, func(ctx context.Context, companyID uuid.UUID) error {
		var runs []endedRun
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			if runs, err = endStaleRuns(ctx, tx, companyID, staleAfter); err != nil {
				return err
			}
			// A Company has at most one such run per module.
			for _, run := range runs {
				if err := recordFailed(ctx, tx, companyID, run.Module, run.ID, FailureStopped); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		ended += int64(len(runs))
		return nil
	})
	return ended, err
}

// CleanupResult counts what one clean-up removed: old previews, runs that lost their rows, and batches.
type CleanupResult struct{ Previews, Rows, Batches int64 }

// Cleanup deletes the previews that nobody started for 1 day, empties the rows of rows_changed after 7 days, and
// deletes the batches of 1 day that have no run (BR28). It is safe to repeat (J03). It writes no audit entry: it
// is a system actor, and the upload and the end wrote theirs. An error in one Company does not stop the others.
func (s *Store) Cleanup(ctx context.Context) (CleanupResult, error) {
	var result CleanupResult
	runsErr := s.eachCompany(ctx, func(ctx context.Context, companyID uuid.UUID) error {
		var previews, rows int64
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			if previews, err = deleteOldPreviews(ctx, tx, companyID, previewKept); err != nil {
				return err
			}
			rows, err = emptyOldRows(ctx, tx, companyID, changedRowsKept)
			return err
		})
		if err != nil {
			return err
		}
		result.Previews += previews
		result.Rows += rows
		return nil
	})
	return result, errors.Join(runsErr, s.cleanupBatches(ctx, &result))
}

// cleanupBatches reads the runs Company by Company, because the policy hides them without one. A batch is older than
// 1 day here, so no upload still adds a run to it.
func (s *Store) cleanupBatches(ctx context.Context, result *CleanupResult) error {
	var after uuid.UUID
	var failures []error
	for {
		var page []batchCompanies
		err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			page, err = oldBatches(ctx, tx, after, previewKept, batchPage)
			return err
		})
		if err != nil {
			return errors.Join(append(failures, err)...)
		}
		if err := s.settleBatches(ctx, page, result); err != nil {
			failures = append(failures, err)
		}
		if len(page) < batchPage || ctx.Err() != nil {
			return errors.Join(append(failures, ctx.Err())...)
		}
		after = page[len(page)-1].ID
	}
}

// batchesByCompany says for each Company which of the batches can have a run there.
func batchesByCompany(batches []batchCompanies) map[uuid.UUID][]uuid.UUID {
	byCompany := map[uuid.UUID][]uuid.UUID{}
	for _, batch := range batches {
		for _, companyID := range batch.CompanyIDs {
			byCompany[companyID] = append(byCompany[companyID], batch.ID)
		}
	}
	return byCompany
}

// settleBatches deletes the batches of the page without a run, and empties the ones whose runs keep no rows. A batch
// of a Company that it cannot read stays as it is. No upload still adds a run to a batch of the page.
func (s *Store) settleBatches(ctx context.Context, page []batchCompanies, result *CleanupResult) error {
	live := map[uuid.UUID]bool{} // batch → a run of it is live; a batch without a run has no entry
	var unread []uuid.UUID
	var failures []error
	for companyID, ids := range batchesByCompany(page) {
		var runs []batchRuns
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			runs, err = runsOfBatches(ctx, tx, companyID, ids)
			return err
		})
		if err != nil {
			unread = append(unread, ids...)
			failures = append(failures, fmt.Errorf("read runs of company %s: %w", companyID, err))
			continue
		}
		for _, run := range runs {
			live[run.BatchID] = live[run.BatchID] || run.Live
		}
	}
	var gone, quiet []uuid.UUID
	for _, batch := range page {
		isLive, hasRun := live[batch.ID]
		switch {
		case slices.Contains(unread, batch.ID):
		case !hasRun:
			gone = append(gone, batch.ID)
		case !isLive:
			quiet = append(quiet, batch.ID)
		}
	}
	var deleted int64
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		if deleted, err = deleteBatches(ctx, tx, gone); err != nil {
			return err
		}
		return emptyBatches(ctx, tx, quiet)
	})
	if err == nil {
		result.Batches += deleted
	}
	return errors.Join(append(failures, err)...)
}

// eachCompany runs fn for every Company, active or not, and joins the errors. The end of ctx stops it.
func (s *Store) eachCompany(ctx context.Context, fn func(ctx context.Context, companyID uuid.UUID) error) error {
	var companies []uuid.UUID
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		companies, err = companyIDs(ctx, tx)
		return err
	})
	if err != nil {
		return err
	}
	var failures []error
	for _, companyID := range companies {
		if err := fn(ctx, companyID); err != nil {
			failures = append(failures, fmt.Errorf("company %s: %w", companyID, err))
		}
		if ctx.Err() != nil {
			failures = append(failures, ctx.Err())
			break
		}
	}
	return errors.Join(failures...)
}
