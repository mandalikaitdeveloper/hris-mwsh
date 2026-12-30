package auth

// The repository is unexported (A05). Its tests need a real database, and testkit works only from auth_test.
var (
	FindSession       = findSession
	TouchSession      = touchSession
	InsertSession     = insertSession
	FindBoundEmployee = findBoundEmployee
	CompanyRole       = companyRole
	GroupRole         = groupRole

	ErrNoSession = errNoSession
	ErrNotBound  = errNotBound
)
