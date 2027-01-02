package auth

import "context"

// The repository is unexported (A05). Its tests need a real database, and testkit works only from auth_test.
var (
	FindSession       = findSession
	TouchSession      = touchSession
	InsertSession     = insertSession
	FindBoundEmployee = findBoundEmployee

	ErrAccountNotFound = errAccountNotFound

	ErrNoSession = errNoSession
	ErrNotBound  = errNotBound

	NewSession = newSession

	UseAccessLink = useAccessLink
	ErrLinkDead   = errLinkDead

	ReportAccounts       = (*Service).reportAccounts
	ActionPeopleExported = actionPeopleExported

	ErrSystemRoleTaken = errSystemRoleTaken
	ErrBadHolderName   = errBadHolderName
	ErrBadHolderEmail  = errBadHolderEmail
)

// The times of the business rules (settings.go).
const (
	HRSessionLife      = hrSessionLife
	HRIdle             = hrIdle
	EmployeeIdle       = employeeIdle
	PasswordFreshFor   = passwordFreshFor
	ActivationLinkLife = activationLinkLife
	ResetLinkLife      = resetLinkLife
	SignInAttempts     = signInAttempts
	SignInWindow       = signInWindow
	TrustedDeviceLife  = trustedDeviceLife
)

// HashPassword gives a test the stored form of a password.
func HashPassword(ctx context.Context, password string) (string, error) {
	return newPasswords(1).hash(ctx, password)
}

// OldPasswordHash has cheaper parameters than the current ones, as a row of an earlier release would.
func OldPasswordHash(password string) string {
	old := argonParams{memory: 8 * 1024, time: 1, threads: 1}
	salt := []byte("fixed test salt!")
	return encode(old, salt, derive(old, normalize(password), salt))
}
