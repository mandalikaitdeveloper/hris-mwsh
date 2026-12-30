package auth

import "time"

// The values that the owner approved for the rules of docs/modules/auth/README.md. They are no settings yet.
const (
	hrSessionLife = 12 * time.Hour      // BR7: an HR session ends this long after the sign-in
	hrIdle        = 30 * time.Minute    // BR7: or after this long without use
	employeeIdle  = 30 * 24 * time.Hour // BR7: an employee session has no fixed end, only this one

	passwordFreshFor = 8 * time.Hour // BR9: a younger password opens the HR app with the code alone

	activationLinkLife = 24 * time.Hour // BR12
	resetLinkLife      = time.Hour      // BR12

	signInAttempts = 10               // BR18: failed attempts for one name and client
	signInWindow   = 15 * time.Minute // BR18

	trustedDeviceLife = 30 * 24 * time.Hour // BR23
)
