package location

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
)

// The worker writes a run: Take in a short transaction, then one transaction that locks, checks again, writes, and
// ends the run. So a run is complete or has written nothing, and a second attempt is safe (ADR 0030, J03).

// failureRightLost ends a run whose starter may not write any more.
const failureRightLost = "right_lost"

// stopTimeout bounds the end of a run after the last attempt, whose context can be over.
const stopTimeout = 10 * time.Second

var (
	errRightLost   = errors.New("the starter of the import lost the right")
	errRowsChanged = errors.New("rows of the import became wrong")
)

// runEnded reports that the run has its end, so no attempt follows.
func runEnded(err error) bool {
	return errors.Is(err, imports.ErrEnded) || errors.Is(err, errRightLost) || errors.Is(err, errRowsChanged)
}

// RunImport writes the rows of one run. When it fails with no attempt left, the run ends as stopped. An error holds no value
// of a row (S28).
// Errors: imports.ErrEnded, and after an end of the run errRightLost and errRowsChanged.
func (s *Service) RunImport(ctx context.Context, companyID, runID uuid.UUID, attemptsLeft int) error {
	err := s.writeRun(ctx, companyID, runID)
	if err != nil && !runEnded(err) && attemptsLeft <= 0 {
		s.stopRun(ctx, companyID, runID)
	}
	return withoutValues(err)
}

// writeRun runs the two transactions. The locks of the second one, in this order: the run, so a second attempt waits
// and then finds the run ended; the Location count, which only an add takes, and no add takes a row lock after it; the
// stored Locations of the codes of the file by their id, while the form locks one Location only.
func (s *Service) writeRun(ctx context.Context, companyID, runID uuid.UUID) error {
	err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.Take(ctx, tx, companyID, runID)
		return err
	})
	if err != nil {
		return err
	}
	var outcome error // an end of the run that commits
	err = db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		outcome = nil
		run, raw, err := imports.Lock(ctx, tx, companyID, runID)
		if err != nil {
			return err
		}
		if err := lockCount(ctx, tx, companyID); err != nil {
			return err
		}
		allowed, err := s.mayStillImport(ctx, tx, companyID, run)
		if err != nil {
			return err
		}
		if !allowed {
			outcome = errRightLost
			return imports.Fail(ctx, tx, companyID, runID, failureRightLost)
		}
		checked, err := s.recheck(ctx, tx, companyID, raw)
		if err != nil {
			return err
		}
		if (imports.Run{Wrong: checked.Wrong, WrongOnUpdate: checked.WrongOnUpdate}).Blocks(run.Existing) {
			outcome = errRowsChanged
			return failChanged(ctx, tx, companyID, run, checked)
		}
		counts, err := writeRows(ctx, tx, companyID, checked, run.Existing)
		if err != nil {
			return err
		}
		return imports.Finish(ctx, tx, companyID, runID, counts)
	})
	if err != nil {
		return err
	}
	return outcome
}

// recheck locks the Locations of the codes of the stored rows and checks the rows again, as the upload did.
func (s *Service) recheck(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, raw []byte) (checkedSheet, error) {
	stored, err := decodeRows(raw)
	if err != nil {
		return checkedSheet{}, err
	}
	rows := make([]sheetRow, len(stored))
	codes := make([]string, len(stored))
	for i, row := range stored {
		rows[i], codes[i] = row.sheetRow, row.Cells[colCode]
	}
	if err := lockByCodes(ctx, tx, companyID, codes); err != nil {
		return checkedSheet{}, err
	}
	return s.checkRows(ctx, tx, companyID, rows)
}

// failChanged keeps the new rows with their reasons. With "skip", only the reasons that block it stay: another one would
// tell the person to correct a row that was right.
func failChanged(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, run imports.Run, checked checkedSheet) error {
	rows := storedRowsOf(checked)
	wrongOnUpdate := checked.WrongOnUpdate
	if run.Existing == imports.Skip {
		wrongOnUpdate = 0
		for i := range rows {
			rows[i].Reasons = slices.DeleteFunc(rows[i].Reasons, func(r rowReason) bool { return r.UpdateOnly })
		}
	}
	raw, err := encodeRows(rows)
	if err != nil {
		return err
	}
	return imports.FailRowsChanged(ctx, tx, companyID, run.ID, raw, checked.Wrong, wrongOnUpdate)
}

// writeRows adds and changes the Locations with one statement each. Each row of the run has one of the four counts.
func writeRows(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, checked checkedSheet, existing imports.Existing,
) (map[string]int, error) {
	var added, updated importedColumns
	unchanged, skipped := 0, 0
	for _, row := range checked.Rows {
		switch {
		case row.Stored == nil:
			added.add(uuid.NewV7(), 1, *row.Values)
		case existing == imports.Skip:
			skipped++
		case len(row.Changed) == 0:
			unchanged++
		default:
			updated.add(row.Stored.ID, row.Stored.Version, *row.Values)
		}
	}
	if len(added.ids) > 0 {
		if err := insertImported(ctx, tx, companyID, &added); err != nil {
			return nil, err
		}
	}
	if len(updated.ids) > 0 {
		if err := updateImported(ctx, tx, companyID, &updated); err != nil {
			return nil, err
		}
	}
	return map[string]int{
		"added": len(added.ids), "updated": len(updated.ids), "unchanged": unchanged, "skipped": skipped,
	}, nil
}

// stopRun ends a run whose last attempt failed. A run that it cannot end is ended by the schedule (J11).
func (s *Service) stopRun(ctx context.Context, companyID, runID uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
	defer cancel()
	err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		return imports.Fail(ctx, tx, companyID, runID, imports.FailureStopped)
	})
	if err != nil && !errors.Is(err, imports.ErrEnded) {
		slog.ErrorContext(ctx, "stop location import", "run_id", runID, "error", withoutValues(err))
	}
}

// withoutValues keeps only the codes of an error of the database: its message can quote a value of a row, and River
// stores the error of a job.
func withoutValues(err error) error {
	if found, ok := errors.AsType[*pgconn.PgError](err); ok {
		return fmt.Errorf("database error %s %s", found.Code, found.ConstraintName)
	}
	return err
}
