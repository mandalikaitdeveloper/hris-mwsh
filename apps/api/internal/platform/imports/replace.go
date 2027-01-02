package imports

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/db"
)

// A new upload replaces the unstarted previews of the same person, so the previews do not fill the database (S15). A
// start of such a preview and the delete meet on its row: the first one wins (D12). These deletes write no audit
// entry: a preview holds no change of a Company, and its upload wrote one.

// ReplacePreviews deletes the previews without a batch of this module, Company, and uploader. It runs in the
// db.InCompany transaction of the new upload, before that upload creates its run.
func ReplacePreviews(ctx context.Context, tx pgx.Tx, module string, companyID, uploader uuid.UUID) error {
	return deletePreviews(ctx, tx, module, companyID, uploader)
}

// ReplaceBatchPreviews deletes the previews of the ready batches of this module and uploader, Company by Company, and
// then each of these batches without a run. A run that started or ended stays, and so does its batch. A batch that is
// not ready belongs to an upload that runs now, so it stays. It is safe to repeat.
func (s *Store) ReplaceBatchPreviews(ctx context.Context, module string, uploader uuid.UUID) error {
	var batches []batchCompanies
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		batches, err = readyBatchesOf(ctx, tx, module, uploader)
		return err
	})
	if err != nil {
		return err
	}
	for companyID, ids := range batchesByCompany(batches) {
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			return deleteBatchPreviews(ctx, tx, companyID, ids)
		})
		if err != nil {
			return err
		}
	}
	var result CleanupResult // the counts matter to the clean-up only
	return s.settleBatches(ctx, batches, &result)
}
