package permission_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
)

var scopes = []permission.Scope{permission.Company, permission.Group}

// The keys of the READMEs of auth, company, location, and organization. A new key is a decision, so this list changes with it.
func TestTheRegistryHoldsTheKeysOfTheDesignWithTheirScope(t *testing.T) {
	require.Equal(t, []permission.Key{
		"account:access", "account:export", "account:read", "account:write",
		"company:read", "company:write",
		"location:delete", "location:import", "location:read", "location:write",
		"organization:delete", "organization:grant", "organization:read", "organization:write",
	}, permission.All(permission.Company))
	require.Equal(t, []permission.Key{
		"account_setup:access", "account_setup:export", "account_setup:read", "account_setup:reset_factor", "account_setup:write",
		"company_setup:change_status", "company_setup:export", "company_setup:read", "company_setup:write",
		"group_role:delete", "group_role:grant", "group_role:read", "group_role:write",
		"location_setup:delete", "location_setup:import", "location_setup:read", "location_setup:write",
		"organization_setup:delete", "organization_setup:grant", "organization_setup:read", "organization_setup:write",
	}, permission.All(permission.Group))

	def, ok := permission.Lookup(permission.AccountAccess)
	require.True(t, ok)
	require.Equal(t, permission.Company, def.Scope)

	_, ok = permission.Lookup("account:unknown")
	require.False(t, ok, "an unknown stored key gives nothing")
}

// The registry walk (S27, ADR 0025): the editor needs each text, and a key above "Lihat" needs the read key of its module.
func TestEveryKeyDescribesItselfForTheEditor(t *testing.T) {
	for _, scope := range scopes {
		for _, key := range permission.All(scope) {
			def, ok := permission.Lookup(key)
			require.True(t, ok)
			module, action, found := strings.Cut(string(key), ":")
			require.True(t, found, key)
			require.NotEmpty(t, def.Module, key)
			require.NotEmpty(t, def.Label, key)

			read := permission.Key(module + ":read")
			switch def.Level {
			case permission.LevelRead:
				require.Equal(t, "read", action, key)
				require.Empty(t, def.Requires, key)
			case permission.LevelWrite:
				require.Equal(t, "write", action, key)
				require.Equal(t, []permission.Key{read}, def.Requires, key)
			case permission.LevelAction:
				require.NotContains(t, []string{"read", "write"}, action, key)
				require.Equal(t, []permission.Key{read}, def.Requires, key)
			default:
				t.Fatalf("%s has no level", key)
			}
			for _, required := range def.Requires {
				other, ok := permission.Lookup(required)
				require.True(t, ok, required)
				require.Equal(t, scope, other.Scope, key)
				require.Equal(t, def.Module, other.Module, key)
			}
		}
	}
}

// S27: a reference without an owner is a choice that no options endpoint offers.
func TestEveryReferenceHasAnOwnerThatReadsTheData(t *testing.T) {
	for _, scope := range scopes {
		for _, key := range permission.All(scope) {
			def, _ := permission.Lookup(key)
			for _, ref := range def.References {
				owners := permission.Owners(ref)
				require.NotEmpty(t, owners, "%s needs %s", key, ref)
				for _, owner := range owners {
					found, ok := permission.Lookup(owner)
					require.True(t, ok, owner)
					require.Equal(t, permission.LevelRead, found.Level, owner)
				}
			}
		}
	}
}

func TestTheCatalogShowsEachKeyOfTheScopeOnce(t *testing.T) {
	for _, scope := range scopes {
		var keys []permission.Key
		modules := map[string]bool{}
		for _, module := range permission.Catalog(scope) {
			require.False(t, modules[module.Label], "two modules are called %s", module.Label)
			modules[module.Label] = true
			require.Equal(t, permission.LevelRead, module.Entries[0].Level, module.Label)
			labels := map[string]bool{}
			for _, entry := range module.Entries {
				require.Equal(t, module.Label, entry.Module)
				require.False(t, labels[entry.Label], "%s has two rights called %s", module.Label, entry.Label)
				labels[entry.Label] = true
				keys = append(keys, entry.Key)
			}
		}
		require.ElementsMatch(t, permission.All(scope), keys)
	}

	var labels []string
	for _, module := range permission.Catalog(permission.Group) {
		labels = append(labels, module.Label)
	}
	require.Equal(t, []string{"Perusahaan", "Struktur Organisasi", "Lokasi", "Pengguna", "Role Grup"}, labels, "the order of the sidebar")
}

