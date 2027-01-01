package company

import (
	"errors"
	"net/http"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/filestore"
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
	// ErrLogoTooLarge says that the file has more bytes than allowed or announced.
	ErrLogoTooLarge = errors.New("logo is too large")
	// ErrLogoUnreadable says that the bytes are no JPEG and no PNG that can be read.
	ErrLogoUnreadable = errors.New("logo is no readable image")
	// ErrLogoPixels says that the image has too many pixels to rewrite it.
	ErrLogoPixels = errors.New("logo has too many pixels")
	// ErrLogoResultTooLarge says that the rewritten image has more bytes than a logo may have.
	ErrLogoResultTooLarge = errors.New("rewritten logo is too large")
	// ErrLogoNotSent says that the storage does not hold the file of the upload yet.
	ErrLogoNotSent = errors.New("logo is not sent yet")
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
		return toLogoError(err)
	}
}

func toLogoError(err error) error {
	switch {
	case errors.Is(err, ErrLogoTooLarge):
		return apierror.New(http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge,
			"File ini lebih besar dari 2 MB. Pilih gambar yang lebih kecil.")
	case errors.Is(err, ErrLogoUnreadable):
		return wrongFile("File ini bukan gambar JPEG atau PNG yang dapat dibaca.")
	case errors.Is(err, ErrLogoPixels):
		return wrongFile("Gambar ini lebih dari 16 juta piksel. Pilih gambar yang lebih kecil.")
	case errors.Is(err, ErrLogoResultTooLarge):
		return wrongFile("Gambar ini menjadi lebih besar dari 2 MB setelah diproses. Pilih gambar yang lebih kecil.")
	case errors.Is(err, ErrLogoNotSent):
		return apierror.InvalidState("File belum sampai di penyimpanan. Kirim lagi.")
	case errors.Is(err, filestore.ErrUploadCompleted):
		return apierror.InvalidState("Unggahan ini sudah selesai.")
	case errors.Is(err, filestore.ErrUploadNotFound):
		return apierror.NotFound("Unggahan tidak ditemukan atau sudah berakhir.")
	default:
		return apierror.From(err)
	}
}

func wrongFile(message string) error {
	return apierror.ValidationFailed(apierror.Detail{Path: "file", Code: "invalid", Message: message})
}

// mapWriteError turns a violated constraint into a business error (E03).
func mapWriteError(err error) error {
	if db.IsConstraint(err, "companies_code_uq") {
		return ErrCodeTaken
	}
	return err
}
