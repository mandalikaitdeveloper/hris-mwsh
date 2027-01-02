package location

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
)

// The upload checks every row and writes no Location (ADR 0030). It is one call of 10 per minute per Account (S15).
// A file that is accepted replaces the unstarted previews of the same person in the same mode.

const (
	// importModule names the runs and the audit actions of this import.
	importModule     = "location"
	uploadsPerMinute = 10
)

func (s *Service) countUpload(ctx context.Context, caller actor.Actor) error {
	key := s.limiter.NewKey("location-import-upload", caller.AccountID.String())
	return s.limiter.Allow(ctx, key, uploadsPerMinute, time.Minute)
}

// UploadImport checks a file of the Company of the caller and stores its rows as one preview.
// Errors: ErrCompanyNotFound, *fileError, rate_limited, and unavailable without Redis.
func (s *Service) UploadImport(ctx context.Context, caller actor.Actor, raw []byte) (LocationImportDTO, error) {
	var none LocationImportDTO
	if err := s.countUpload(ctx, caller); err != nil {
		return none, err
	}
	file, err := readSheet(raw, companyImport) // outside the transaction (D03)
	if err != nil {
		return none, err
	}
	companyID := caller.CompanyID
	var id uuid.UUID
	err = s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		checked, err := s.checkRows(ctx, tx, companyID, file.rows)
		if err != nil {
			return err
		}
		if err := imports.ReplacePreviews(ctx, tx, importModule, companyID, caller.AccountID); err != nil {
			return err
		}
		id, err = createRun(ctx, tx, caller, companyID, nil, checked, file.ignored)
		return err
	})
	if err != nil {
		return none, err
	}
	return s.Import(ctx, caller, id)
}

// UploadGroupImport checks a file of several Companies: one batch, and one preview per Company, each in its own
// transaction. The batch shows only after every run exists.
// Errors: *fileError, rate_limited, and unavailable without Redis.
func (s *Service) UploadGroupImport(ctx context.Context, caller actor.Actor, raw []byte) (LocationImportDTO, error) {
	var none LocationImportDTO
	if err := s.countUpload(ctx, caller); err != nil {
		return none, err
	}
	file, err := readSheet(raw, groupImport)
	if err != nil {
		return none, err
	}
	active, err := s.companiesOfGroup(ctx, "active")
	if err != nil {
		return none, err
	}
	parts, unknown := splitByCompany(file.rows, active)
	id, rejected, err := s.createBatch(ctx, caller, parts, unknown, file.ignored)
	if err != nil {
		return none, err
	}
	wrong, wrongOnUpdate := rejected, 0
	for _, part := range parts {
		var checked checkedSheet // db can repeat the transaction, so the counts are added after it
		err := db.InCompany(ctx, s.pool, part.company.ID, func(ctx context.Context, tx pgx.Tx) (err error) {
			if checked, err = s.checkRows(ctx, tx, part.company.ID, part.rows); err != nil {
				return err
			}
			_, err = createRun(ctx, tx, caller, part.company.ID, &id, checked, nil)
			return err
		})
		if err != nil {
			return none, err
		}
		wrong, wrongOnUpdate = wrong+checked.Wrong, wrongOnUpdate+checked.WrongOnUpdate
	}
	var replaced imports.Replaced
	err = db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		replaced, err = imports.ReadyBatch(ctx, tx, caller, importModule, id, wrong, wrongOnUpdate)
		return err
	})
	if err != nil {
		return none, err
	}
	// The new batch is committed, so a failure here does not fail the upload. The clean-up takes what stays.
	if err := imports.New(s.pool).ReplaceBatchPreviews(ctx, replaced); err != nil {
		slog.ErrorContext(ctx, "replace previews of an import", "request_id", apierror.RequestID(ctx),
			"batch_id", id, "account_id", caller.AccountID, "error", err)
	}
	return s.GroupImport(ctx, caller, id)
}

