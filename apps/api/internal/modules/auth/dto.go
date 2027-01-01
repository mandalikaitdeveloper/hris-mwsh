package auth

import (
	"time"
	"uuid"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/permission"
)

// SessionEnds is a part of each sign-in answer and of the session answer of both apps (ADR 0019). The session is
// over at the earlier of the two.
type SessionEnds struct {
	ExpiresAt  *time.Time `json:"expires_at" doc:"Absolute end. Nothing extends it. null in the employee app, whose session has none"`
	IdleEndsAt time.Time  `json:"idle_ends_at" doc:"End without use. A read without X-Background-Read moves it"`
}

// SessionToken is the answer that starts a session. The token is in this answer only.
type SessionToken struct {
	Token string `json:"token" doc:"Bearer token of the session"`
	SessionEnds
}

// SignInInput is the body of a sign-in with a password. The limits are wider than the rules for a new password:
// a sign-in refuses a wrong value the same way as any other.
type SignInInput struct {
	Name     string `json:"name" minLength:"1" maxLength:"254" doc:"Username or email address, in capital or small letters"`
	Password Secret `json:"password" minLength:"1" maxLength:"512" doc:"Password"`
}

// RedeemLinkInput is the body of the redeem of an access link. The limits are wider than the password rule, so
// the answer can name the reason of BR16.
type RedeemLinkInput struct {
	Token    Secret `json:"token" minLength:"1" maxLength:"128" doc:"Token of the access link"`
	Password Secret `json:"password" minLength:"1" maxLength:"512" doc:"New password"`
}

// ChangePasswordInput is the body of the change of the own password. The limits are wider than the password rule,
// so the answer can name the reason of BR16.
type ChangePasswordInput struct {
	CurrentPassword Secret `json:"current_password" minLength:"1" maxLength:"512" doc:"Password in use"`
	Password        Secret `json:"password" minLength:"1" maxLength:"512" doc:"New password"`
}

// AccessStateDTO is the access of an Account as HR sees it. It never holds a link (BR15).
type AccessStateDTO struct {
	State         string     `json:"state" enum:"no_password,active,closed" doc:"State of the Account"`
	LinkPurpose   *string    `json:"link_purpose" enum:"activate,reset" doc:"Purpose of the open link, or null"`
	LinkExpiresAt *time.Time `json:"link_expires_at" doc:"End of the open link, or null"`
}

// AccessLinkDTO is a new access link. No other answer holds the token.
type AccessLinkDTO struct {
	Token     string    `json:"token" doc:"Token for the address of the link. It is shown once"`
	Purpose   string    `json:"purpose" enum:"activate,reset"`
	ExpiresAt time.Time `json:"expires_at"`
	Phone     *string   `json:"phone" doc:"Digits of the phone of the Employee for wa.me, or null"`
}

// CompanyChoice is one Company that the Account may work in.
type CompanyChoice struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	LogoURL *string   `json:"logo_url" doc:"Address of the logo for at most 30 minutes, or null without one"`
}

// HRSessionDTO is the own session in the HR app.
type HRSessionDTO struct {
	AccountID uuid.UUID `json:"account_id"`
	Name      string    `json:"name" doc:"Name to show"`
	Username  string    `json:"username"`
	SessionEnds
	GroupName       *string                `json:"group_name" doc:"Name of the Group, or null before the first save"`
	Companies       []CompanyChoice        `json:"companies" nullable:"false" doc:"Active Companies that the Account may work in"`
	GroupKeys       []string               `json:"group_keys" nullable:"false" doc:"Permission keys of the Group mode"`
	GroupReferences []permission.Reference `json:"group_references" nullable:"false" doc:"Choices of other modules that the keys of the Group mode open"`
	CompanyKeys     []string               `json:"company_keys" nullable:"false" doc:"Permission keys in the Company of X-Company-Id. Empty without it"`
	References      []permission.Reference `json:"references" nullable:"false" doc:"Choices of other modules that the keys in the Company of X-Company-Id open. Empty without it"`
	EmployeeAppOpen bool                   `json:"employee_app_open" doc:"Whether the Account has an active Employee in an active Company, so the employee app is open to this person"`
}

// MySessionDTO is the own session in the employee app.
type MySessionDTO struct {
	AccountID   uuid.UUID `json:"account_id"`
	Name        string    `json:"name" doc:"Name of the Employee"`
	CompanyName string    `json:"company_name"`
	SessionEnds
	HRAppOpen bool `json:"hr_app_open" doc:"Whether the Account has a role, so the HR app is open to this person"`
}

func toChoices(companies []company.Company, logos map[uuid.UUID]string) []CompanyChoice {
	choices := make([]CompanyChoice, len(companies))
	for i, one := range companies {
		choices[i] = CompanyChoice{ID: one.ID, Name: one.Name, LogoURL: optional(logos[one.ID])}
	}
	return choices
}

// keyNames never returns nil: the contract says that the field is a list.
func keyNames(keys []permission.Key) []string {
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = string(key)
	}
	return names
}
