package imports

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/db"
)

// runColumns are the columns of Run, in the order of its fields.
const runColumns = `id, company_id, batch_id, module, status, existing, wrong, wrong_on_update, ignored_columns, counts,
	coalesce(failure, ''), created_by, started_by, created_at, updated_at, finished_at`

func oneRun(ctx context.Context, tx pgx.Tx, sql string, args ...any) (Run, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return Run{}, fmt.Errorf("read import run: %w", err)
	}
	run, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Run])
	if err != nil {
		return Run{}, fmt.Errorf("read import run: %w", err)
	}
	return run, nil
}

// noRows replaces the error of an empty answer with the one of the caller.
func noRows(err, instead error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return instead
	}
	return err
}

func insertRun(ctx context.Context, tx pgx.Tx, id, createdBy uuid.UUID, n NewRun) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO import_runs
			(id, company_id, batch_id, module, rows, wrong, wrong_on_update, ignored_columns, counts, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		id, n.CompanyID, n.BatchID, n.Module, n.Rows, n.Wrong, n.WrongOnUpdate, n.IgnoredColumns, n.Counts, createdBy)
	if err != nil {
		return fmt.Errorf("insert import run: %w", err)
	}
	return nil
}

// whereRef finds the run of a Ref ($1 to $4). A run of a batch that is not ready does not exist yet.
const whereRef = ` WHERE r.id = $1 AND r.company_id = $2 AND r.module = $3 AND r.batch_id IS NOT DISTINCT FROM $4
	AND (r.batch_id IS NULL OR EXISTS (SELECT 1 FROM import_batches b WHERE b.id = r.batch_id AND b.ready))`

func refArgs(ref Ref) []any {
	var batch *uuid.UUID
	if ref.BatchID != uuid.Nil() {
		batch = &ref.BatchID
	}
	return []any{ref.ID, ref.CompanyID, ref.Module, batch}
}

func findRun(ctx context.Context, tx pgx.Tx, ref Ref) (Run, error) {
	run, err := oneRun(ctx, tx, `SELECT `+runColumns+` FROM import_runs r`+whereRef, refArgs(ref)...)
	return run, noRows(err, ErrNotFound)
}

