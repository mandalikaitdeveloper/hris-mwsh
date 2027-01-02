package imports

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
)

// record writes the audit entry "<module>_import.<verb>" in the transaction of the change (S02). Its Company is the
// one of the actor; the details hold counts and codes, never a value of a row (S28).
func record(ctx context.Context, tx pgx.Tx, who actor.Actor, module, verb string, id uuid.UUID, details map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{Actor: who, Action: module + "_import." + verb, EntityID: id, Details: details})
}

// CreateRun stores a preview in the transaction of db.InCompany with the Company of n, with its audit entry. It
// returns the id. The run is of who.AccountID.
func CreateRun(ctx context.Context, tx pgx.Tx, who actor.Actor, n NewRun) (uuid.UUID, error) {
	n.IgnoredColumns = cutIgnored(n.IgnoredColumns)
	if n.BatchID != nil {
		n.IgnoredColumns = []string{}
	}
	if n.Counts == nil {
		n.Counts = map[string]int{}
	}
	if n.Rows == nil {
		n.Rows = []byte{}
	}
	id := uuid.NewV7()
	if err := insertRun(ctx, tx, id, who.AccountID, n); err != nil {
		return uuid.Nil(), err
	}
	details := map[string]any{"wrong": n.Wrong, "wrong_on_update": n.WrongOnUpdate}
	for name, count := range n.Counts {
		details[name] = count
	}
	who.CompanyID = n.CompanyID // the Group mode has no Company of its own
	return id, record(ctx, tx, who, n.Module, "uploaded", id, details)
}

// cutIgnored keeps the first 20 names, each of at most 60 characters.
func cutIgnored(names []string) []string {
	cut := make([]string, 0, min(len(names), maxIgnored))
	for _, name := range names[:min(len(names), maxIgnored)] {
		if runes := []rune(name); len(runes) > maxIgnoredLength {
			name = string(runes[:maxIgnoredLength])
		}
		cut = append(cut, name)
	}
	return cut
}

// FindRun reads a run in db.InCompany with ref.CompanyID. ErrNotFound covers another Company, module, or mode.
func FindRun(ctx context.Context, tx pgx.Tx, ref Ref) (Run, error) { return findRun(ctx, tx, ref) }

// FindBatchRun reads the run of one Company in a batch, in db.InCompany with companyID. ErrNotFound means that the
// batch has no run there (a preview that the clean-up took).
func FindBatchRun(ctx context.Context, tx pgx.Tx, module string, companyID, batchID uuid.UUID) (Run, error) {
	id, err := findBatchRunID(ctx, tx, module, companyID, batchID)
	if err != nil {
		return Run{}, err
	}
	return findRun(ctx, tx, Ref{Module: module, CompanyID: companyID, ID: id, BatchID: batchID})
}

// Starter returns the Account that started the run, from the audit entry of the start, which Start writes in the same
// transaction. It is not always the one that uploaded the file. It runs in db.InCompany with companyID.
// ErrNotFound means that the run was never started.
func Starter(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, module string, id uuid.UUID) (uuid.UUID, error) {
	return findStarter(ctx, tx, companyID, module+"_import.started", id)
}

// Rows reads the rows of a run as the module stored them, in db.InCompany. ErrRowsGone means that they are gone.
func Rows(ctx context.Context, tx pgx.Tx, ref Ref) ([]byte, error) {
	rows, err := readRows(ctx, tx, ref)
	if err == nil && len(rows) == 0 {
		return nil, ErrRowsGone
	}
	return rows, err
}

// Start makes a preview pending, with its audit entry. The caller inserts the job with InsertTx in the same
// transaction (J02), which is db.InCompany with ref.CompanyID. It returns ErrHasErrors when a row of the run, or of
// its file, is wrong for existing; ErrNotPreview; or ErrBusy. After ErrBusy the transaction is broken, so the caller
// returns the error and may then call MarkBusy in a new one.
func Start(ctx context.Context, tx pgx.Tx, who actor.Actor, ref Ref, existing Existing) (Run, error) {
	run, err := findRun(ctx, tx, ref)
	if err != nil {
		return Run{}, err
	}
	if run.Blocks(existing) {
		return Run{}, ErrHasErrors
	}
	if run.BatchID != nil {
		batch, err := findBatch(ctx, tx, run.Module, *run.BatchID)
		if err != nil {
			return Run{}, err
		}
		if batch.Blocks(existing) {
			return Run{}, ErrHasErrors
		}
	}
	started, err := startRun(ctx, tx, ref, existing)
	if errors.Is(err, ErrNotPreview) {
		// Another start or the clean-up changed the row first; a deleted run is not found.
		if _, err := findRun(ctx, tx, ref); err != nil {
			return Run{}, err
		}
	}
	if err != nil {
		return Run{}, err
	}
	who.CompanyID = ref.CompanyID
	return started, record(ctx, tx, who, started.Module, "started", started.ID, map[string]any{"existing": existing})
}

// MarkBusy keeps on a preview that its start met another import of the Company. A run that is no preview stays.
func MarkBusy(ctx context.Context, tx pgx.Tx, ref Ref) error { return markBusy(ctx, tx, ref) }

// CreateBatch stores the file of the Group mode in db.InTx. The caller then creates the run of each Company and
// calls ReadyBatch; until then the batch and its runs are not found.
func CreateBatch(ctx context.Context, tx pgx.Tx, who actor.Actor, n NewBatch) (uuid.UUID, error) {
	n.IgnoredColumns = cutIgnored(n.IgnoredColumns)
	if n.CompanyIDs == nil {
		n.CompanyIDs = []uuid.UUID{}
	}
	if n.Rejected == nil {
		n.Rejected = []byte("[]")
	}
	id := uuid.NewV7()
	return id, insertBatch(ctx, tx, id, who.AccountID, n)
}

// ReadyBatch shows a batch after all its runs exist, with the numbers of wrong rows of the whole file, in db.InTx.
// It writes the audit entry of the Group scope.
func ReadyBatch(ctx context.Context, tx pgx.Tx, who actor.Actor, module string, id uuid.UUID, wrong, wrongOnUpdate int) error {
	companies, err := readyBatch(ctx, tx, module, id, wrong, wrongOnUpdate)
	if err != nil {
		return err
	}
	who.CompanyID = uuid.Nil()
	return record(ctx, tx, who, module, "uploaded", id,
		map[string]any{"companies": companies, "wrong": wrong, "wrong_on_update": wrongOnUpdate})
}

// FindBatch reads a ready batch of the module, in db.InTx.
func FindBatch(ctx context.Context, tx pgx.Tx, module string, id uuid.UUID) (Batch, error) {
	return findBatch(ctx, tx, module, id)
}
