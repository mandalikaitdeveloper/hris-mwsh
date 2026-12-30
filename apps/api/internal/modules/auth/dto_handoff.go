package auth

import (
	"time"
	"uuid"
)

// HandoffKeyDTO is the one-time key that opens the other app. It lives 1 minute and is no session token.
type HandoffKeyDTO struct {
	Key string `json:"key" doc:"Key for one sign-in to the other app. It is in this answer only"`
}

// HandoffInput is the key that came from the other app.
type HandoffInput struct {
	Key Secret `json:"key" minLength:"1" maxLength:"100" doc:"Key from the other app"`
}

// HRHandoffStep is the started sign-in that a key of the employee app gives. It never holds a session (BR24).
type HRHandoffStep struct {
	Next          string `json:"next" enum:"code,setup" doc:"What the sign-in asks for next: a code, or the setup of the second factor"`
	Challenge     string `json:"challenge" doc:"Names this started sign-in. It lives 10 minutes"`
	NeedsPassword bool   `json:"needs_password" doc:"Whether the next step also asks for the password"`
}

// TrustedDeviceDTO is one trusted browser of the own Account.
type TrustedDeviceDTO struct {
	ID         uuid.UUID `json:"id"`
	Label      string    `json:"label" doc:"Browser and system name"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// TrustedDeviceList holds the own trusted devices, the last used first. There are few, so there is one page.
type TrustedDeviceList struct {
	Items      []TrustedDeviceDTO `json:"items" nullable:"false"`
	NextCursor *string            `json:"next_cursor" doc:"Always null"`
}
