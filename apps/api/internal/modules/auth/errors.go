package auth

import (
	"errors"
	"fmt"
	"net/http"

	"hris/api/internal/platform/apierror"
)

// These stay unexported: a caller of the module gets an answer that does not say which part was missing.
var (
	errNoSession = errors.New("no live session")
	errNotBound  = errors.New("account has no employee")
	errNotActive = errors.New("employee or company is not active")
	errNoAccount = errors.New("no account has the name")
	// errBadCredentials is each refusal of a sign-in: one answer for every reason (BR17).
	errBadCredentials = errors.New("sign-in refused")

	errAccountNotFound = errors.New("account not found")
	errAccountClosed   = errors.New("account is closed")
	errNoOpenLink      = errors.New("account has no open access link")
	// errLinkDead is each link that does not work: unknown, used, voided, expired, or of a closed Account.
	errLinkDead = errors.New("access link does not work")
	// errWrongCode is a wrong code from a person who is signed in. A 401 would end the session in the web app.
	errWrongCode = errors.New("code refused")
	// errNoAccess is a signed-in Account that may not open the other app.
	errNoAccess = errors.New("the other app is closed to the account")
	errNoDevice = errors.New("no trusted device")
	// errWrongPassword is a wrong current password from a person who is signed in: no 401, as for errWrongCode.
	errWrongPassword = errors.New("current password refused")
	errSamePassword  = errors.New("new password equals the current one")
)

// passwordError refuses a new password with the reason of BR16.
type passwordError struct {
	reason  passwordReason
	factors factors
}

func (e *passwordError) Error() string { return "password refused: " + string(e.reason) }

// newPasswordError returns nil for a password that BR16 accepts.
func newPasswordError(password string, has factors) error {
	if reason := checkPassword(password, has); reason != "" {
		return &passwordError{reason: reason, factors: has}
	}
	return nil
}

func (e *passwordError) message() string {
	switch e.reason {
	case passwordTooShort:
		shortest := minPasswordOnly
		if e.factors == withSecondFactor {
			shortest = minWithFactor
		}
		return fmt.Sprintf("Pakai minimal %d karakter.", shortest)
	case passwordTooLong:
		return fmt.Sprintf("Pakai paling banyak %d karakter.", maxPasswordLength)
	default:
		return "Kata sandi ini terlalu umum. Pilih yang lain."
	}
}

const refusalText = "Data masuk tidak sesuai. Periksa lalu coba lagi."

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	if errors.Is(err, errBadCredentials) {
		return apierror.New(http.StatusUnauthorized, apierror.CodeInvalidCredentials, refusalText)
	}
	if refused, ok := errors.AsType[*passwordError](err); ok {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "password", Code: string(refused.reason), Message: refused.message(),
		})
	}
	switch {
	case errors.Is(err, errAccountNotFound):
		return apierror.NotFound("Akun tidak ditemukan.")
	case errors.Is(err, errLinkDead):
		return apierror.NotFound("Tautan akses tidak berlaku. Minta tautan baru ke HR perusahaan Anda.")
	case errors.Is(err, errAccountClosed):
		return apierror.InvalidState("Akun ini sudah ditutup.")
	case errors.Is(err, errNoOpenLink):
		return apierror.InvalidState("Tidak ada tautan akses yang masih berlaku.")
	}
	if errors.Is(err, errWrongCode) {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "code", Code: "invalid", Message: "Kode tidak sesuai. Buka aplikasi autentikator, lalu isi kode terbaru.",
		})
	}
	if errors.Is(err, errWrongPassword) {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "current_password", Code: "invalid", Message: "Kata sandi saat ini tidak sesuai.",
		})
	}
	if errors.Is(err, errSamePassword) {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "password", Code: "same_password", Message: "Pakai kata sandi yang berbeda dari kata sandi saat ini.",
		})
	}
	if errors.Is(err, errNoAccess) {
		return apierror.PermissionDenied()
	}
	if errors.Is(err, errNoDevice) {
		return apierror.NotFound("Perangkat tidak ditemukan.")
	}
	return apierror.From(err)
}
