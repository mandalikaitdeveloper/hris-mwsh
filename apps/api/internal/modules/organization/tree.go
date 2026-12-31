package organization

import "uuid"

// The limits of docs/modules/organization/data.md. The service checks them under the lock of the structure.
const (
	maxLevels     = 10
	maxDivisions  = 500
	maxRoles      = 2000
	maxPositions  = 50
	maxGroupRoles = 100
)

// tree maps each Division of one Company to the Division above it. A Division at the top has nil.
type tree map[uuid.UUID]*uuid.UUID

func treeOf(divisions []DivisionDTO) tree {
	all := make(tree, len(divisions))
	for _, one := range divisions {
		all[one.ID] = one.ParentID
	}
	return all
}

func (t tree) has(id uuid.UUID) bool {
	_, ok := t[id]
	return ok
}

// path returns the Division and every Division above it, the nearest first. The number of Divisions bounds the walk, so
// a cycle that somebody made in the database never hangs a request.
func (t tree) path(id uuid.UUID) []uuid.UUID {
	path := []uuid.UUID{id}
	for above := t[id]; above != nil && len(path) <= len(t); above = t[*above] {
		path = append(path, *above)
	}
	return path
}

// levelsBelow returns the number of levels of the part of the tree that starts with the Division. It is 1 for a leaf.
func (t tree) levelsBelow(id uuid.UUID) int {
	levels := 1
	for one := range t {
		for i, above := range t.path(one) {
			if above == id {
				levels = max(levels, i+1)
			}
		}
	}
	return levels
}

// checkMove reports why the Division cannot go below the parent. nil is the top, where each part of the tree fits.
func (t tree) checkMove(id uuid.UUID, parent *uuid.UUID) error {
	if parent == nil {
		return nil
	}
	if !t.has(*parent) {
		return ErrParentNotFound
	}
	above := t.path(*parent)
	for _, one := range above {
		if one == id {
			return ErrDivisionCycle
		}
	}
	if len(above)+t.levelsBelow(id) > maxLevels {
		return ErrTooManyLevels
	}
	return nil
}
