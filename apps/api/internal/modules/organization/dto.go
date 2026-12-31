package organization

import (
	"encoding/json"
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

// OrganizationDTO is the complete structure of one Company. The limits of data.md bound it, so it has no pages (D10).
type OrganizationDTO struct {
	Divisions []DivisionDTO    `json:"divisions" nullable:"false" doc:"Sorted by name. The parent makes the tree"`
	Roles     []CompanyRoleDTO `json:"roles" nullable:"false" doc:"Each Jabatan, sorted by the rank of its Position"`
	Positions []PositionDTO    `json:"positions" nullable:"false" doc:"The choices for a new Jabatan"`
}

type DivisionDTO struct {
	ID       uuid.UUID  `json:"id"`
	ParentID *uuid.UUID `json:"parent_id" doc:"The Division above, or null at the top"`
	Name     string     `json:"name"`
	Version  int32      `json:"version"`
}

// CompanyRoleDTO is one Jabatan in the tree. Its name is "Division · Position" (BR4).
type CompanyRoleDTO struct {
	ID           uuid.UUID `json:"id"`
	DivisionID   uuid.UUID `json:"division_id"`
	PositionID   uuid.UUID `json:"position_id"`
	PositionName string    `json:"position_name"`
	PeopleCount  int       `json:"people_count" doc:"How many Accounts hold it"`
	ModuleCount  int       `json:"module_count" doc:"In how many modules it has a right. 0 opens nothing"`
	Version      int32     `json:"version"`
}

// PositionDTO is one level of the ranked list of the Group (BR3).
type PositionDTO struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Rank    int       `json:"rank" doc:"1 is the highest"`
	Version int32     `json:"version"`
}

type PositionList struct {
	Items []PositionDTO `json:"items" nullable:"false" doc:"Sorted by rank"`
}

type NewDivision struct {
	Name     string     `json:"name" minLength:"1" maxLength:"100"`
	ParentID *uuid.UUID `json:"parent_id" required:"false" doc:"The Division above. Without it the Division is at the top"`
}

// Resolve trims the name, so " HR" is not a second name beside "HR".
func (in *NewDivision) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return trimName(&in.Name, path)
}

// DivisionChange changes the sent fields. A missing one stays.
type DivisionChange struct {
	Name     *string      `json:"name,omitempty" minLength:"1" maxLength:"100"`
	ParentID ParentChoice `json:"parent_id" required:"false" doc:"The new Division above, or null for the top. A missing field moves nothing"`
	Version  int32        `json:"version" minimum:"1"`
}

func (in *DivisionChange) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if in.Name == nil {
		return nil
	}
	return trimName(in.Name, path)
}

// ParentChoice tells a missing parent from null: null moves the Division to the top.
type ParentChoice struct {
	Sent bool
	ID   *uuid.UUID
}

func (c *ParentChoice) UnmarshalJSON(raw []byte) error {
	c.Sent = true
	return json.Unmarshal(raw, &c.ID)
}

// Schema documents the value as it is on the wire.
func (ParentChoice) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "uuid", Nullable: true}
}

type NewCompanyRole struct {
	DivisionID uuid.UUID `json:"division_id"`
	PositionID uuid.UUID `json:"position_id"`
}

type NewPosition struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
}

func (in *NewPosition) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return trimName(&in.Name, path)
}

// PositionChange renames a Position. PositionOrder moves it.
type PositionChange struct {
	Name    *string `json:"name,omitempty" minLength:"1" maxLength:"100"`
	Version int32   `json:"version" minimum:"1"`
}

func (in *PositionChange) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if in.Name == nil {
		return nil
	}
	return trimName(in.Name, path)
}

// PositionOrder is the whole list in its new order, the highest first. Each version is the one that the page showed.
type PositionOrder struct {
	Positions []PositionVersion `json:"positions" nullable:"false" minItems:"1" maxItems:"50"`
}

type PositionVersion struct {
	ID      uuid.UUID `json:"id"`
	Version int32     `json:"version" minimum:"1"`
}

// trimName reports a name of spaces only. The tag refused an empty one already.
func trimName(name *string, path *huma.PathBuffer) []error {
	sent := *name
	*name = strings.TrimSpace(sent)
	if *name == "" && sent != "" {
		return []error{apierror.Required(path.With("name"))}
	}
	return nil
}

func toDivision(row store.ListDivisionsRow) DivisionDTO {
	return DivisionDTO{ID: row.ID, ParentID: row.ParentID, Name: row.Name, Version: row.Version}
}

func toCompanyRole(row store.ListCompanyRolesRow) CompanyRoleDTO {
	return CompanyRoleDTO{
		ID: row.ID, DivisionID: row.DivisionID, PositionID: row.PositionID, PositionName: row.PositionName,
		PeopleCount: int(row.PeopleCount), ModuleCount: moduleCount(row.Keys, permission.Company), Version: row.Version,
	}
}

// moduleCount counts the modules in which the stored keys give a right. A key of the other scope gives none.
func moduleCount(stored []string, scope permission.Scope) int {
	modules := map[string]bool{}
	for _, name := range stored {
		if def, known := permission.Lookup(permission.Key(name)); known && def.Scope == scope {
			modules[def.Module] = true
		}
	}
	return len(modules)
}

func toPosition(row store.ListPositionsRow) PositionDTO {
	return PositionDTO{ID: row.ID, Name: row.Name, Rank: int(row.ShownRank), Version: row.Version}
}

// each never returns nil: the contract says that a list is never null.
func each[From, To any](rows []From, to func(From) To) []To {
	out := make([]To, len(rows))
	for i, row := range rows {
		out[i] = to(row)
	}
	return out
}
