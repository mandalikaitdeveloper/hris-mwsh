package auth

import "time"

// HRSignInInput is the body of the password step of the HR app.
type HRSignInInput struct {
	SignInInput
	DeviceToken Secret `json:"device_token,omitempty" maxLength:"100" doc:"Token of a trusted device, when the browser holds one"`
}

// HRSignInStep is the answer of a right password at the HR app. It holds a session only on a trusted device.
type HRSignInStep struct {
	Next       string     `json:"next" enum:"code,setup,session" doc:"What the sign-in asks for next: a code, the setup of the second factor, or nothing"`
	Challenge  string     `json:"challenge,omitempty" doc:"Names this started sign-in. It lives 10 minutes. Absent with a session"`
	Token      string     `json:"token,omitempty" doc:"Bearer token of the session, on a trusted device"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" doc:"Absolute end of that session"`
	IdleEndsAt *time.Time `json:"idle_ends_at,omitempty" doc:"End of that session without use"`
}

// ChallengeInput names a started sign-in.
type ChallengeInput struct {
	Challenge Secret `json:"challenge" minLength:"1" maxLength:"100" doc:"The challenge of the sign-in"`
}

// ChallengeCodeInput confirms the first code of a new second factor.
type ChallengeCodeInput struct {
	Challenge Secret `json:"challenge" minLength:"1" maxLength:"100" doc:"The challenge of the sign-in"`
	Code      Secret `json:"code" minLength:"6" maxLength:"32" doc:"6-digit code of the authenticator"`
	Password  Secret `json:"password,omitempty" maxLength:"512" doc:"Password, when the challenge needs it"`
}

// HRCodeInput finishes a started sign-in with a code, or with the password on a trusted device.
type HRCodeInput struct {
	Challenge   Secret `json:"challenge" minLength:"1" maxLength:"100" doc:"The challenge of the sign-in"`
	Code        Secret `json:"code,omitempty" minLength:"6" maxLength:"32" doc:"6-digit code of the authenticator, or a recovery code. Absent only with the password on a trusted device"`
	Password    Secret `json:"password,omitempty" maxLength:"512" doc:"Password, when the challenge needs it, or in place of the code on a trusted device"`
	DeviceToken Secret `json:"device_token,omitempty" maxLength:"100" doc:"Token of a trusted device, when the browser holds one"`
	TrustDevice bool   `json:"trust_device,omitempty" doc:"Trust this browser for 30 days. It works with a code of the authenticator only"`
	DeviceLabel string `json:"device_label,omitempty" maxLength:"200" doc:"Browser and system name that the person sees in the list of devices. Needed with trust_device"`
}

// HRCodeDone is the session that a finished sign-in starts.
type HRCodeDone struct {
	SessionToken
	DeviceToken string `json:"device_token,omitempty" doc:"Token of the newly trusted device. It is in this answer only"`
}

// FactorSetupDTO is what the person adds to the authenticator app. It is in this answer only.
type FactorSetupDTO struct {
	Secret     string `json:"secret" doc:"Secret in base32, for typing it by hand"`
	OtpauthURL string `json:"otpauth_url" doc:"Address that an authenticator app reads, also as a QR code"`
}

// HRSetupDone is the answer that ends the setup.
type HRSetupDone struct {
	SessionToken
	RecoveryCodes []string `json:"recovery_codes" nullable:"false" doc:"Ten codes that each work once. They are in this answer only"`
}

// NewRecoveryCodesInput asks for new recovery codes.
type NewRecoveryCodesInput struct {
	Code Secret `json:"code" minLength:"6" maxLength:"32" doc:"6-digit code of the authenticator"`
}

// RecoveryCodesDTO holds new recovery codes. The old ones have ended.
type RecoveryCodesDTO struct {
	RecoveryCodes []string `json:"recovery_codes" nullable:"false" doc:"Ten codes that each work once. They are in this answer only"`
}
