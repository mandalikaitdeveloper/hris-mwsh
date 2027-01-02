package company

import (
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/company/internal/store"
	"hris/api/internal/platform/apierror"
)

// GroupProfileDTO is the name of the Group. Before the first save it has no name and the version 0.
type GroupProfileDTO struct {
	Name    *string `json:"name" doc:"Name of the Group, or null before the first save"`
	Version int32   `json:"version" doc:"Send it back with the next change. 0 before the first save"`
}

func toGroupProfile(row store.GetGroupProfileRow) GroupProfileDTO {
	if row.Version == 0 {
		return GroupProfileDTO{}
	}
	return GroupProfileDTO{Name: &row.Name, Version: row.Version}
}

// GroupProfileInput is the body of a change of the name of the Group.
type GroupProfileInput struct {
	Name    string `json:"name" minLength:"1" maxLength:"200"`
	Version int32  `json:"version" minimum:"0" doc:"The version that the form read. 0 for the first save"`
}

// Resolve trims the name and checks what is left.
func (in *GroupProfileInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return requiredLine(path, "name", &in.Name)
}

// CompanyDTO is one Company with its profile.
type CompanyDTO struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   *string   `json:"address"`
	Phone     *string   `json:"phone"`
	Email     *string   `json:"email"`
	LogoURL   *string   `json:"logo_url" doc:"Address of the logo for at most 30 minutes, or null without one. It opens for each person who has it"`
	Status    string    `json:"status" enum:"active,inactive"`
	Version   int32     `json:"version" doc:"Send it back with the next change"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toDTO(row store.Company, logoURL *string) CompanyDTO {
	return CompanyDTO{
		ID: row.ID, Code: row.Code, Name: row.Name, Address: row.Address, Phone: row.Phone, Email: row.Email,
		LogoURL: logoURL, Status: row.Status, Version: row.Version, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
}

// CompanySummaryDTO is one row of the list of Companies.
type CompanySummaryDTO struct {
	ID      uuid.UUID `json:"id"`
	Code    string    `json:"code"`
	Name    string    `json:"name"`
	LogoURL *string   `json:"logo_url" doc:"Address of the logo for at most 30 minutes, or null without one"`
	Status  string    `json:"status" enum:"active,inactive"`
}

func toSummary(row listRow, logoURL *string) CompanySummaryDTO {
	return CompanySummaryDTO{ID: row.ID, Code: row.Code, Name: row.Name, LogoURL: logoURL, Status: row.Status}
}

// CompanyInput is the body of a new Company. It holds no status: a new Company is active.
type CompanyInput struct {
	Code    string `json:"code" minLength:"1" maxLength:"20" doc:"Unique in the Group, without a difference of capitals"`
	Name    string `json:"name" minLength:"1" maxLength:"200"`
	Address string `json:"address,omitempty" maxLength:"500"`
	Phone   string `json:"phone,omitempty" maxLength:"30"`
	Email   string `json:"email,omitempty" maxLength:"254"`
}

// Resolve trims each text and checks what is left.
func (in *CompanyInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	errs := requiredLine(path, "code", &in.Code)
	errs = append(errs, requiredLine(path, "name", &in.Name)...)
	return append(errs, contact(path, &in.Address, &in.Phone, &in.Email)...)
}

// CompanyChangeInput is the body of a change in the Group mode. A missing field and null stay as they are.
type CompanyChangeInput struct {
	Code    *string `json:"code,omitempty" minLength:"1" maxLength:"20" doc:"Unique in the Group, without a difference of capitals"`
	Name    *string `json:"name,omitempty" minLength:"1" maxLength:"200"`
	Address *string `json:"address,omitempty" maxLength:"500" doc:"An empty text removes the address. null leaves it as it is"`
	Phone   *string `json:"phone,omitempty" maxLength:"30" doc:"An empty text removes the phone. null leaves it as it is"`
	Email   *string `json:"email,omitempty" maxLength:"254" doc:"An empty text removes the email. null leaves it as it is"`
	Version int32   `json:"version" minimum:"1" doc:"The version that the form read"`
}

// Resolve trims each text that was sent and checks what is left.
func (in *CompanyChangeInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	errs := requiredLine(path, "code", in.Code)
	errs = append(errs, requiredLine(path, "name", in.Name)...)
	return append(errs, contact(path, in.Address, in.Phone, in.Email)...)
}

// CompanyProfileInput is the body of a change in the Company mode. It has no code: only a Group right changes it (BR3).
type CompanyProfileInput struct {
	Name    *string `json:"name,omitempty" minLength:"1" maxLength:"200"`
	Address *string `json:"address,omitempty" maxLength:"500" doc:"An empty text removes the address. null leaves it as it is"`
	Phone   *string `json:"phone,omitempty" maxLength:"30" doc:"An empty text removes the phone. null leaves it as it is"`
	Email   *string `json:"email,omitempty" maxLength:"254" doc:"An empty text removes the email. null leaves it as it is"`
	Version int32   `json:"version" minimum:"1" doc:"The version that the form read"`
}

// Resolve trims each text that was sent and checks what is left.
func (in *CompanyProfileInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return append(requiredLine(path, "name", in.Name), contact(path, in.Address, in.Phone, in.Email)...)
}

// CompanyDeactivationInput is the reason of a deactivation. A free text could hold personal data, so it is a code (S28).
type CompanyDeactivationInput struct {
	Reason  string `json:"reason" enum:"operations_ended,operations_paused,wrong_data,other"`
	Version int32  `json:"version" minimum:"1" doc:"The version that the page read"`
}

// CompanyActivationInput is the reason of an activation.
type CompanyActivationInput struct {
	Reason  string `json:"reason" enum:"operations_resumed,wrong_deactivation,other"`
	Version int32  `json:"version" minimum:"1" doc:"The version that the page read"`
}

// CompanyListInput holds the query of the list.
type CompanyListInput struct {
	Q      string `query:"q" minLength:"1" maxLength:"64" doc:"Start of the name or of the code"`
	Status string `query:"status" enum:"active,inactive"`
	Sort   string `query:"sort" enum:"code,-code,name,-name,status,-status" default:"name"`
	Page   int    `query:"page" minimum:"1" maximum:"1000" default:"1"`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
}

// Resolve trims the search text.
func (in *CompanyListInput) Resolve(huma.Context) []error { return searchText(&in.Q) }

// CompanyReport is the body of the CSV file and of the print data.
type CompanyReport struct {
	Q       string      `json:"q,omitempty" maxLength:"64" doc:"Start of the name or of the code"`
	Status  string      `json:"status,omitempty" enum:"active,inactive"`
	Sort    string      `json:"sort,omitempty" enum:"code,-code,name,-name,status,-status" default:"name"`
	IDs     []uuid.UUID `json:"ids,omitempty" minItems:"1" maxItems:"5000" uniqueItems:"true" doc:"Only these Companies. Without it, every Company of the filter"`
	Columns []string    `json:"columns,omitempty" minItems:"1" uniqueItems:"true" enum:"code,name,status" doc:"In the order of the report. Without it, every column"`
}

// Resolve trims the search text.
func (in *CompanyReport) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	in.Q = strings.TrimSpace(in.Q)
	if unreadable(in.Q) {
		return []error{invalid(path.With("q"), unreadableText)}
	}
	return nil
}

// CompanyOption is one choice for a form of another module. It never gets a fourth field (S27).
type CompanyOption struct {
	ID    uuid.UUID `json:"id"`
	Label string    `json:"label" doc:"Name of the Company"`
	Hint  string    `json:"hint" doc:"Code of the Company"`
}

// CompanyOptions is the answer of the options endpoint.
type CompanyOptions struct {
	Items []CompanyOption `json:"items" nullable:"false"`
}

// CompanyOptionsInput holds the query of the options.
type CompanyOptionsInput struct {
	Q   string      `query:"q" maxLength:"64" doc:"Start of the name or of the code"`
	IDs []uuid.UUID `query:"ids" maxItems:"20" doc:"Only these Companies, for the labels of ids that the URL holds"`
}

// Resolve trims the search text.
func (in *CompanyOptionsInput) Resolve(huma.Context) []error { return searchText(&in.Q) }

type (
	companyIDInput struct {
		ID uuid.UUID `path:"company_id"`
	}
	renameGroupInput struct{ Body GroupProfileInput }
	addInput         struct{ Body CompanyInput }
	changeInput      struct {
		ID   uuid.UUID `path:"company_id"`
		Body CompanyChangeInput
	}
	changeProfileInput struct{ Body CompanyProfileInput }
	deactivateInput    struct {
		ID   uuid.UUID `path:"company_id"`
		Body CompanyDeactivationInput
	}
	activateInput struct {
		ID   uuid.UUID `path:"company_id"`
		Body CompanyActivationInput
	}
	groupProfileOutput struct{ Body GroupProfileDTO }
	companyOutput      struct{ Body CompanyDTO }
	optionsOutput      struct{ Body CompanyOptions }
)

const (
	unreadableText = "berisi karakter yang tidak dapat disimpan"
	notAnEmail     = "harus berupa alamat email"
)

// requiredLine trims a text that was sent and refuses one of spaces only. The tags already reported a missing or an
// empty one.
func requiredLine(path *huma.PathBuffer, name string, value *string) []error {
	if value == nil || *value == "" {
		return nil
	}
	*value = strings.TrimSpace(*value)
	if *value == "" {
		return []error{apierror.Required(path.With(name))}
	}
	return checkLine(path, name, *value)
}

// contact trims the optional fields that were sent. An empty one is allowed.
func contact(path *huma.PathBuffer, address, phone, email *string) []error {
	var errs []error
	if address != nil {
		*address = strings.TrimSpace(*address)
		// An address has several lines.
		errs = append(errs, checkLine(path, "address", strings.ReplaceAll(*address, "\n", " "))...)
	}
	if phone != nil {
		*phone = strings.TrimSpace(*phone)
		errs = append(errs, checkLine(path, "phone", *phone)...)
	}
	if email != nil {
		*email = strings.TrimSpace(*email)
		if *email != "" && !isEmail(*email) {
			errs = append(errs, invalid(path.With("email"), notAnEmail))
		}
	}
	return errs
}

// checkLine refuses control characters. PostgreSQL cannot store NUL, so it would answer 500.
func checkLine(path *huma.PathBuffer, name, value string) []error {
	if strings.ContainsFunc(value, unicode.IsControl) {
		return []error{invalid(path.With(name), unreadableText)}
	}
	return nil
}

// isEmail wants the address alone: the parser also takes "Name <a@b>".
func isEmail(value string) bool {
	parsed, err := mail.ParseAddress(value)
	return err == nil && parsed.Address == value
}

// searchText trims the text of a query. A URL can also hold bytes that are no text.
func searchText(q *string) []error {
	*q = strings.TrimSpace(*q)
	if unreadable(*q) {
		return []error{invalid("query.q", unreadableText)}
	}
	return nil
}

func unreadable(text string) bool {
	return !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl)
}

func invalid(location, message string) error {
	return &huma.ErrorDetail{Location: location, Message: message}
}
