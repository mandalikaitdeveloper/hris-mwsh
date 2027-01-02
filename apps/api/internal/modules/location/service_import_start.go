package location

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
)

// The start makes a preview pending and inserts its job in one transaction (J02). The worker writes the rows.

// StartImport starts the run of the Company of the caller with this choice for the rows whose code exists.
// Errors: ErrCompanyNotFound, imports.ErrNotFound, imports.ErrHasErrors (first), imports.ErrNotPreview,
// imports.ErrBusy.
func (s *Service) StartImport(
	ctx context.Context, caller actor.Actor, id uuid.UUID, existing imports.Existing,
) (LocationImportDTO, error) {
	ref := imports.Ref{Module: importModule, CompanyID: caller.CompanyID, ID: id}
	err := s.inTx(ctx, caller, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		return s.startRun(ctx, tx, caller, ref, existing)
	})
	if errors.Is(err, imports.ErrBusy) {
		if markErr := s.markBusy(ctx, ref); markErr != nil {
			return LocationImportDTO{}, markErr
		}
	}
	if err != nil {
		return LocationImportDTO{}, err
	}
	return s.Import(ctx, caller, id)
}

// StartGroupImport starts the runs of a batch that are still previews, each in its own transaction. The wrong rows of
// the whole file come first (BR25). It succeeds when the batch had a preview, also when each Company is busy. An
// unexpected error of one Company is logged and does not hide what already started.
// Errors: imports.ErrNotFound, imports.ErrHasErrors, imports.ErrNotPreview for a batch without a preview.
func (s *Service) StartGroupImport(
	ctx context.Context, caller actor.Actor, id uuid.UUID, existing imports.Existing,
) (LocationImportDTO, error) {
	var none LocationImportDTO
	var batch imports.Batch
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		batch, err = imports.FindBatch(ctx, tx, importModule, id)
		return err
	})
	if err != nil {
		return none, err
	}
	if batch.Blocks(existing) {
		return none, imports.ErrHasErrors
	}
	previews, started := 0, 0
	var failures []error
	for _, companyID := range batch.CompanyIDs {
		ref := imports.Ref{Module: importModule, CompanyID: companyID, BatchID: id}
		switch err := s.startOfBatch(ctx, caller, ref, existing); {
		case err == nil:
			previews, started = previews+1, started+1
		case errors.Is(err, imports.ErrBusy):
			previews++
		// No preview: another start took it, the clean-up removed it, or the Company is closed now.
		case errors.Is(err, imports.ErrNotPreview), errors.Is(err, imports.ErrNotFound), errors.Is(err, ErrCompanyNotFound):
		default:
			failures = append(failures, fmt.Errorf("company %s: %w", companyID, err))
		}
	}
	switch {
	case len(failures) > 0 && started == 0:
		return none, errors.Join(failures...)
	case len(failures) > 0:
		slog.ErrorContext(ctx, "import start of a company failed", "batch_id", id, "error", errors.Join(failures...))
	case previews == 0:
		return none, imports.ErrNotPreview
	}
	return s.GroupImport(ctx, caller, id)
}

// startOfBatch starts the run of one Company of a batch. A busy one is marked in a transaction of its own.
func (s *Service) startOfBatch(ctx context.Context, caller actor.Actor, ref imports.Ref, existing imports.Existing) error {
	err := s.inTx(ctx, caller, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		run, err := imports.FindBatchRun(ctx, tx, ref.Module, ref.CompanyID, ref.BatchID)
		if err != nil {
			return err
		}
		if ref.ID = run.ID; run.Status != imports.Previewed {
			return imports.ErrNotPreview
		}
		return s.startRun(ctx, tx, caller, ref, existing)
	})
	if errors.Is(err, imports.ErrBusy) {
		if markErr := s.markBusy(ctx, ref); markErr != nil {
			return markErr
		}
	}
	return err
}

// startRun changes the run and inserts its job in the transaction of db.InCompany with ref.CompanyID.
func (s *Service) startRun(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, ref imports.Ref, existing imports.Existing,
) error {
	if _, err := imports.Start(ctx, tx, caller, ref, existing); err != nil {
		return err
	}
	if _, err := s.jobs.InsertTx(ctx, tx, ImportArgs{CompanyID: ref.CompanyID, RunID: ref.ID}, nil); err != nil {
		return fmt.Errorf("insert import job: %w", err)
	}
	return nil
}

// markBusy keeps on the preview that another import runs. ErrBusy broke its transaction, so this is a new one.
func (s *Service) markBusy(ctx context.Context, ref imports.Ref) error {
	return db.InCompany(ctx, s.pool, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		return imports.MarkBusy(ctx, tx, ref)
	})
}
