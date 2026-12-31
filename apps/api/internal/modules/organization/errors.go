package organization

import "errors"

// ErrSystemRoleTaken says that an Account held the system role before, so nobody becomes its first holder.
var ErrSystemRoleTaken = errors.New("the system role was held before")
