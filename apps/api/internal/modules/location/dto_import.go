package location

import "github.com/danielgtaylor/huma/v2"

// The contract of the CSV import of Locations (docs/modules/location/api.md → Import, ADR 0030). Both modes share it.

// LocationImportColumnDTO describes one column of the template, for the help on the upload page.
type LocationImportColumnDTO struct {
	Name     string `json:"name" doc:"Header name in the file"`
	Required bool   `json:"required" doc:"Every row needs a value"`
	Example  string `json:"example"`
	Help     string `json:"help" doc:"Rule of the cell, as text for the person"`
}

// LocationImportColumnList holds the columns of the template of one mode.
type LocationImportColumnList struct {
	Items []LocationImportColumnDTO `json:"items" nullable:"false" doc:"In the order of the template"`
}

// LocationImportDTO is one import: a run in the Company mode, and a batch in the Group mode.
type LocationImportDTO struct {
	ID     string `json:"id" format:"uuid"`
	Status string `json:"status" enum:"previewed,running,done" doc:"done when each run ended, also with a failed one"`
	// One entry per Company of the file; the Company mode has one.
	Companies    []LocationImportCompanyDTO `json:"companies" nullable:"false" doc:"One entry per Company of the file"`
	RejectedRows []LocationImportRowDTO     `json:"rejected_rows" nullable:"false" doc:"The reasons of the first 100 wrong rows. A row with more than one wrong cell can have more than one entry. Empty when the rows are gone"`
	Wrong        int32                      `json:"wrong" minimum:"0" doc:"Rows of the file that are wrong with each choice of existing"`
	// The sum of wrong and this number is the count of wrong rows with "update".
	WrongOnUpdate  int32    `json:"wrong_on_update" minimum:"0" doc:"Rows of the file that are also wrong with update"`
	IgnoredColumns []string `json:"ignored_columns" nullable:"false" maxItems:"20" doc:"Header names of the file that the template does not have, without Alasan"`
}

// TransformSchema limits each ignored header name: a tag limits the array only.
func (LocationImportDTO) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	maxLength := 60
	names := schema.Properties["ignored_columns"].Items
	names.MaxLength = &maxLength
	names.PrecomputeMessages()
	return schema
}

// LocationImportCompanyDTO is the run of one Company.
type LocationImportCompanyDTO struct {
	ID            string  `json:"id" format:"uuid" doc:"Id of the Company"`
	Code          string  `json:"code" doc:"Code of the Company"`
	Name          string  `json:"name" doc:"Name of the Company"`
	Status        string  `json:"status" enum:"previewed,pending,running,done,failed"`
	Failure       *string `json:"failure" doc:"Null without a failure. busy stays on a previewed run that a start could not take"`
	New           int32   `json:"new" minimum:"0" doc:"Rows with a code that the Company does not have"`
	Existing      int32   `json:"existing" minimum:"0" doc:"Rows with a code of a stored Location"`
	Wrong         int32   `json:"wrong" minimum:"0" doc:"Rows that are wrong with each choice of existing"`
	WrongOnUpdate int32   `json:"wrong_on_update" minimum:"0" doc:"Rows that are also wrong with update"`
	Added         int32   `json:"added" minimum:"0" doc:"0 until the run is done"`
	Updated       int32   `json:"updated" minimum:"0" doc:"0 until the run is done"`
	Unchanged     int32   `json:"unchanged" minimum:"0" doc:"0 until the run is done"`
	Skipped       int32   `json:"skipped" minimum:"0" doc:"0 until the run is done"`
}

// TransformSchema gives failure its closed list and null: an enum beside a nullable type would refuse null.
func (LocationImportCompanyDTO) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	failure := &huma.Schema{Type: huma.TypeString, Enum: []any{"rows_changed", "right_lost", "stopped", "busy"}}
	failure.PrecomputeMessages()
	schema.Properties["failure"] = &huma.Schema{
		Description: schema.Properties["failure"].Description,
		AnyOf:       []*huma.Schema{failure, {Type: "null"}},
	}
	return schema
}

// LocationImportRowDTO is one reason why a row of the file is wrong.
type LocationImportRowDTO struct {
	Line        int32   `json:"line" minimum:"1" doc:"Line in the file"`
	CompanyCode *string `json:"company_code" doc:"Null in the Company mode, and for an empty cell"`
	Column      *string `json:"column" doc:"Header name, or null when the reason is about the whole row"`
	Message     string  `json:"message" doc:"Text that is safe to show to the user"`
	UpdateOnly  bool    `json:"update_only" doc:"The row is wrong with update only"`
}

// LocationImportStartInput is the choice for the rows whose code the Company already has (BR23).
type LocationImportStartInput struct {
	Existing string `json:"existing" enum:"skip,update"`
}

// locationImportForm is the multipart body of an upload. The kind comes from the bytes, not from the type of the part.
type locationImportForm struct {
	File huma.FormFile `form:"file" required:"true" doc:"CSV file, at most 1 MB"`
}
