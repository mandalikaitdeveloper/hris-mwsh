package location

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
)

// The read of an import. In the Company mode the id names a run of the Company of the caller, in the Group mode a batch.
// Each person who holds the key of the mode may read it; no rule limits it to the starter.

// rejectedLimit is the number of wrong rows whose reasons an answer holds.
const rejectedLimit = 100

// importData is one import as it is stored.
type importData struct {
	id            uuid.UUID
	wrong         int
	wrongOnUpdate int
	ignored       []string
	runs          []imports.Run
	companies     map[uuid.UUID]company.CompanySummaryDTO
	// rows holds the rows that are still kept, in the order of the line.
	rows []storedRow
}

// Import returns the run of the Company of the caller. Errors: ErrCompanyNotFound, imports.ErrNotFound.
func (s *Service) Import(ctx context.Context, caller actor.Actor, id uuid.UUID) (LocationImportDTO, error) {
	found, err := s.loadImport(ctx, caller, id)
	if err != nil {
		return LocationImportDTO{}, err
	}
	return found.toDTO(), nil
}

// GroupImport returns a batch with the run of each Company. Errors: imports.ErrNotFound.
func (s *Service) GroupImport(ctx context.Context, _ actor.Actor, id uuid.UUID) (LocationImportDTO, error) {
	found, err := s.loadBatch(ctx, id)
	if err != nil {
		return LocationImportDTO{}, err
	}
	return found.toDTO(), nil
}

func (s *Service) loadImport(ctx context.Context, caller actor.Actor, id uuid.UUID) (importData, error) {
	var out importData
	companyID := caller.CompanyID
	profile, err := s.companies.Profile(ctx, companyID)
	if err != nil {
		return out, fmt.Errorf("read the company of an import: %w", err)
	}
	ref := imports.Ref{Module: importModule, CompanyID: companyID, ID: id}
	err = s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		run, err := imports.FindRun(ctx, tx, ref)
		if err != nil {
			return err
		}
		rows, err := runRows(ctx, tx, ref)
		out = importData{
			id: id, wrong: run.Wrong, wrongOnUpdate: run.WrongOnUpdate, ignored: run.IgnoredColumns,
			runs: []imports.Run{run}, rows: rows,
		}
		return err
	})
	out.companies = map[uuid.UUID]company.CompanySummaryDTO{
		companyID: {ID: companyID, Code: profile.Code, Name: profile.Name},
	}
	return out, err
}

func (s *Service) loadBatch(ctx context.Context, id uuid.UUID) (importData, error) {
	var out importData
	var batch imports.Batch
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		batch, err = imports.FindBatch(ctx, tx, importModule, id)
		return err
	})
	if err != nil {
		return out, err
	}
	all, err := s.companiesOfGroup(ctx, "")
	if err != nil {
		return out, err
	}
	out = importData{
		id: id, wrong: batch.Wrong, wrongOnUpdate: batch.WrongOnUpdate, ignored: batch.IgnoredColumns,
		companies: make(map[uuid.UUID]company.CompanySummaryDTO, len(all)),
	}
	for _, found := range all {
		out.companies[found.ID] = found
	}
	if err := json.Unmarshal(batch.Rejected, &out.rows); err != nil {
		return out, fmt.Errorf("decode rejected rows: %w", err)
	}
	// One Company after the other, each in its own transaction (ADR 0030).
	for _, companyID := range batch.CompanyIDs {
		// db can repeat the transaction, so the run and its rows are added after it.
		var runs []imports.Run
		var rows []storedRow
		err := db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
			run, err := imports.FindBatchRun(ctx, tx, importModule, companyID, id)
			if errors.Is(err, imports.ErrNotFound) {
				runs, rows = nil, nil
				return nil // the clean-up or a new upload took the preview
			}
			if err != nil {
				return err
			}
			runs = []imports.Run{run}
			rows, err = runRows(ctx, tx, imports.Ref{Module: importModule, CompanyID: companyID, ID: run.ID, BatchID: id})
			return err
		})
		if err != nil {
			return out, err
		}
		out.runs, out.rows = append(out.runs, runs...), append(out.rows, rows...)
	}
	slices.SortStableFunc(out.runs, func(a, b imports.Run) int {
		return cmp.Compare(out.companies[a.CompanyID].Code, out.companies[b.CompanyID].Code)
	})
	slices.SortStableFunc(out.rows, func(a, b storedRow) int { return cmp.Compare(a.Line, b.Line) })
	return out, nil
}

// runRows reads the kept rows of a run; none when they are gone.
func runRows(ctx context.Context, tx pgx.Tx, ref imports.Ref) ([]storedRow, error) {
	raw, err := imports.Rows(ctx, tx, ref)
	if errors.Is(err, imports.ErrRowsGone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeRows(raw)
}

// status is done when each run ended, running while one runs or waits, and else a preview. A batch of unknown
// Companies only has no run, so it stays a preview.
func (d importData) status() string {
	previewed, active := len(d.runs) == 0, false
	for _, run := range d.runs {
		switch run.Status {
		case imports.Previewed:
			previewed = true
		case imports.Pending, imports.Running:
			active = true
		case imports.Done, imports.Failed:
		}
	}
	switch {
	case active:
		return "running"
	case previewed:
		return "previewed"
	}
	return "done"
}

func (d importData) toDTO() LocationImportDTO {
	out := LocationImportDTO{
		ID: d.id.String(), Status: d.status(), Wrong: count32(d.wrong), WrongOnUpdate: count32(d.wrongOnUpdate),
		Companies:    make([]LocationImportCompanyDTO, len(d.runs)),
		RejectedRows: d.rejected(), IgnoredColumns: append([]string{}, d.ignored...),
	}
	for i, run := range d.runs {
		found := d.companies[run.CompanyID]
		count := func(name string) int32 { return count32(run.Counts[name]) }
		entry := LocationImportCompanyDTO{
			ID: run.CompanyID.String(), Code: found.Code, Name: found.Name, Status: string(run.Status),
			New: count("new"), Existing: count("existing"), Wrong: count32(run.Wrong), WrongOnUpdate: count32(run.WrongOnUpdate),
			Added: count("added"), Updated: count("updated"), Unchanged: count("unchanged"), Skipped: count("skipped"),
		}
		if run.Failure != "" {
			entry.Failure = &run.Failure
		}
		out.Companies[i] = entry
	}
	return out
}

// count32 fits a number of rows or lines into the contract. A file has at most 500 rows in 1 MB.
func count32(n int) int32 {
	if n < 0 || n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(n)
}

// rejected gives the reasons of the first 100 wrong rows, in the order of the line.
func (d importData) rejected() []LocationImportRowDTO {
	out := []LocationImportRowDTO{}
	rows := 0
	for _, row := range d.rows {
		if len(row.Reasons) == 0 {
			continue
		}
		if rows++; rows > rejectedLimit {
			break
		}
		for _, reason := range row.Reasons {
			entry := LocationImportRowDTO{Line: count32(row.Line), Message: reason.Message, UpdateOnly: reason.UpdateOnly}
			if code := row.Cells[colCompany]; code != "" {
				entry.CompanyCode = &code
			}
			if column := reason.Column; column != "" {
				entry.Column = &column
			}
			out = append(out, entry)
		}
	}
	return out
}
