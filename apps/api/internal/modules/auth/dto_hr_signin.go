package auth

// HRSignInStep is the answer of a right password at the HR app. It holds no session.
type HRSignInStep struct {
	Next      string `json:"next" enum:"code,setup" doc:"What the sign-in asks for next: a code, or the setup of the second factor"`
	Challenge string `json:"challenge" doc:"Names this started sign-in. It lives 10 minutes"`
}

// ChallengeInput names a started sign-in.
type ChallengeInput struct {
	Challenge Secret `json:"challenge" minLength:"1" maxLength:"100" doc:"The challenge of the sign-in"`
}

// ChallengeCodeInput finishes a started sign-in.
type ChallengeCodeInput struct {
	Challenge Secret `json:"challenge" minLength:"1" maxLength:"100" doc:"The challenge of the sign-in"`
	Code      Secret `json:"code" minLength:"6" maxLength:"32" doc:"6-digit code of the authenticator, or a recovery code where one is allowed"`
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
