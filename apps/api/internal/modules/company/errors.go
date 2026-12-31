package company

import (
	"errors"
	"net/http"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
)

var (
	// ErrNotFound says that no Company has the id.
	ErrNotFound = errors.New("company not found")
	// ErrCodeTaken says that another Company has the code, maybe with other capitals.
	ErrCodeTaken = errors.New("company code is taken")
	// ErrLimitReached says that the Group holds as many Companies as it may.
	ErrLimitReached = errors.New("company limit is reached")
	// ErrStaleVersion says that the record changed after the caller read it.
	ErrStaleVersion = errors.New("company version is stale")
	// ErrInactive says that the step needs an active Company.
	ErrInactive = errors.New("company is inactive")
	// ErrActive says that the step needs an inactive Company.
	ErrActive = errors.New("company is active")
)

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return apierror.NotFound("Perusahaan tidak ditemukan.")
	case errors.Is(err, ErrCodeTaken):
		const text = "Kode ini sudah dipakai."
		return apierror.New(http.StatusConflict, apierror.CodeCodeTaken, text,
			apierror.Detail{Path: "code", Code: "taken", Message: text})
	case errors.Is(err, ErrLimitReached):
		return apierror.New(http.StatusConflict, apierror.CodeLimitReached, "Grup ini sudah memiliki 100 Perusahaan, jumlah paling banyak.")
	case errors.Is(err, ErrStaleVersion):
		return apierror.StaleVersion()
	case errors.Is(err, ErrInactive):
		return apierror.InvalidState("Perusahaan ini tidak aktif.")
	case errors.Is(err, ErrActive):
		return apierror.InvalidState("Perusahaan ini sudah aktif.")
	default:
		return apierror.From(err)
	}
}

// mapWriteError turns a violated constraint into a business error (E03).
func mapWriteError(err error) error {
	if db.IsConstraint(err, "companies_code_uq") {
		return ErrCodeTaken
	}
	return err
}
