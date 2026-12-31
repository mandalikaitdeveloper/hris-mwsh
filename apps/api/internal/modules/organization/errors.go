package organization

import (
	"errors"
	"net/http"

	"hris/api/internal/platform/apierror"
)

// ErrSystemRoleTaken says that an Account held the system role before, so nobody becomes its first holder.
var ErrSystemRoleTaken = errors.New("the system role was held before")

// The business errors of the operations. A right that is missing is apierror.PermissionDenied.
var (
	ErrCompanyNotFound  = errors.New("company not found or not active")
	ErrDivisionNotFound = errors.New("division not found")
	ErrParentNotFound   = errors.New("parent division not found")
	ErrPositionNotFound = errors.New("position not found")
	ErrRoleNotFound     = errors.New("company role not found")

	ErrNameTaken     = errors.New("name is taken")
	ErrDivisionCycle = errors.New("division would be below itself")
	ErrRoleExists    = errors.New("the division has a role with the position")
	ErrStaleVersion  = errors.New("the record changed since it was read")

	ErrDivisionInUse = errors.New("division has a sub-division or a role")
	ErrPositionInUse = errors.New("position is used by a role")
	ErrRoleInUse     = errors.New("role has a holder")

	ErrTooManyLevels    = errors.New("the tree of divisions would be too deep")
	ErrTooManyDivisions = errors.New("the company has too many divisions")
	ErrTooManyRoles     = errors.New("the company has too many roles")
	ErrTooManyPositions = errors.New("the group has too many positions")
)

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	for _, answer := range []func(error) *apierror.ErrorBody{missing, conflicting, inUse, aboveLimit} {
		if body := answer(err); body != nil {
			return body
		}
	}
	return apierror.From(err)
}

func missing(err error) *apierror.ErrorBody {
	switch {
	case errors.Is(err, ErrCompanyNotFound):
		return apierror.NotFound("Perusahaan tidak ditemukan.")
	case errors.Is(err, ErrDivisionNotFound):
		return apierror.NotFound("Divisi tidak ditemukan.")
	case errors.Is(err, ErrParentNotFound):
		return apierror.NotFound("Divisi induk tidak ditemukan.")
	case errors.Is(err, ErrPositionNotFound):
		return apierror.NotFound("Posisi tidak ditemukan.")
	case errors.Is(err, ErrRoleNotFound):
		return apierror.NotFound("Jabatan tidak ditemukan.")
	}
	return nil
}

func conflicting(err error) *apierror.ErrorBody {
	switch {
	case errors.Is(err, ErrStaleVersion):
		return apierror.StaleVersion()
	case errors.Is(err, ErrNameTaken):
		return atField(apierror.CodeNameTaken, "name", "taken", "Nama ini sudah dipakai di tempat yang sama.")
	case errors.Is(err, ErrDivisionCycle):
		return atField(apierror.CodeDivisionCycle, "parent_id", "invalid", "Divisi tidak dapat dipindahkan ke bawah dirinya sendiri.")
	case errors.Is(err, ErrRoleExists):
		return atField(apierror.CodeRoleExists, "position_id", "taken", "Jabatan ini sudah ada di divisi tersebut.")
	}
	return nil
}

func inUse(err error) *apierror.ErrorBody {
	refuse := func(text string) *apierror.ErrorBody {
		return apierror.New(http.StatusConflict, apierror.CodeInUse, text)
	}
	switch {
	case errors.Is(err, ErrDivisionInUse):
		return refuse("Divisi ini masih memiliki sub-divisi atau jabatan.")
	case errors.Is(err, ErrPositionInUse):
		return refuse("Posisi ini masih dipakai jabatan.")
	case errors.Is(err, ErrRoleInUse):
		return refuse("Jabatan ini masih dipegang orang.")
	}
	return nil
}

func aboveLimit(err error) *apierror.ErrorBody {
	refuse := func(text string) *apierror.ErrorBody {
		return apierror.New(http.StatusConflict, apierror.CodeLimitReached, text)
	}
	switch {
	case errors.Is(err, ErrTooManyLevels):
		return refuse("Struktur divisi paling banyak 10 tingkat.")
	case errors.Is(err, ErrTooManyDivisions):
		return refuse("Perusahaan ini sudah memiliki 500 divisi, jumlah paling banyak.")
	case errors.Is(err, ErrTooManyRoles):
		return refuse("Perusahaan ini sudah memiliki 2.000 jabatan, jumlah paling banyak.")
	case errors.Is(err, ErrTooManyPositions):
		return refuse("Grup sudah memiliki 50 posisi, jumlah paling banyak.")
	}
	return nil
}

// atField names the field of the form, so the web app shows the text there (FF06).
func atField(code apierror.Code, path, detail, text string) *apierror.ErrorBody {
	return apierror.New(http.StatusConflict, code, text, apierror.Detail{Path: path, Code: detail, Message: text})
}