func findBatchRunID(ctx context.Context, tx pgx.Tx, module string, companyID, batchID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM import_runs WHERE company_id = $1 AND batch_id = $2 AND module = $3`,
		companyID, batchID, module).Scan(&id)
	if err != nil {
		return id, noRows(fmt.Errorf("find import run of a batch: %w", err), ErrNotFound)
	}
	return id, nil
}

func readRows(ctx context.Context, tx pgx.Tx, ref Ref) ([]byte, error) {
	var rows []byte
	err := tx.QueryRow(ctx, `SELECT r.rows FROM import_runs r`+whereRef, refArgs(ref)...).Scan(&rows)
	if err != nil {
		return nil, noRows(fmt.Errorf("read import rows: %w", err), ErrNotFound)
	}
	return rows, nil
}

// startRun is one conditional change (D12). The unique index of the active runs refuses a second one (D13).
func startRun(ctx context.Context, tx pgx.Tx, ref Ref, existing Existing, startedBy uuid.UUID) (Run, error) {
	run, err := oneRun(ctx, tx, `
		UPDATE import_runs SET status = 'pending', existing = $3, started_by = $4, failure = NULL, updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status = 'previewed'
			AND wrong = 0 AND ($3 = 'skip' OR wrong_on_update = 0)
		RETURNING `+runColumns, ref.ID, ref.CompanyID, existing, startedBy)
	if db.IsConstraint(err, "import_runs_company_id_module_active_uq") {
		return Run{}, ErrBusy
	}
	return run, noRows(err, ErrNotPreview)
}

func markBusy(ctx context.Context, tx pgx.Tx, ref Ref) error {
	_, err := tx.Exec(ctx, `
		UPDATE import_runs SET failure = 'busy'
		WHERE id = $1 AND company_id = $2 AND module = $3 AND status = 'previewed'`, ref.ID, ref.CompanyID, ref.Module)
	if err != nil {
		return fmt.Errorf("mark import busy: %w", err)
	}
	return nil
}

func takeRun(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Run, error) {
	run, err := oneRun(ctx, tx, `
		UPDATE import_runs SET status = 'running', updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status IN ('pending', 'running')
		RETURNING `+runColumns, id, companyID)
	return run, noRows(err, ErrEnded)
}

// lockRun locks the row without a join (L010). After a wait, PostgreSQL checks the status of the new row again.
func lockRun(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (Run, []byte, error) {
	run, err := oneRun(ctx, tx, `
		SELECT `+runColumns+` FROM import_runs
		WHERE id = $1 AND company_id = $2 AND status = 'running' FOR UPDATE`, id, companyID)
	if err != nil {
		return Run{}, nil, noRows(err, ErrEnded)
	}
	var rows []byte
	if err := tx.QueryRow(ctx, `SELECT rows FROM import_runs WHERE id = $1 AND company_id = $2`, id, companyID).
		Scan(&rows); err != nil {
		return Run{}, nil, fmt.Errorf("read import rows: %w", err)
	}
	return run, rows, nil
}

// finishRun ends a running run. The rows and the ignored columns go away (BR28).
func finishRun(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, counts map[string]int) (Run, error) {
	run, err := oneRun(ctx, tx, `
		UPDATE import_runs SET status = 'done', rows = '', ignored_columns = '{}', counts = counts || $3,
			finished_at = now(), updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status = 'running'
		RETURNING `+runColumns, id, companyID, counts)
	return run, noRows(err, ErrEnded)
}

func failRun(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, code string) (Run, error) {
	run, err := oneRun(ctx, tx, `
		UPDATE import_runs SET status = 'failed', failure = $3, rows = '', ignored_columns = '{}',
			finished_at = now(), updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status = 'running'
		RETURNING `+runColumns, id, companyID, code)
	return run, noRows(err, ErrEnded)
}

func failRunWithRows(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID, rows []byte, wrong, wrongOnUpdate int) (Run, error) {
	run, err := oneRun(ctx, tx, `
		UPDATE import_runs SET status = 'failed', failure = 'rows_changed', rows = $3, wrong = $4, wrong_on_update = $5,
			finished_at = now(), updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status = 'running'
		RETURNING `+runColumns, id, companyID, rows, wrong, wrongOnUpdate)
	return run, noRows(err, ErrEnded)
}

type endedRun struct {
	ID     uuid.UUID
	Module string
}

// endStaleRuns waits for a worker that holds a row, and then checks the row again.
func endStaleRuns(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, limit time.Duration) ([]endedRun, error) {
	rows, err := tx.Query(ctx, `
		UPDATE import_runs SET status = 'failed', failure = 'stopped', rows = '', ignored_columns = '{}',
			finished_at = now(), updated_at = now()
		WHERE company_id = $1 AND status IN ('pending', 'running') AND updated_at < now() - make_interval(secs => $2)
		RETURNING id, module`, companyID, limit.Seconds())
	if err != nil {
		return nil, fmt.Errorf("end stale imports: %w", err)
	}
	ended, err := pgx.CollectRows(rows, pgx.RowToStructByPos[endedRun])
	if err != nil {
		return nil, fmt.Errorf("read stale imports: %w", err)
	}
	return ended, nil
}

func deleteOldPreviews(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, kept time.Duration) (int64, error) {
	tag, err := tx.Exec(ctx, `
		DELETE FROM import_runs
		WHERE company_id = $1 AND status = 'previewed' AND created_at < now() - make_interval(secs => $2)`,
		companyID, kept.Seconds())
	if err != nil {
		return 0, fmt.Errorf("delete old previews: %w", err)
	}
	return tag.RowsAffected(), nil
}

func emptyOldRows(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, kept time.Duration) (int64, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE import_runs SET rows = '', ignored_columns = '{}', updated_at = now()
		WHERE company_id = $1 AND status = 'failed' AND finished_at < now() - make_interval(secs => $2)
			AND (octet_length(rows) > 0 OR ignored_columns <> '{}')`, companyID, kept.Seconds())
	if err != nil {
		return 0, fmt.Errorf("empty old import rows: %w", err)
	}
	return tag.RowsAffected(), nil
}

// companyIDs returns every Company, active or not. companies has no policy.
func companyIDs(ctx context.Context, tx pgx.Tx) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT id FROM companies ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("read companies: %w", err)
	}
	return ids, nil
}

