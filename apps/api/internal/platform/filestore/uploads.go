package filestore

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/platform/jobs"
)

// PurposeCompanyLogo is the logo of a Company. A new purpose also needs file_uploads_purpose_ck.
const PurposeCompanyLogo = "company_logo"

var (
	// ErrUploadNotFound means an unknown or expired upload, or one of another Account or Company (404).
	ErrUploadNotFound = errors.New("filestore: upload not found")
	// ErrUploadCompleted means that the upload has its completion already, or that its final object exists (409).
	ErrUploadCompleted = errors.New("filestore: upload completed already")
)

// Deps is what internal/app gives to the package.
type Deps struct {
	Pool    *pgxpool.Pool
	Storage Storage // nil means Disabled
	Jobs    *jobs.Client
}

// Files is the storage together with the transfers of file_uploads.
type Files struct {
	Storage

	pool *pgxpool.Pool
	jobs *jobs.Client
}

// New makes the service.
func New(deps Deps) *Files {
	storage := deps.Storage
	if storage == nil {
		storage = Disabled()
	}
	return &Files{Storage: storage, pool: deps.Pool, jobs: deps.Jobs}
}

// Upload is one transfer. Its keys never leave the API.
type Upload struct {
	ID, CompanyID, AccountID uuid.UUID
	Purpose                  string
	TemporaryKey             string // the browser writes it
	FinalKey                 string // only the completion writes it
	ContentType              string // as announced; the completion checks the bytes
	Size                     int64  // as announced
}

// NewUpload names a transfer that somebody starts. The caller checked the right, the size, and the type.
type NewUpload struct {
	CompanyID, AccountID uuid.UUID
	Purpose, ContentType string
	Size                 int64
}

// Prepare makes the keys and signs the PUT. It writes nothing, so a storage that is off leaves no row.
func (f *Files) Prepare(ctx context.Context, in NewUpload) (Upload, SignedRequest, error) {
	// The SDK signs no content length for such a size, so the transfer would have no limit (S19, S06).
	if in.Size <= 0 {
		return Upload{}, SignedRequest{}, fmt.Errorf("filestore: upload size %d is not above 0", in.Size)
	}
	upload := Upload{
		ID: uuid.NewV7(), CompanyID: in.CompanyID, AccountID: in.AccountID, Purpose: in.Purpose,
		TemporaryKey: in.CompanyID.String() + "/uploads/" + uuid.New().String(),
		FinalKey:     in.CompanyID.String() + "/" + uuid.NewV7().String(),
		ContentType:  in.ContentType, Size: in.Size,
	}
	signed, err := f.SignPut(ctx, upload.TemporaryKey, upload.ContentType, upload.Size)
	if err != nil {
		return Upload{}, SignedRequest{}, err
	}
	return upload, signed, nil
}

// Save stores the row in the transaction of the caller, which runs in db.InCompany and writes the audit entry (S02).
// The row ends when its signed address ends.
func (f *Files) Save(ctx context.Context, tx pgx.Tx, upload Upload) error {
	return insertUpload(ctx, tx, upload, putLifetime)
}

// UploadRef names one upload as the person who completes it may see it.
type UploadRef struct {
	ID, CompanyID, AccountID uuid.UUID
	Purpose                  string
}

// Find reads an upload that can still be completed. Errors: ErrUploadNotFound, ErrUploadCompleted.
func (f *Files) Find(ctx context.Context, tx pgx.Tx, ref UploadRef) (Upload, error) {
	return findUpload(ctx, tx, ref)
}

// Complete marks the upload, once. Call it in the transaction that shows the final object, so that a completed row
// always means a used final key: the clean-up relies on it. Of two completions at once, the second waits and gets
// ErrUploadCompleted. Put refuses a second final object the same way. After ErrUploadCompleted from Put or Complete,
// the caller must not delete the final object, which the first completion uses.
// Errors: ErrUploadNotFound, ErrUploadCompleted.
func (f *Files) Complete(ctx context.Context, tx pgx.Tx, upload Upload) error {
	return completeUpload(ctx, tx, upload)
}

// DeleteLater inserts the job that deletes objects, in the transaction of the change that left them (J02).
// An empty key is left out.
func (f *Files) DeleteLater(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, keys ...string) error {
	args := DeleteObjectsArgs{CompanyID: companyID}
	for _, key := range keys {
		if key != "" {
			args.Keys = append(args.Keys, key)
		}
	}
	if len(args.Keys) == 0 {
		return nil
	}
	if _, err := f.jobs.InsertTx(ctx, tx, args, nil); err != nil {
		return err
	}
	return nil
}
