package employee

import "errors"

// ErrNotFound says that the Company has no Employee with the id.
var ErrNotFound = errors.New("employee not found")
