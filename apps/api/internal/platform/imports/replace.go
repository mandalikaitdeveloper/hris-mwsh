package imports

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/db"
)

// A new upload replaces the unstarted previews of the same person, so the previews do not fill the database (S15). Two
// uploads of one person meet on an advisory lock, so the second one sees what the first one stored. A start of such a
// preview and the delete meet on its row: the first one wins (D12). These deletes write no audit entry: a preview holds
// no change of a Company, and its upload wrote one.

// ReplacePreviews deletes the previews without a batch of this module, Company, and uploader. It runs in the
// db.InCompany transaction of the new upload, before that upload creates its run. Its lock holds until that
// transaction ends.
func ReplacePreviews(ctx context.Context, tx pgx.Tx, module string, companyID, uploader uuid.UUID) error {
	key := "imports.replace:" + module + ":" + companyID.String() + ":" + uploader.String()
	if err := lockUntilEnd(ctx, tx, key); err != nil {
		return err
	}
	return deletePreviews(ctx, tx, module, companyID, uploader)
}

// Replaced are the earlier ready batches of one uploader. ReadyBatch gives them.
type Replaced struct{ batches []batchCompanies }

// replacedBy locks the uploader until the transaction ends, and lists the batches that are ready now. The caller then
// sets its own batch ready, so of two uploads the second one lists the first one, and never the other way too.
func replacedBy(ctx context.Context, tx pgx.Tx, module string, uploader uuid.UUID) (Replaced, error) {
	if err := lockUntilEnd(ctx, tx, "imports.replace_batch:"+module+":"+uploader.String()); err != nil {
		return Replaced{}, err
	}
	batches, err := readyBatchesOf(ctx, tx, module, uploader)
	return Replaced{batches}, err
}

// ReplaceBatchPreviews deletes the previews of the replaced batches, Company by Company, and then each of these batches
// without a run. It runs after the transaction of ReadyBatch committed. A run that started or ended stays, and so does
// its batch. It is safe to repeat.
func (s *Store) ReplaceBatchPreviews(ctx context.Context, replaced Replaced) error {
	for companyID, ids := range batchesByCompany(replaced.batches) {
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			return deleteBatchPreviews(ctx, tx, companyID, ids)
		})
		if err != nil {
			return err
		}
	}
	var result CleanupResult // the counts matter to the clean-up only
	return s.settleBatches(ctx, replaced.batches, &result)
}
