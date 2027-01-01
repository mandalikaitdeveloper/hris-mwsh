package organization

import "uuid"

// CopyCompanies names the Company whose structure is copied and the one that gets it.
type CopyCompanies struct {
	SourceCompanyID uuid.UUID `json:"source_company_id"`
	TargetCompanyID uuid.UUID `json:"target_company_id"`
}

// CopyInput confirms a preview.
type CopyInput struct {
	CopyCompanies
	Fingerprint string `json:"fingerprint" minLength:"64" maxLength:"64" doc:"The one of the preview. Another source is 409 stale_version"`
	IncludeKeys bool   `json:"include_keys" doc:"Give each new Jabatan the rights of its source too. This needs the right to give Company rights"`
	Reason      Reason `json:"reason,omitempty" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required with include_keys"`
}

// CopyPreviewDTO is what a copy would do now.
type CopyPreviewDTO struct {
	NewDivisions []CopyDivisionDTO `json:"new_divisions" nullable:"false" doc:"Each parent stands before its children"`
	NewRoles     []CopyRoleDTO     `json:"new_roles" nullable:"false"`
	Skipped      CopySkippedDTO    `json:"skipped" doc:"What the target has already. The copy never changes it"`
	Fingerprint  string            `json:"fingerprint" doc:"Names this state of the source and its rights"`
}

type CopySkippedDTO struct {
	Divisions []CopyDivisionDTO `json:"divisions" nullable:"false"`
	Roles     []CopyRoleDTO     `json:"roles" nullable:"false"`
}

type CopyDivisionDTO struct {
	Name       string  `json:"name"`
	ParentName *string `json:"parent_name" doc:"The Division above, or null at the top"`
}

type CopyRoleDTO struct {
	DivisionName string          `json:"division_name"`
	PositionName string          `json:"position_name"`
	Rights       []CopyRightsDTO `json:"rights" nullable:"false" doc:"The rights in the source"`
}

// CopyRightsDTO holds texts only: the web app names no key (FS12).
type CopyRightsDTO struct {
	Module string   `json:"module"`
	Labels []string `json:"labels" nullable:"false"`
}

type CopyResultDTO struct {
	DivisionsAdded   int `json:"divisions_added"`
	RolesAdded       int `json:"roles_added"`
	DivisionsSkipped int `json:"divisions_skipped"`
	RolesSkipped     int `json:"roles_skipped"`
}
