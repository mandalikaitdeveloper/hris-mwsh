package company

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/filestore"
)

const maxLogoBytes = 2 << 20

// A completion that fails can be repeated, and each one costs a read and a decode, so it has a counter of its own (S22).
var (
	logoStartLimit    = callLimit{operation: "company-logo-start", perAccount: 20, perClient: 60}
	logoCompleteLimit = callLimit{operation: "company-logo-complete", perAccount: 20, perClient: 60}
)

// LogoURLs signs the address of the logo of each Company that has one, for an answer of another module. A Company without
// an entry shows its initials. It reads no table; call it after the transaction that listed the Companies (D03).
func (s *Service) LogoURLs(ctx context.Context, companies []Company) map[uuid.UUID]string {
	keys := make(map[uuid.UUID]string, len(companies))
	for _, found := range companies {
		keys[found.ID] = found.logoKey
	}
	return s.signLogos(ctx, keys)
}

// signLogos leaves out an empty key. A logo is never worth a failed answer (BR9), so without a storage the rest has no
// address either. The storage logs the cause.
func (s *Service) signLogos(ctx context.Context, keys map[uuid.UUID]string) map[uuid.UUID]string {
	urls := make(map[uuid.UUID]string, len(keys))
	for id, key := range keys {
		if key == "" {
			continue
		}
		url, err := s.files.SignGet(ctx, key)
		if err != nil {
			return urls
		}
		urls[id] = url
	}
	return urls
}

// StartLogo signs the one PUT that the browser may send, for both modes.
// Errors: rate_limited, unavailable, ErrLogoTooLarge, ErrNotFound, ErrInactive.
func (s *Service) StartLogo(
	ctx context.Context, a actor.Actor, client netip.Addr, companyID uuid.UUID, in CompanyLogoUploadInput,
) (CompanyLogoUploadDTO, error) {
	if err := s.countCall(ctx, a, client, logoStartLimit); err != nil {
		return CompanyLogoUploadDTO{}, err
	}
	if in.Size > maxLogoBytes {
		return CompanyLogoUploadDTO{}, ErrLogoTooLarge
	}
	upload, signed, err := s.files.Prepare(ctx, filestore.NewUpload{
		CompanyID: companyID, AccountID: a.AccountID, Purpose: filestore.PurposeCompanyLogo,
		ContentType: in.ContentType, Size: in.Size,
	})
	if err != nil {
		return CompanyLogoUploadDTO{}, err
	}
	_, err = s.commit(ctx, companyID, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		row, err := findActive(ctx, tx, companyID)
		if err != nil {
			return store.Company{}, nil, err
		}
		return row, logoEntry(a, "company.logo_upload_started", upload.ID), s.files.Save(ctx, tx, upload)
	})
	if err != nil {
		return CompanyLogoUploadDTO{}, err
	}
	return toLogoUpload(upload.ID, signed), nil
}

// CompleteLogo checks the sent file, rewrites it, and shows the result. No storage call runs inside a transaction (D03).
// Errors: rate_limited, unavailable, ErrNotFound, ErrInactive, filestore.ErrUploadNotFound, filestore.ErrUploadCompleted,
// ErrLogoNotSent, ErrLogoTooLarge, ErrLogoUnreadable, ErrLogoPixels, ErrLogoResultTooLarge.
func (s *Service) CompleteLogo(
	ctx context.Context, a actor.Actor, client netip.Addr, companyID, uploadID uuid.UUID,
) (CompanyDTO, error) {
	if err := s.countCall(ctx, a, client, logoCompleteLimit); err != nil {
		return CompanyDTO{}, err
	}
	upload, err := s.findUpload(ctx, filestore.UploadRef{
		ID: uploadID, CompanyID: companyID, AccountID: a.AccountID, Purpose: filestore.PurposeCompanyLogo,
	})
	if err != nil {
		return CompanyDTO{}, err
	}
	// The announced size is the limit: it is at most maxLogoBytes, also for a storage that did not check it.
	sent, err := s.files.Get(ctx, upload.TemporaryKey, upload.Size)
	switch {
	case errors.Is(err, filestore.ErrNotFound):
		return CompanyDTO{}, ErrLogoNotSent
	case errors.Is(err, filestore.ErrTooLarge):
		return CompanyDTO{}, ErrLogoTooLarge
	case err != nil:
		return CompanyDTO{}, err
	}
	logo, err := s.images.rewrite(ctx, sent)
	if err != nil {
		return CompanyDTO{}, err
	}
	// ErrUploadCompleted means that the final object belongs to another completion, so it stays.
	if err := s.files.Put(ctx, upload.FinalKey, logo.contentType, logo.data); err != nil {
		return CompanyDTO{}, err
	}
	row, err := s.showLogo(ctx, a, upload)
	if err != nil {
		return CompanyDTO{}, err
	}
	return s.show(ctx, row), nil
}

