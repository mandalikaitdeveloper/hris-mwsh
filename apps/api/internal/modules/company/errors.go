package company

import "errors"

// ErrNotFound says that no Company has the id.
var ErrNotFound = errors.New("company not found")
