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

// The keys of the module auth (docs/modules/auth/README.md).
const (
	AccountAccess           Key = "account:access"
	AccountSetupAccess      Key = "account_setup:access"
	AccountSetupResetFactor Key = "account_setup:reset_factor"
)

// Def describes one key.
type Def struct {
	Scope      Scope
	Requires   []Key       // keys of the same module that this key needs
	References []Reference // choices of other modules that the task needs
}

var registry = map[Key]Def{
	AccountAccess:           {Scope: Company},
	AccountSetupAccess:      {Scope: Group},
	AccountSetupResetFactor: {Scope: Group},
}

// owners maps a reference to the read key of the module that owns the data. No module offers one yet.
var owners = map[Reference]Key{}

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

// Opens reports whether one of the held keys may use the choice.
func Opens(held []Key, ref Reference) bool {
	owner, owned := owners[ref]
	return slices.ContainsFunc(held, func(k Key) bool {
		return (owned && k == owner) || slices.Contains(registry[k].References, ref)
	})
}
