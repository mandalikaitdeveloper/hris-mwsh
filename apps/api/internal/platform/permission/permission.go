// Package permission is the registry of permission keys. It imports no module.
package permission

import (
	"maps"
	"slices"
)

// Key is the right to do one task.
type Key string

// Reference is a choice that a form of another module needs.
type Reference string

// Scope says where a key works.
type Scope int

const (
	// Company keys work inside one Company.
	Company Scope = iota + 1
	// Group keys work in the Group mode only.
	Group
)

// Level says how the editor of rights shows a key (ADR 0025).
type Level string

const (
	LevelRead   Level = "read"   // "Lihat"
	LevelWrite  Level = "write"  // "Kelola", which includes "Lihat"
	LevelAction Level = "action" // a sensitive action with a tick of its own (organization BR6)
)

// Def describes one key. The texts are Indonesian: the web app shows them and never names a key (FS12).
type Def struct {
	Scope  Scope
	Module string // the name of the module in the editor
	Level  Level
	Label  string
	Help   string // what the right covers, when the label does not say it. It can be empty
	// Requires are keys of the same module that this key needs.
	Requires []Key
	// References are choices of other modules that the task needs.
	References []Reference
}

// Entry is one key with its description.
type Entry struct {
	Key Key
	Def
}

// Module is one row of the editor. Its entries start with the read key.
type Module struct {
	Label   string
	Entries []Entry
}

var registry = index(entries)

func index(all []Entry) map[Key]Def {
	found := make(map[Key]Def, len(all))
	for _, entry := range all {
		found[entry.Key] = entry.Def
	}
	return found
}

// Lookup returns the definition of a key.
func Lookup(k Key) (Def, bool) {
	d, ok := registry[k]
	return d, ok
}

// All returns every key of the scope, sorted. The system role holds them (BR26).
func All(scope Scope) []Key {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(registry)), func(k Key) bool {
		return registry[k].Scope != scope
	})
}

// Catalog returns every key of the scope for the editor of rights, by module, in the order of the sidebar.
func Catalog(scope Scope) []Module {
	var modules []Module
	for _, entry := range entries {
		if entry.Scope != scope {
			continue
		}
		at := slices.IndexFunc(modules, func(m Module) bool { return m.Label == entry.Module })
		if at < 0 {
			at = len(modules)
			modules = append(modules, Module{Label: entry.Module})
		}
		modules[at].Entries = append(modules[at].Entries, entry)
	}
	return modules
}

// Owners returns the read keys of the module that owns the choice, one per scope. They open it too.
func Owners(ref Reference) []Key { return slices.Clone(owners[ref]) }

// Opens reports whether one of the held keys may use the choice.
func Opens(held []Key, ref Reference) bool {
	return slices.ContainsFunc(held, func(k Key) bool {
		return slices.Contains(owners[ref], k) || slices.Contains(registry[k].References, ref)
	})
}

// OpenReferences returns every choice that the held keys may use, sorted. It never returns nil: the contract of the
// session answer says that the field is a list.
func OpenReferences(held []Key) []Reference {
	open := []Reference{}
	for _, ref := range slices.Sorted(maps.Keys(owners)) {
		if Opens(held, ref) {
			open = append(open, ref)
		}
	}
	return open
}
