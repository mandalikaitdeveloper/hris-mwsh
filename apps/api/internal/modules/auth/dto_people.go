package auth

import (
	"net/mail"
	"strings"
	"unicode"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
)

// The people of the HR app (docs/modules/organization/api.md → People). An answer of the Company mode never tells that a
// person has access beyond that Company (BR17), so the two modes have DTOs of their own.

// AccountProfile is the common part of a person in both modes.
type AccountProfile struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Username         string    `json:"username"`
	Email            *string   `json:"email"`
	AccessState      string    `json:"access_state" enum:"no_password,active,closed"`
	NameFromEmployee bool      `json:"name_from_employee" doc:"The name comes from the Employee, so it is not changed here. In the Company mode it is true only for an Employee of this Company"`
	Version          int32     `json:"version" doc:"Send it back with the next change, also with a change of a Jabatan or the Group role"`
}

// AccountRoleDTO is the Jabatan of a person in the Company of the request.
type AccountRoleDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name" doc:"Division · Position"`
}

// AccountDTO is one person in the Company mode.
type AccountDTO struct {
	AccountProfile
	Role *AccountRoleDTO `json:"role" doc:"Null for an Employee without a Jabatan"`
}

// AccountCompanyRoleDTO is the Jabatan of a person in one Company, for the Group mode.
type AccountCompanyRoleDTO struct {
	CompanyID   uuid.UUID `json:"company_id"`
	CompanyName string    `json:"company_name"`
	RoleID      uuid.UUID `json:"role_id"`
	RoleName    string    `json:"role_name" doc:"Division · Position"`
}

// AccountGroupRoleDTO is the Group role of a person.
type AccountGroupRoleDTO struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	IsSystem bool      `json:"is_system" doc:"Nobody gives or takes the system role here"`
}

// GroupAccountDTO is one person in the Group mode.
type GroupAccountDTO struct {
	AccountProfile
	GroupRole *AccountGroupRoleDTO    `json:"group_role"`
	Roles     []AccountCompanyRoleDTO `json:"roles" nullable:"false" doc:"One per active Company, sorted by the name of the Company"`
}

// ChangedRoleDTO is the role that a person holds after a change.
type ChangedRoleDTO struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Version int32     `json:"version" doc:"New version of the Account"`
}

// AccountRowDTO is one row of the list in the Company mode.
type AccountRowDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Username    string    `json:"username"`
	RoleName    *string   `json:"role_name" doc:"Division · Position"`
	AccessState string    `json:"access_state" enum:"no_password,active,closed"`
}

// GroupAccountRowDTO is one row of the list in the Group mode.
type GroupAccountRowDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Username      string    `json:"username"`
	GroupRoleName *string   `json:"group_role_name"`
	AccessState   string    `json:"access_state" enum:"no_password,active,closed"`
}

// AccountFilter is what the list and its reports share. The text holds names, so it never travels in a URL (FS11).
type AccountFilter struct {
	Q      string `json:"q,omitempty" maxLength:"64" doc:"A part of the name, or the start of the username"`
	Access string `json:"access,omitempty" enum:"no_password,active,closed"`
	Sort   string `json:"sort,omitempty" enum:"username,-username,name,-name" default:"name"`
}

// AccountSearch is the body of the search.
type AccountSearch struct {
	AccountFilter
	Page  int `json:"page,omitempty" minimum:"1" maximum:"1000" default:"1"`
	Limit int `json:"limit,omitempty" minimum:"1" maximum:"100" default:"20"`
}

// AccountReport is the body of the CSV file and of the print data.
type AccountReport struct {
	AccountFilter
	IDs     []uuid.UUID `json:"ids,omitempty" minItems:"1" maxItems:"5000" uniqueItems:"true" doc:"Only these people. Without it, every person of the filter"`
	Columns []string    `json:"columns,omitempty" minItems:"1" uniqueItems:"true" enum:"username,name,role,access" doc:"In the order of the report. Without it, every column"`
}

// GroupAccountReport adds the filter by a Company.
type GroupAccountReport struct {
	AccountReport
	CompanyID *uuid.UUID `json:"company_id,omitempty" doc:"Only people with a Jabatan in this active Company"`
}

// Resolve trims the search text.
func (in *AccountFilter) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	in.Q = strings.TrimSpace(in.Q)
	return checkLine(path, "q", in.Q)
}

// GroupAccountSearch adds the filter by a Company.
type GroupAccountSearch struct {
	AccountSearch
	CompanyID *uuid.UUID `json:"company_id,omitempty" doc:"Only people with a Jabatan in this active Company"`
}

// NewAccount is the body of a new person in the Company mode.
type NewAccount struct {
	Name   string    `json:"name" minLength:"1" maxLength:"200"`
	Email  string    `json:"email,omitempty" maxLength:"254"`
	RoleID uuid.UUID `json:"role_id" doc:"Jabatan of the person"`
}

// Resolve trims the name and the email and checks what is left.
func (in *NewAccount) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return checkPerson(path, &in.Name, &in.Email)
}

// NewAccountRole is a Jabatan of a new person.
type NewAccountRole struct {
	CompanyID uuid.UUID `json:"company_id"`
	RoleID    uuid.UUID `json:"role_id"`
}

