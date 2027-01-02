package location

import (
	"errors"
	"net/http"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/imports"
)

// The business errors of the operations (docs/modules/location/api.md → Error codes).
var (
	ErrCompanyNotFound = errors.New("company not found or not active")
	ErrNotFound        = errors.New("location not found")

	ErrCodeTaken    = errors.New("location code is taken")
	ErrNameTaken    = errors.New("location name is taken")
	ErrStaleVersion = errors.New("location changed since it was read")
	// ErrInactive says that the step needs an active Location.
	ErrInactive = errors.New("location is inactive")
	// ErrActive says that the step needs an inactive Location.
	ErrActive = errors.New("location is active")
	// ErrInUse says that a record points at the Location (BR11).
	ErrInUse        = errors.New("location is in use")
	ErrLimitReached = errors.New("location limit is reached")

	ErrUnknownDistrict = errors.New("district is unknown")
	// ErrUnknownVillage also covers a village of another district (BR17).
	ErrUnknownVillage   = errors.New("village is not in the district")
	ErrOutsideIndonesia = errors.New("point is outside Indonesia")
	// ErrFileTooLarge says that an import file is above 1 MB (BR27).
	ErrFileTooLarge = errors.New("import file is too large")
)

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	if file, ok := errors.AsType[*fileError](err); ok {
		return apierror.ValidationFailed(apierror.Detail{Path: file.path, Code: file.code, Message: file.message})
	}
	switch {
	case errors.Is(err, ErrCompanyNotFound):
		return apierror.NotFound("Perusahaan tidak ditemukan.")
	case errors.Is(err, ErrNotFound):
		return apierror.NotFound("Lokasi tidak ditemukan.")
	case errors.Is(err, ErrCodeTaken):
		return taken(apierror.CodeCodeTaken, "code", "Kode ini sudah dipakai.")
	case errors.Is(err, ErrNameTaken):
		return taken(apierror.CodeNameTaken, "name", "Nama ini sudah dipakai.")
	case errors.Is(err, ErrStaleVersion):
		return apierror.StaleVersion()
	case errors.Is(err, ErrInactive):
		return apierror.InvalidState("Lokasi ini tidak aktif.")
	case errors.Is(err, ErrActive):
		return apierror.InvalidState("Lokasi ini sudah aktif.")
	case errors.Is(err, ErrInUse):
		return apierror.New(http.StatusConflict, apierror.CodeInUse,
			"Lokasi ini sudah dipakai, jadi tidak dapat dihapus. Nonaktifkan saja.")
	case errors.Is(err, ErrLimitReached):
		return apierror.New(http.StatusConflict, apierror.CodeLimitReached, "Jumlah Lokasi sudah mencapai batas 500.")
	case errors.Is(err, ErrUnknownDistrict):
		return wrongField("district_code", "Pilih wilayah.")
	case errors.Is(err, ErrUnknownVillage):
		return wrongField("village_code", "Pilih wilayah.")
	case errors.Is(err, ErrFileTooLarge):
		return apierror.New(http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge, "Berkas paling besar 1 MB.")
	case errors.Is(err, imports.ErrNotFound), errors.Is(err, imports.ErrRowsGone):
		return apierror.NotFound("Impor tidak ditemukan.")
	case errors.Is(err, imports.ErrHasErrors):
		return apierror.New(http.StatusConflict, apierror.CodeImportHasErrors,
			"Berkas masih memiliki baris yang salah. Perbaiki, lalu unggah lagi.")
	case errors.Is(err, imports.ErrNotPreview):
		return apierror.InvalidState("Impor ini sudah diproses.")
	case errors.Is(err, imports.ErrBusy):
		return apierror.InvalidState("Impor Lokasi lain sedang berjalan. Coba lagi setelah selesai.")
	case errors.Is(err, ErrOutsideIndonesia):
		return wrongField("point", "Koordinat ini di luar Indonesia.")
	case errors.Is(err, geocode.ErrUnavailable):
		return apierror.New(http.StatusServiceUnavailable, apierror.CodeUnavailable,
			"Pencarian alamat sedang tidak tersedia. Isi alamat dan titik secara manual.")
	}
	return apierror.From(err)
}

// taken names the field of the form, so the web app shows the text there (FF06).
func taken(code apierror.Code, path, text string) error {
	return apierror.New(http.StatusConflict, code, text, apierror.Detail{Path: path, Code: "taken", Message: text})
}

func wrongField(path, text string) error {
	return apierror.ValidationFailed(apierror.Detail{Path: path, Code: "invalid", Message: text})
}