// companyRows are the rows of one active Company of the file.
type companyRows struct {
	company company.CompanySummaryDTO
	rows    []sheetRow
}

// companiesOfGroup lists the Companies of the Group, at most 100 (the limit of the module company). An empty status
// gives all of them.
func (s *Service) companiesOfGroup(ctx context.Context, status string) ([]company.CompanySummaryDTO, error) {
	page, err := s.companies.List(ctx, company.CompanyListInput{Status: status, Sort: "code", Page: 1, Limit: 100})
	if err != nil {
		return nil, fmt.Errorf("list companies of an import: %w", err)
	}
	return page.Items, nil
}

// splitByCompany groups the rows by the code of an active Company, in the order of the code. A row with an unknown or
// an empty code is returned apart; an unknown and an inactive code are the same (AB8).
func splitByCompany(rows []sheetRow, active []company.CompanySummaryDTO) (parts []companyRows, unknown []sheetRow) {
	byCode := make(map[string]int, len(active))
	for i, found := range active {
		byCode[strings.ToUpper(found.Code)] = i
	}
	grouped := map[int][]sheetRow{}
	for _, row := range rows {
		i, ok := byCode[strings.ToUpper(row.Cells[colCompany])]
		if !ok {
			unknown = append(unknown, row)
			continue
		}
		grouped[i] = append(grouped[i], row)
	}
	for i, found := range active {
		if part, ok := grouped[i]; ok {
			parts = append(parts, companyRows{company: found, rows: part})
		}
	}
	return parts, slices.Clip(unknown)
}

// createBatch stores the batch with the checked rows without a known Company, and returns how many they are.
func (s *Service) createBatch(
	ctx context.Context, caller actor.Actor, parts []companyRows, unknown []sheetRow, ignored []string,
) (uuid.UUID, int, error) {
	ids := make([]uuid.UUID, len(parts))
	for i, part := range parts {
		ids[i] = part.company.ID
	}
	var id uuid.UUID
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		checked, err := s.checkRows(ctx, tx, uuid.Nil(), unknown)
		if err != nil {
			return err
		}
		stored := make([]storedRow, len(checked.Rows))
		for i, row := range checked.Rows {
			message := "Perusahaan tidak ditemukan atau nonaktif."
			if row.Cells[colCompany] == "" {
				message = requiredCell
			}
			reason := rowReason{Column: colCompany, Message: message}
			stored[i] = storedRow{sheetRow: row.cut(), Reasons: append([]rowReason{reason}, row.Reasons...)}
		}
		rejected, err := json.Marshal(stored)
		if err != nil {
			return fmt.Errorf("encode rejected rows: %w", err)
		}
		id, err = imports.CreateBatch(ctx, tx, caller, imports.NewBatch{
			Module: importModule, CompanyIDs: ids, Rejected: rejected, IgnoredColumns: ignored,
		})
		return err
	})
	return id, len(unknown), err
}

// createRun stores the checked rows of one Company as a preview, with its audit entry.
func createRun(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, companyID uuid.UUID, batchID *uuid.UUID, checked checkedSheet,
	ignored []string,
) (uuid.UUID, error) {
	raw, err := encodeRows(storedRowsOf(checked))
	if err != nil {
		return uuid.Nil(), err
	}
	return imports.CreateRun(ctx, tx, caller, imports.NewRun{
		CompanyID: companyID, BatchID: batchID, Module: importModule, Wrong: checked.Wrong,
		WrongOnUpdate: checked.WrongOnUpdate, IgnoredColumns: ignored, Rows: raw,
		Counts: map[string]int{"new": checked.New, "existing": checked.Existing},
	})
}

// storedRowsOf is the stored form of checked rows.
func storedRowsOf(checked checkedSheet) []storedRow {
	rows := make([]storedRow, len(checked.Rows))
	for i, row := range checked.Rows {
		rows[i] = storedRow{sheetRow: row.cut(), Values: row.Values, Reasons: row.Reasons}
	}
	return rows
}