// NewGroupAccount is the body of a new person in the Group mode.
type NewGroupAccount struct {
	Name        string              `json:"name" minLength:"1" maxLength:"200"`
	Email       string              `json:"email,omitempty" maxLength:"254"`
	Roles       []NewAccountRole    `json:"roles" nullable:"false" maxItems:"100" doc:"At most one per Company. Empty needs a Group role"`
	GroupRoleID *uuid.UUID          `json:"group_role_id,omitempty"`
	Reason      organization.Reason `json:"reason,omitempty" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required when a right is given"`
}

// Resolve checks the fields and the list of the Jabatan.
func (in *NewGroupAccount) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	errs := checkPerson(path, &in.Name, &in.Email)
	if len(in.Roles) == 0 && in.GroupRoleID == nil {
		errs = append(errs, &huma.ErrorDetail{Location: path.With("roles"), Message: "pilih minimal satu Jabatan atau Role Grup"})
	}
	seen := make(map[uuid.UUID]bool, len(in.Roles))
	for _, role := range in.Roles {
		if seen[role.CompanyID] {
			return append(errs, &huma.ErrorDetail{Location: path.With("roles"), Message: "pilih satu Jabatan untuk setiap Perusahaan"})
		}
		seen[role.CompanyID] = true
	}
	return errs
}

// NewAccountDTO is the answer of a new person. No other answer holds the token of the link.
type NewAccountDTO struct {
	Account AccountProfile `json:"account"`
	Link    AccessLinkDTO  `json:"link"`
}

// AccountChange is the body of a change of a person. A missing field and null stay as they are.
type AccountChange struct {
	Name    *string `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"Not for an Employee: that name is changed there"`
	Email   *string `json:"email,omitempty" maxLength:"254" doc:"An empty text removes the email. null leaves it as it is"`
	Version int32   `json:"version" minimum:"1" doc:"The version that the form read"`
}

// Resolve trims the fields that were sent and checks what is left.
func (in *AccountChange) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return checkPerson(path, in.Name, in.Email)
}

// AccountRoleInput gives a Jabatan in the Company mode.
type AccountRoleInput struct {
	RoleID  uuid.UUID `json:"role_id"`
	Version int32     `json:"version" minimum:"1" doc:"The version of the Account that the page read"`
}

// GroupAccountRoleInput gives a Jabatan in the Group mode.
type GroupAccountRoleInput struct {
	RoleID  uuid.UUID           `json:"role_id"`
	Version int32               `json:"version" minimum:"1" doc:"The version of the Account that the page read"`
	Reason  organization.Reason `json:"reason,omitempty" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required when a right is given or taken"`
}

// AccountGroupRoleInput gives a Group role.
type AccountGroupRoleInput struct {
	GroupRoleID uuid.UUID           `json:"group_role_id"`
	Version     int32               `json:"version" minimum:"1" doc:"The version of the Account that the page read"`
	Reason      organization.Reason `json:"reason,omitempty" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required when a right is given or taken"`
}

// SetupCompanyDTO names an active Company that still lacks something.
type SetupCompanyDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// GroupSetupDTO is the state of the five setup steps (docs/modules/company/ui.md → Group start). It holds no person.
type GroupSetupDTO struct {
	GroupName        *string           `json:"group_name" doc:"Name of the Group, or null before the first save"`
	ActiveCompanies  int               `json:"active_companies"`
	WithoutStructure []SetupCompanyDTO `json:"without_structure" nullable:"false" doc:"Active Companies without a Jabatan, sorted by name"`
	WithoutPeople    []SetupCompanyDTO `json:"without_people" nullable:"false" doc:"Active Companies in which no active Account holds a right by a Jabatan, sorted by name"`
	WithoutLocations []SetupCompanyDTO `json:"without_locations" nullable:"false" doc:"Active Companies without an active Location, sorted by name"`
}

// checkPerson trims the name and the email that were sent, and stores the email in small letters (BR3). The tags already
// reported a missing or an empty name.
func checkPerson(path *huma.PathBuffer, name, email *string) []error {
	var errs []error
	if name != nil && *name != "" {
		*name = strings.TrimSpace(*name)
		if *name == "" {
			errs = append(errs, apierror.Required(path.With("name")))
		}
		errs = append(errs, checkLine(path, "name", *name)...)
	}
	if email != nil {
		*email = strings.ToLower(strings.TrimSpace(*email))
		if *email != "" && !isEmail(*email) {
			errs = append(errs, &huma.ErrorDetail{Location: path.With("email"), Message: "harus berupa alamat email"})
		}
	}
	return errs
}

// checkLine refuses control characters: PostgreSQL cannot store NUL, and a name is one line.
func checkLine(path *huma.PathBuffer, name, value string) []error {
	if strings.ContainsFunc(value, unicode.IsControl) {
		return []error{&huma.ErrorDetail{Location: path.With(name), Message: "berisi karakter yang tidak dapat disimpan"}}
	}
	return nil
}

// isEmail wants the address alone, because the parser also takes "Name <a@b>". It wants ASCII, because Go and
// PostgreSQL can disagree about the small form of another letter.
func isEmail(value string) bool {
	parsed, err := mail.ParseAddress(value)
	return err == nil && parsed.Address == value &&
		!strings.ContainsFunc(value, func(r rune) bool { return r > unicode.MaxASCII })
}