func (s *Service) findUpload(ctx context.Context, ref filestore.UploadRef) (filestore.Upload, error) {
	var upload filestore.Upload
	err := db.InCompany(ctx, s.pool, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := findActive(ctx, tx, ref.CompanyID); err != nil {
			return err
		}
		var err error
		upload, err = s.files.Find(ctx, tx, ref)
		return err
	})
	return upload, err
}

// showLogo makes the stored final object the logo. When nothing was committed, it deletes that object. After an error of
// the commit itself the result is unknown: the logo may show, so the object stays, and the clean-up decides later.
func (s *Service) showLogo(ctx context.Context, a actor.Actor, upload filestore.Upload) (store.Company, error) {
	written := false
	row, err := s.commit(ctx, upload.CompanyID, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		written = false // the transaction can run again
		// The lock keeps the old key true, so each replaced object gets its job. The state may have changed since the start.
		before, err := lockActive(ctx, tx, upload.CompanyID)
		if err != nil {
			return store.Company{}, nil, err
		}
		if err := s.files.Complete(ctx, tx, upload); err != nil {
			return store.Company{}, nil, err
		}
		after, err := setLogo(ctx, tx, upload.CompanyID, upload.FinalKey)
		if err != nil {
			return store.Company{}, nil, err
		}
		if err := s.files.DeleteLater(ctx, tx, upload.CompanyID, upload.TemporaryKey, text(before.LogoKey)); err != nil {
			return store.Company{}, nil, err
		}
		written = true
		return after, logoEntry(a, "company.logo_changed", upload.ID), nil
	})
	if err != nil && !written && !errors.Is(err, filestore.ErrUploadCompleted) {
		// The client may be gone; the object must go anyway.
		if failed := s.files.Delete(context.WithoutCancel(ctx), upload.FinalKey); failed != nil {
			slog.WarnContext(ctx, "logo object not deleted, the clean-up does it",
				"request_id", apierror.RequestID(ctx), "upload_id", upload.ID)
		}
	}
	return row, err
}

// RemoveLogo shows the initials again. Without a logo nothing changes. Errors: ErrNotFound, ErrInactive.
func (s *Service) RemoveLogo(ctx context.Context, a actor.Actor, companyID uuid.UUID) error {
	_, err := s.commit(ctx, companyID, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		before, err := lockActive(ctx, tx, companyID)
		if err != nil || before.LogoKey == nil {
			return before, nil, err
		}
		after, err := setLogo(ctx, tx, companyID, "")
		if err != nil {
			return store.Company{}, nil, err
		}
		return after, &audit.Entry{Actor: a, Action: "company.logo_removed", Changed: []string{"logo"}},
			s.files.DeleteLater(ctx, tx, companyID, *before.LogoKey)
	})
	return err
}

func findActive(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.Company, error) {
	return onlyActive(find(ctx, tx, id))
}

func lockActive(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.Company, error) {
	return onlyActive(lock(ctx, tx, id))
}

func onlyActive(row store.Company, err error) (store.Company, error) {
	if err == nil && row.Status != statusActive {
		return store.Company{}, ErrInactive
	}
	return row, err
}

func logoEntry(a actor.Actor, action string, uploadID uuid.UUID) *audit.Entry {
	entry := &audit.Entry{Actor: a, Action: action, Details: map[string]any{"upload_id": uploadID}}
	if action == "company.logo_changed" {
		entry.Changed = []string{"logo"}
	}
	return entry
}
