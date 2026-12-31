package organization

import (
	"slices"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
)

// Reason says why rights change. The audit log keeps it.
type Reason string

const (
	ReasonFirstSetup  Reason = "first_setup"
	ReasonDutyAdded   Reason = "duty_added"
	ReasonDutyRemoved Reason = "duty_removed"
	ReasonWrongData   Reason = "wrong_data"
	ReasonOther       Reason = "other"
)

// Known reports whether the reason is one of the list.
func (r Reason) Known() bool {
	switch r {
	case ReasonFirstSetup, ReasonDutyAdded, ReasonDutyRemoved, ReasonWrongData, ReasonOther:
		return true
	}
	return false
}

// RoleKeysInput replaces every right of a Jabatan or a Group role.
type RoleKeysInput struct {
	Keys    []string `json:"keys" nullable:"false" maxItems:"100" doc:"The complete set, as the catalog of the role names them. Empty takes every right"`
	Reason  Reason   `json:"reason" enum:"first_setup,duty_added,duty_removed,wrong_data,other"`
	Version int32    `json:"version" minimum:"1"`
}

// wanted returns the sent keys, sorted and once each. A key that the registry does not know, one of the other scope,
// and a key without the key that it needs are refused at the path "keys".
func (in RoleKeysInput) wanted(scope permission.Scope) ([]permission.Key, error) {
	keys := each(in.Keys, func(name string) permission.Key { return permission.Key(name) })
	slices.Sort(keys)
	keys = slices.Compact(keys)
	for _, key := range keys {
		def, known := permission.Lookup(key)
		if !known || def.Scope != scope {
			return nil, refusedKeys("Hak akses tidak dikenal. Muat ulang halaman, lalu coba lagi.")
		}
		if !holdsEach(keys, def.Requires) {
			return nil, refusedKeys("Pilih “Lihat” untuk setiap modul yang hak aksesnya diberikan.")
		}
	}
	return keys, nil
}

func refusedKeys(text string) error {
	return apierror.ValidationFailed(apierror.Detail{Path: "keys", Code: "invalid", Message: text})
}

// RightDTO is one choice of the editor. The key is an opaque value: the web app sends it back and never names it (FS12).
type RightDTO struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Help      string   `json:"help" doc:"What the right covers. Can be empty"`
	Requires  []string `json:"requires" nullable:"false" doc:"Keys of the same module that must be chosen with it"`
	Grantable bool     `json:"grantable" doc:"Whether the caller may give and take it here"`
}

// RightsModuleDTO is one row of the editor.
type RightsModuleDTO struct {
	Label   string     `json:"label"`
	Levels  []RightDTO `json:"levels" nullable:"false" doc:"\"Lihat\" and then \"Kelola\". No chosen one is \"Tidak Ada\""`
	Actions []RightDTO `json:"actions" nullable:"false" doc:"Each sensitive action has a tick of its own"`
}

// RoleHolderDTO is an Account that holds the role.
type RoleHolderDTO struct {
	AccountID uuid.UUID `json:"account_id"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
}

// RoleRights is the common part of the rights page of a Jabatan and of a Group role.
type RoleRights struct {
	Modules     []RightsModuleDTO `json:"modules" nullable:"false" doc:"The catalog of the rights"`
	Keys        []string          `json:"keys" nullable:"false" doc:"The rights that the role holds"`
	IsOwn       bool              `json:"is_own" doc:"Whether the caller holds the role. Nobody changes the own rights"`
	PeopleCount int               `json:"people_count"`
	Holders     []RoleHolderDTO   `json:"holders" nullable:"false" doc:"The first 20 people who received it"`
	Version     int32             `json:"version"`
}

type CompanyRoleRightsDTO struct {
	ID           uuid.UUID `json:"id"`
	DivisionID   uuid.UUID `json:"division_id"`
	DivisionName string    `json:"division_name"`
	PositionID   uuid.UUID `json:"position_id"`
	PositionName string    `json:"position_name"`
	RoleRights
}

// GroupRoleDTO is one row of the list of Group roles.
type GroupRoleDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	IsSystem    bool      `json:"is_system" doc:"The system role holds every right, and nobody changes it"`
	PeopleCount int       `json:"people_count"`
	ModuleCount int       `json:"module_count" doc:"In how many modules it has a right"`
	Version     int32     `json:"version"`
}

type GroupRoleList struct {
	Items []GroupRoleDTO `json:"items" nullable:"false" doc:"The system role first, then by name"`
}

type GroupRoleRightsDTO struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	IsSystem bool      `json:"is_system"`
	RoleRights
}

type NewGroupRole struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
}

func (in *NewGroupRole) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	return trimName(&in.Name, path)
}

type GroupRoleChange struct {
	Name    *string `json:"name,omitempty" minLength:"1" maxLength:"100"`
	Version int32   `json:"version" minimum:"1"`
}

func (in *GroupRoleChange) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if in.Name == nil {
		return nil
	}
	return trimName(in.Name, path)
}

// RoleOption is one choice for a form of another module. It never gets a fourth field (S27).
type RoleOption struct {
	ID    uuid.UUID `json:"id"`
	Label string    `json:"label"`
	Hint  string    `json:"hint" doc:"Always empty here"`
}

type RoleOptionList struct {
	Items []RoleOption `json:"items" nullable:"false" doc:"At most 20. More matches mean: type more"`
}

// OptionQuery finds choices by a text, or the labels of known ids.
type OptionQuery struct {
	Q   string      `query:"q" maxLength:"64" doc:"Search text"`
	IDs []uuid.UUID `query:"ids" maxItems:"20" doc:"Only these ids"`
}

// catalog describes every key of the scope for the editor.
func catalog(scope permission.Scope, grantable func(permission.Key) bool) []RightsModuleDTO {
	return each(permission.Catalog(scope), func(module permission.Module) RightsModuleDTO {
		row := RightsModuleDTO{Label: module.Label, Levels: []RightDTO{}, Actions: []RightDTO{}}
		for _, entry := range module.Entries {
			right := RightDTO{
				Key: string(entry.Key), Label: entry.Label, Help: entry.Help, Requires: keyNames(entry.Requires),
				Grantable: grantable(entry.Key),
			}
			if entry.Level == permission.LevelAction {
				row.Actions = append(row.Actions, right)
				continue
			}
			row.Levels = append(row.Levels, right)
		}
		return row
	})
}

func toGroupRole(row store.ListGroupRolesRow) GroupRoleDTO {
	role := GroupRoleDTO{
		ID: row.ID, Name: row.Name, IsSystem: row.IsSystem, PeopleCount: int(row.PeopleCount),
		ModuleCount: moduleCount(row.Keys, permission.Group), Version: row.Version,
	}
	if row.IsSystem {
		role.ModuleCount = len(permission.Catalog(permission.Group)) // it stores no key and holds every one
	}
	return role
}
