package filestore

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
)

func insertUpload(ctx context.Context, tx pgx.Tx, u Upload, lifetime time.Duration) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO file_uploads
			(id, company_id, account_id, purpose, temporary_key, final_key, content_type, size_bytes, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now() + make_interval(secs => $9))`,
		u.ID, u.CompanyID, u.AccountID, u.Purpose, u.TemporaryKey, u.FinalKey, u.ContentType, u.Size,
		lifetime.Seconds())
	if err != nil {
		return fmt.Errorf("insert upload: %w", err)
	}
	return nil
}

func findUpload(ctx context.Context, tx pgx.Tx, ref UploadRef) (Upload, error) {
	u := Upload{ID: ref.ID, CompanyID: ref.CompanyID, AccountID: ref.AccountID, Purpose: ref.Purpose}
	var completed, expired bool
	err := tx.QueryRow(ctx, `
		SELECT temporary_key, final_key, content_type, size_bytes, completed_at IS NOT NULL, expires_at <= now()
		FROM file_uploads
		WHERE id = $1 AND company_id = $2 AND account_id = $3 AND purpose = $4`,
		ref.ID, ref.CompanyID, ref.AccountID, ref.Purpose).
		Scan(&u.TemporaryKey, &u.FinalKey, &u.ContentType, &u.Size, &completed, &expired)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Upload{}, ErrUploadNotFound
	case err != nil:
		return Upload{}, fmt.Errorf("find upload: %w", err)
	case completed:
		return Upload{}, ErrUploadCompleted
	case expired:
		return Upload{}, ErrUploadNotFound
	}
	return u, nil
}

// completeUpload is one conditional change, so of two completions one wins (D12).
func completeUpload(ctx context.Context, tx pgx.Tx, u Upload) error {
	tag, err := tx.Exec(ctx, `
		UPDATE file_uploads SET completed_at = now(), updated_at = now()
		WHERE id = $1 AND company_id = $2 AND account_id = $3 AND completed_at IS NULL`,
		u.ID, u.CompanyID, u.AccountID)
	if err != nil {
		return fmt.Errorf("complete upload: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var exists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM file_uploads WHERE id = $1 AND company_id = $2 AND account_id = $3)`,
		u.ID, u.CompanyID, u.AccountID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("read upload: %w", err)
	}
	if exists {
		return ErrUploadCompleted
	}
	return ErrUploadNotFound
}

// companyIDs returns every Company, active or not. The clean-up needs one transaction per Company, because the
// policy hides file_uploads without one (ADR 0009). companies has no policy.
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

type endedUpload struct {
	ID           uuid.UUID
	TemporaryKey string
	FinalKey     string
	Completed    bool
}

// endedUploads returns rows that ended, by their completion or their expiry, at least keptSeconds ago.
func endedUploads(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, keptSeconds float64, batch int) ([]endedUpload, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, temporary_key, final_key, completed_at IS NOT NULL
		FROM file_uploads
		WHERE company_id = $1 AND coalesce(completed_at, expires_at) < now() - make_interval(secs => $2)
		ORDER BY id LIMIT $3`,
		companyID, keptSeconds, batch)
	if err != nil {
		return nil, fmt.Errorf("list ended uploads: %w", err)
	}
	ended, err := pgx.CollectRows(rows, pgx.RowToStructByPos[endedUpload])
	if err != nil {
		return nil, fmt.Errorf("read ended uploads: %w", err)
	}
	return ended, nil
}

func deleteUploads(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, ids []uuid.UUID) (int64, error) {
	tag, err := tx.Exec(ctx, `DELETE FROM file_uploads WHERE company_id = $1 AND id = ANY($2)`, companyID, ids)
	if err != nil {
		return 0, fmt.Errorf("delete uploads: %w", err)
	}
	return tag.RowsAffected(), nil
}
