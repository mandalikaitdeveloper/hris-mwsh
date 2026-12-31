package filestore

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/db"
)

const (
	keptFor      = 24 * 60 * 60 // seconds: a row stays one day after its end (D11, company/data.md)
	cleanupBatch = 10           // rows of one step: each needs a call of the storage, and the job has a timeout (J12)
)

// CleanupResult counts the rows that one run deleted.
type CleanupResult struct{ Uploads int64 }

// Cleanup deletes the objects and then the rows of ended uploads. It is safe to repeat (J03). An error in one Company
// does not stop the later ones; the errors come back joined. The end of ctx stops the run. After an error, the result
// counts the steps that are done, and the rows that are left stay for the next run. It writes no audit entry:
// it is a system actor, and the start and the completion wrote theirs.
//
// The temporary object always goes. The final object goes only without a completion: Complete runs in the transaction
// that shows it.
func (f *Files) Cleanup(ctx context.Context) (CleanupResult, error) {
	var result CleanupResult
	var companies []uuid.UUID
	err := db.InTx(ctx, f.pool, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		companies, err = companyIDs(ctx, tx)
		return err
	})
	if err != nil {
		return result, err
	}
	var failures []error
	for _, companyID := range companies {
		if err := f.cleanupCompany(ctx, companyID, &result); err != nil {
			failures = append(failures, fmt.Errorf("clean up company %s: %w", companyID, err))
		}
		if ctx.Err() != nil {
			failures = append(failures, ctx.Err())
			break
		}
	}
	return result, errors.Join(failures...)
}

func (f *Files) cleanupCompany(ctx context.Context, companyID uuid.UUID, result *CleanupResult) error {
	// A full batch can leave more rows.
	for size := cleanupBatch; size == cleanupBatch; {
		var ended []endedUpload
		err := db.InCompany(ctx, f.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			ended, err = endedUploads(ctx, tx, companyID, keptFor, cleanupBatch)
			return err
		})
		if err != nil || len(ended) == 0 {
			return err
		}
		ids := make([]uuid.UUID, len(ended))
		for i, upload := range ended {
			ids[i] = upload.ID
			if err := f.Delete(ctx, upload.TemporaryKey); err != nil {
				return err
			}
			if upload.Completed {
				continue
			}
			if err := f.Delete(ctx, upload.FinalKey); err != nil {
				return err
			}
		}
		var deleted int64
		err = db.InCompany(ctx, f.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			deleted, err = deleteUploads(ctx, tx, companyID, ids)
			return err
		})
		if err != nil {
			return err
		}
		result.Uploads += deleted
		size = len(ended)
	}
	return nil
}