func insertBatch(ctx context.Context, tx pgx.Tx, id, createdBy uuid.UUID, n NewBatch) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO import_batches (id, module, created_by, company_ids, rejected, ignored_columns)
		VALUES ($1, $2, $3, $4, $5, $6)`, id, n.Module, createdBy, n.CompanyIDs, n.Rejected, n.IgnoredColumns)
	if err != nil {
		return fmt.Errorf("insert import batch: %w", err)
	}
	return nil
}

// readyBatch returns the number of Companies of the batch.
func readyBatch(ctx context.Context, tx pgx.Tx, module string, id uuid.UUID, wrong, wrongOnUpdate int) (int, error) {
	var companies int
	err := tx.QueryRow(ctx, `
		UPDATE import_batches SET ready = true, wrong = $3, wrong_on_update = $4
		WHERE id = $1 AND module = $2 AND NOT ready
		RETURNING cardinality(company_ids)`, id, module, wrong, wrongOnUpdate).Scan(&companies)
	if err != nil {
		return 0, noRows(fmt.Errorf("ready import batch: %w", err), ErrNotFound)
	}
	return companies, nil
}

func findBatch(ctx context.Context, tx pgx.Tx, module string, id uuid.UUID) (Batch, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, module, created_by, company_ids, rejected, wrong, wrong_on_update, ignored_columns, created_at
		FROM import_batches WHERE id = $1 AND module = $2 AND ready`, id, module)
	if err != nil {
		return Batch{}, fmt.Errorf("read import batch: %w", err)
	}
	batch, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Batch])
	if err != nil {
		return Batch{}, noRows(fmt.Errorf("read import batch: %w", err), ErrNotFound)
	}
	return batch, nil
}

// lockUntilEnd makes the transactions with the same key run one after the other.
func lockUntilEnd(ctx context.Context, tx pgx.Tx, key string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key); err != nil {
		return fmt.Errorf("lock replacement of previews: %w", err)
	}
	return nil
}

// deletePreviews takes the previews without a batch. A run that a start holds is checked again after the wait.
func deletePreviews(ctx context.Context, tx pgx.Tx, module string, companyID, uploader uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM import_runs
		WHERE company_id = $1 AND module = $2 AND created_by = $3 AND batch_id IS NULL AND status = 'previewed'`,
		companyID, module, uploader)
	if err != nil {
		return fmt.Errorf("delete replaced previews: %w", err)
	}
	return nil
}

func deleteBatchPreviews(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, batchIDs []uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM import_runs WHERE company_id = $1 AND batch_id = ANY($2) AND status = 'previewed'`,
		companyID, batchIDs)
	if err != nil {
		return fmt.Errorf("delete replaced previews of batches: %w", err)
	}
	return nil
}

// readyBatchesOf lists the ready batches of one uploader.
func readyBatchesOf(ctx context.Context, tx pgx.Tx, module string, uploader uuid.UUID) ([]batchCompanies, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, company_ids FROM import_batches WHERE created_by = $1 AND module = $2 AND ready ORDER BY id`,
		uploader, module)
	if err != nil {
		return nil, fmt.Errorf("list batches of an uploader: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[batchCompanies])
	if err != nil {
		return nil, fmt.Errorf("read batches of an uploader: %w", err)
	}
	return found, nil
}

// batchCompanies is a batch with the Companies whose runs it can have.
type batchCompanies struct {
	ID         uuid.UUID
	CompanyIDs []uuid.UUID
}

// oldBatches is one page of the batches older than kept, in the order of the id.
func oldBatches(ctx context.Context, tx pgx.Tx, after uuid.UUID, kept time.Duration, page int) ([]batchCompanies, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, company_ids FROM import_batches
		WHERE id > $1 AND created_at < now() - make_interval(secs => $2) ORDER BY id LIMIT $3`,
		after, kept.Seconds(), page)
	if err != nil {
		return nil, fmt.Errorf("list old batches: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[batchCompanies])
	if err != nil {
		return nil, fmt.Errorf("read old batches: %w", err)
	}
	return found, nil
}

type batchRuns struct {
	BatchID uuid.UUID
	Live    bool // a run of the batch still has rows to show, or can still run
}

// runsOfBatches says for one Company which of the batches have a run.
func runsOfBatches(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, ids []uuid.UUID) ([]batchRuns, error) {
	rows, err := tx.Query(ctx, `
		SELECT batch_id, bool_or(status NOT IN ('done', 'failed') OR octet_length(rows) > 0)
		FROM import_runs WHERE company_id = $1 AND batch_id = ANY($2) GROUP BY batch_id`, companyID, ids)
	if err != nil {
		return nil, fmt.Errorf("list runs of batches: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[batchRuns])
	if err != nil {
		return nil, fmt.Errorf("read runs of batches: %w", err)
	}
	return found, nil
}

func deleteBatches(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) (int64, error) {
	tag, err := tx.Exec(ctx, `DELETE FROM import_batches WHERE id = ANY($1)`, ids)
	if err != nil {
		return 0, fmt.Errorf("delete import batches: %w", err)
	}
	return tag.RowsAffected(), nil
}

func emptyBatches(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE import_batches SET ignored_columns = '{}' WHERE id = ANY($1) AND ignored_columns <> '{}'`, ids)
	if err != nil {
		return fmt.Errorf("empty import batches: %w", err)
	}
	return nil
}
