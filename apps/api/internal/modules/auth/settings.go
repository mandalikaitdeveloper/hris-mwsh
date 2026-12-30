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
	// BR18: failed attempts for one client address, for any name. It is wider, because many employees share the
	// address of an office.
	signInClientAttempts = 100
	codeAttempts         = 10 // BR18: wrong codes for one Account and client, over all started sign-ins

	challengeLife     = 10 * time.Minute // BR4: a started sign-in waits this long for the second factor
	challengeAttempts = 5                // AB6: codes per started sign-in

	trustedDeviceLife = 30 * 24 * time.Hour // BR23

	handoffKeyLife = time.Minute // AB9: the one-time key of the change between the apps

	// S15: the redeems of access links that one client address may try.
	redeemAttempts = 20
	redeemWindow   = 15 * time.Minute

	// Each password hash takes 64 MiB, so a process runs a few at once (S22).
	passwordHashSlots = 4
)
