package auth

import (
	"errors"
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
)

const refusalText = "Data masuk tidak sesuai. Periksa lalu coba lagi."

// toAPIError is the only place where this module chooses a status and a text (E01).
func toAPIError(err error) error {
	if errors.Is(err, errBadCredentials) {
		return apierror.New(http.StatusUnauthorized, apierror.CodeInvalidCredentials, refusalText)
	}
	return apierror.From(err)
}
