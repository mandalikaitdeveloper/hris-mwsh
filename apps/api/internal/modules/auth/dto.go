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

// CompanyChoice is one Company that the Account may work in.
type CompanyChoice struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// HRSessionDTO is the own session in the HR app.
type HRSessionDTO struct {
	AccountID uuid.UUID `json:"account_id"`
	Name      string    `json:"name" doc:"Name to show"`
	Username  string    `json:"username"`
	SessionEnds
	Companies   []CompanyChoice `json:"companies" nullable:"false" doc:"Active Companies that the Account may work in"`
	GroupKeys   []string        `json:"group_keys" nullable:"false" doc:"Permission keys of the Group mode"`
	CompanyKeys []string        `json:"company_keys" nullable:"false" doc:"Permission keys in the Company of X-Company-Id. Empty without it"`
}

// MySessionDTO is the own session in the employee app.
type MySessionDTO struct {
	Name        string `json:"name" doc:"Name of the Employee"`
	CompanyName string `json:"company_name"`
	SessionEnds
	HRAppOpen bool `json:"hr_app_open" doc:"Whether the Account has a role, so the HR app is open to this person"`
}

func toChoices(companies []company.Company) []CompanyChoice {
	choices := make([]CompanyChoice, len(companies))
	for i, one := range companies {
		choices[i] = CompanyChoice{ID: one.ID, Name: one.Name}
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
