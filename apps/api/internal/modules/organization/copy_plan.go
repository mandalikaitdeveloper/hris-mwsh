package organization

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"uuid"

	"hris/api/internal/platform/permission"
)

// structure is what a copy reads of one Company.
type structure struct {
	companyID uuid.UUID
	divisions []DivisionDTO
	roles     []copiedRole
}

// copiedRole is a Jabatan with the rights that it really gives.
type copiedRole struct {
	ID, DivisionID, PositionID uuid.UUID
	PositionName               string
	Keys                       []permission.Key
}

// copyPlan says for each row of the source whether the target gets it. The ids of the new rows are made here.
type copyPlan struct {
	newDivisions, oldDivisions []plannedDivision
	newRoles, oldRoles         []plannedRole
}

type plannedDivision struct {
	id         uuid.UUID // in the target
	parentID   uuid.UUID // in the target, or the nil UUID at the top
	name       string
	parentName *string
}

type plannedRole struct {
	id, divisionID uuid.UUID // in the target
	divisionName   string
	source         copiedRole
}

// place names a Division by where it stands: below its parent, without a difference of capitals (BR2).
type place struct {
	parentID uuid.UUID
	name     string
}

// planCopy matches a Division with one of the same name below the matched parent, and a Jabatan by its Division and
// Position (flow.md → Copy of a structure).
func planCopy(source, target structure) copyPlan {
	taken := map[place]uuid.UUID{}
	for _, one := range target.divisions {
		taken[place{parentID: orNil(one.ParentID), name: strings.ToLower(one.Name)}] = one.ID
	}
	var plan copyPlan
	planned := map[uuid.UUID]plannedDivision{} // by the id in the source
	for _, one := range parentsFirst(source.divisions) {
		row := plannedDivision{name: one.Name}
		if one.ParentID != nil {
			parent := planned[*one.ParentID]
			row.parentID, row.parentName = parent.id, &parent.name
		}
		if id, exists := taken[place{parentID: row.parentID, name: strings.ToLower(one.Name)}]; exists {
			row.id = id
			plan.oldDivisions = append(plan.oldDivisions, row)
		} else {
			row.id = uuid.NewV7()
			plan.newDivisions = append(plan.newDivisions, row)
		}
		planned[one.ID] = row
	}

	type pair struct{ divisionID, positionID uuid.UUID }
	existing := map[pair]bool{}
	for _, one := range target.roles {
		existing[pair{one.DivisionID, one.PositionID}] = true
	}
	for _, one := range source.roles {
		division := planned[one.DivisionID]
		row := plannedRole{divisionID: division.id, divisionName: division.name, source: one}
		if existing[pair{division.id, one.PositionID}] {
			plan.oldRoles = append(plan.oldRoles, row)
			continue
		}
		row.id = uuid.NewV7()
		plan.newRoles = append(plan.newRoles, row)
	}
	return plan
}

// parentsFirst sorts by level and keeps the order by name within one.
func parentsFirst(divisions []DivisionDTO) []DivisionDTO {
	all := treeOf(divisions)
	levels := make(map[uuid.UUID]int, len(divisions))
	for _, one := range divisions {
		levels[one.ID] = len(all.path(one.ID))
	}
	sorted := slices.Clone(divisions)
	slices.SortStableFunc(sorted, func(a, b DivisionDTO) int { return cmp.Compare(levels[a.ID], levels[b.ID]) })
	return sorted
}

func orNil(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil()
	}
	return *id
}

// checkLimits holds for the target after the copy. The levels need no check: each row keeps its level.
func (p copyPlan) checkLimits(target structure) error {
	if len(target.divisions)+len(p.newDivisions) > maxDivisions {
		return ErrTooManyDivisions
	}
	if len(target.roles)+len(p.newRoles) > maxRoles {
		return ErrTooManyRoles
	}
	return nil
}

func (p copyPlan) nothing() bool { return len(p.newDivisions) == 0 && len(p.newRoles) == 0 }

func (p copyPlan) preview(fingerprint string) CopyPreviewDTO {
	division := func(one plannedDivision) CopyDivisionDTO {
		return CopyDivisionDTO{Name: one.name, ParentName: one.parentName}
	}
	role := func(one plannedRole) CopyRoleDTO {
		return CopyRoleDTO{DivisionName: one.divisionName, PositionName: one.source.PositionName, Rights: labelsOf(one.source.Keys)}
	}
	return CopyPreviewDTO{
		NewDivisions: each(p.newDivisions, division), NewRoles: each(p.newRoles, role),
		Skipped:     CopySkippedDTO{Divisions: each(p.oldDivisions, division), Roles: each(p.oldRoles, role)},
		Fingerprint: fingerprint,
	}
}

// labelsOf describes rights for a reader, by module.
func labelsOf(keys []permission.Key) []CopyRightsDTO {
	rights := []CopyRightsDTO{}
	for _, module := range permission.Catalog(permission.Company) {
		row := CopyRightsDTO{Module: module.Label}
		for _, entry := range module.Entries {
			if slices.Contains(keys, entry.Key) {
				row.Labels = append(row.Labels, entry.Label)
			}
		}
		if len(row.Labels) > 0 {
			rights = append(rights, row)
		}
	}
	return rights
}

// fingerprint names the state of the source with its rights. The copy writes only what it read together with an equal
// fingerprint, so the admin saw each row and each right that goes along (BR14).
func (s structure) fingerprint() (string, error) {
	divisions, roles := slices.Clone(s.divisions), slices.Clone(s.roles)
	slices.SortFunc(divisions, func(a, b DivisionDTO) int { return a.ID.Compare(b.ID) })
	slices.SortFunc(roles, func(a, b copiedRole) int { return a.ID.Compare(b.ID) })
	for i := range divisions {
		divisions[i].Version = 0 // a version alone changes nothing in the copy
	}
	for i := range roles {
		roles[i].PositionName = "" // the id names the Position
	}
	raw, err := json.Marshal([]any{s.companyID, divisions, roles})
	if err != nil {
		return "", fmt.Errorf("encode the structure: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
