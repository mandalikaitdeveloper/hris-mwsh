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
	// ErrGroupRoleNotFound is an unknown Group role.
	ErrGroupRoleNotFound = errors.New("group role not found")
	// ErrNoRole says that the Account has no Jabatan in the Company, or no Group role.
	ErrNoRole = errors.New("account has no role to take")

	// ErrSystemRole refuses a change of the system role, and to give or take it (AB5, BR30 of auth).
	ErrSystemRole = errors.New("the system role cannot be changed")
	// ErrReasonRequired says that a change of rights in the Group mode has no reason of the list (BR18).
	ErrReasonRequired = errors.New("the change of rights needs a reason")

	ErrNameTaken     = errors.New("name is taken")
	ErrDivisionCycle = errors.New("division would be below itself")
	ErrRoleExists    = errors.New("the division has a role with the position")
	ErrStaleVersion  = errors.New("the record changed since it was read")

	ErrDivisionInUse = errors.New("division has a sub-division or a role")
	ErrPositionInUse = errors.New("position is used by a role")
	ErrRoleInUse     = errors.New("role has a holder")
	// ErrRoleInHistory says that an Employee holds the Jabatan, will hold it, or held it before (BR16 of employee).
	ErrRoleInHistory = errors.New("role is in the history of an employee")
	// ErrRoleOfEmployee refuses a Jabatan for access in the Company where the person holds one as its Employee.
	ErrRoleOfEmployee = errors.New("the person holds a role as an employee of the company")

	// ErrGroupRoleInUse says that an Account holds the Group role.
	ErrGroupRoleInUse = errors.New("group role has a holder")

	ErrTooManyLevels    = errors.New("the tree of divisions would be too deep")
	ErrTooManyDivisions = errors.New("the company has too many divisions")
	ErrTooManyRoles     = errors.New("the company has too many roles")
	ErrTooManyPositions = errors.New("the group has too many positions")

	// ErrTooManyGroupRoles says that the Group has the most Group roles that the list allows.
	ErrTooManyGroupRoles = errors.New("the group has too many group roles")
)

// The errors of the dated Jabatan. The module employee maps them, because only its operations reach them.
var (
	ErrEmployeeRoleNotFound = errors.New("employee has no such role assignment")
	// ErrRoleDayTaken says that another row of the Employee starts on the day, or holds on it.
	ErrRoleDayTaken = errors.New("another role of the employee holds on that day")
	// ErrFirstRole refuses to move or to take back the first Jabatan of an employment: a day would have none.
	ErrFirstRole            = errors.New("the first role of an employment starts with it")
	ErrRoleStarted          = errors.New("the role assignment has started")
	ErrTooManyEmployeeRoles = errors.New("the employee has too many role assignments")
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
	case errors.Is(err, ErrGroupRoleNotFound):
		return apierror.NotFound("Role Grup tidak ditemukan.")
	case errors.Is(err, ErrNoRole):
		return apierror.NotFound("Orang ini tidak memiliki jabatan atau role tersebut.")
	}
	return nil
}

func conflicting(err error) *apierror.ErrorBody {
	switch {
	case errors.Is(err, ErrSystemRole):
		return apierror.New(http.StatusConflict, apierror.CodeSystemRole, "Role Administrator Sistem tidak dapat diubah.")
	case errors.Is(err, ErrReasonRequired):
		return apierror.ValidationFailed(apierror.Detail{Path: "reason", Code: "required", Message: "Pilih alasan perubahan hak akses."})
	case errors.Is(err, ErrRoleOfEmployee):
		return apierror.InvalidState("Orang ini karyawan Perusahaan ini. Jabatannya diatur pada data karyawan.")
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
	case errors.Is(err, ErrRoleInHistory):
		return refuse("Jabatan ini ada dalam riwayat karyawan, jadi tidak dapat dihapus.")
	case errors.Is(err, ErrGroupRoleInUse):
		return refuse("Role ini masih dipegang orang.")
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
	case errors.Is(err, ErrTooManyGroupRoles):
		return refuse("Grup sudah memiliki 100 role, jumlah paling banyak.")
	}
	return nil
}

// atField names the field of the form, so the web app shows the text there (FF06).
func atField(code apierror.Code, path, detail, text string) *apierror.ErrorBody {
	return apierror.New(http.StatusConflict, code, text, apierror.Detail{Path: path, Code: detail, Message: text})
}
