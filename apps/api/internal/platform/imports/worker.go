package imports

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
)

// The functions of a worker run in db.InCompany with companyID. A job takes the run in a short transaction of its
// own (Take). Then one transaction locks it (Lock), writes the rows of the module, and ends it (Finish, Fail, or
// FailRowsChanged). ErrEnded means that the run ended elsewhere: the job writes nothing and stops without a retry.

// Take sets a pending or running run to running, which counts as progress for the schedule that ends a dead run.
func Take(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Run, error) {
	return takeRun(ctx, tx, companyID, id)
}

// Lock locks a running run until the transaction ends, and returns its rows. A second attempt of the job waits
// here, and then gets ErrEnded (J03). The schedule waits too.
func Lock(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Run, []byte, error) {
	return lockRun(ctx, tx, companyID, id)
}

// Finish ends a running run as done. The counts are added to the ones of the upload, and the rows go away.
func Finish(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, counts map[string]int) error {
	if counts == nil {
		counts = map[string]int{}
	}
	run, err := finishRun(ctx, tx, companyID, id, counts)
	if err != nil {
		return err
	}
	details := make(map[string]any, len(run.Counts))
	for name, count := range run.Counts {
		details[name] = count
	}
	return record(ctx, tx, actor.System(companyID), run.Module, "finished", id, details)
}

// Fail ends a running run with a code; its rows go away. For a row that became wrong, use FailRowsChanged.
func Fail(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, code string) error {
	if code == FailureRowsChanged {
		return fmt.Errorf("the code %q needs the rows: use FailRowsChanged", code)
	}
	run, err := failRun(ctx, tx, companyID, id, code)
	if err != nil {
		return err
	}
	return recordFailed(ctx, tx, companyID, run.Module, id, code)
}

// FailRowsChanged ends a running run because a row became wrong after the preview (BR31). It keeps the new rows with
// their reasons and the new numbers of wrong rows.
func FailRowsChanged(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, rows []byte, wrong, wrongOnUpdate int) error {
	run, err := failRunWithRows(ctx, tx, companyID, id, rows, wrong, wrongOnUpdate)
	if err != nil {
		return err
	}
	return recordFailed(ctx, tx, companyID, run.Module, id, FailureRowsChanged)
}

func recordFailed(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, module string, id uuid.UUID, code string) error {
	return record(ctx, tx, actor.System(companyID), module, "failed", id, map[string]any{"code": code})
}
