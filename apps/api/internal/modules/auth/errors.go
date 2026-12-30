package auth

import "errors"

// These stay unexported: a caller of the module gets an answer that does not say which part was missing.
var (
	errNoSession = errors.New("no live session")
	errNotBound  = errors.New("account has no employee")
)