// S27: the session answer lists the open choices, so the web app shows a form only with its choices.
func TestTheOpenReferencesOfASetOfKeysAreSortedAndNeverNull(t *testing.T) {
	cases := []struct {
		name string
		held []permission.Key
		open []permission.Reference
	}{
		{"no key", nil, []permission.Reference{}},
		{"a key that lists none", []permission.Key{permission.AccountAccess}, []permission.Reference{}},
		{"an unknown key", []permission.Key{"account:unknown"}, []permission.Reference{}},
		{"a key of the task", []permission.Key{permission.AccountSetupRead}, []permission.Reference{permission.RefCompany, permission.RefCompanyRole}},
		{"the read key of the owner", []permission.Key{permission.GroupRoleRead}, []permission.Reference{permission.RefGroupRole}},
		{"every Company key", permission.All(permission.Company), []permission.Reference{permission.RefCompanyRole}},
		{"every Group key", permission.All(permission.Group), []permission.Reference{permission.RefCompany, permission.RefCompanyRole, permission.RefGroupRole}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.open, permission.OpenReferences(tc.held))
		})
	}
}

func TestAKeyOpensOnlyTheChoicesOfItsTask(t *testing.T) {
	require.False(t, permission.Opens(permission.All(permission.Company), "nothing"))
	require.False(t, permission.Opens([]permission.Key{""}, "nothing"))

	// organization AC7: the right for people opens the choice of a Jabatan, and so does its owner.
	for _, key := range []permission.Key{
		permission.AccountRead, permission.AccountWrite, permission.OrganizationRead,
		permission.AccountSetupRead, permission.AccountSetupWrite, permission.OrganizationSetupRead,
	} {
		require.True(t, permission.Opens([]permission.Key{key}, permission.RefCompanyRole), key)
	}
	for _, key := range []permission.Key{permission.AccountAccess, permission.CompanyRead, permission.GroupRoleRead} {
		require.False(t, permission.Opens([]permission.Key{key}, permission.RefCompanyRole), key)
	}
	require.True(t, permission.Opens([]permission.Key{permission.AccountSetupWrite}, permission.RefGroupRole))
	require.False(t, permission.Opens([]permission.Key{permission.AccountSetupRead}, permission.RefGroupRole))
	require.True(t, permission.Opens([]permission.Key{permission.AccountSetupRead}, permission.RefCompany))
	require.True(t, permission.Opens([]permission.Key{permission.OrganizationSetupRead}, permission.RefCompany))
	require.True(t, permission.Opens([]permission.Key{permission.CompanySetupRead}, permission.RefCompany))
	require.False(t, permission.Opens([]permission.Key{permission.GroupRoleRead}, permission.RefCompany))
	// location: a Group right for the Locations chooses a Company, and a Company right chooses none.
	require.True(t, permission.Opens([]permission.Key{permission.LocationSetupRead}, permission.RefCompany))
	require.True(t, permission.Opens([]permission.Key{permission.LocationSetupWrite}, permission.RefCompany))
	require.False(t, permission.Opens([]permission.Key{permission.LocationSetupDelete}, permission.RefCompany))
	require.False(t, permission.Opens([]permission.Key{permission.LocationWrite}, permission.RefCompany))
	// A file names its Companies by code, so the import needs no choice of a Company.
	require.False(t, permission.Opens([]permission.Key{permission.LocationSetupImport}, permission.RefCompany))
}
