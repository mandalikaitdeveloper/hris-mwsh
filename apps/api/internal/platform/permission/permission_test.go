package permission_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/permission"
)

func TestRegistryHoldsTheKeysOfAuthWithTheirScope(t *testing.T) {
	require.Equal(t, []permission.Key{"account:access"}, permission.All(permission.Company))
	require.Equal(t, []permission.Key{"account_setup:access", "account_setup:reset_factor"}, permission.All(permission.Group))

	def, ok := permission.Lookup(permission.AccountAccess)
	require.True(t, ok)
	require.Equal(t, permission.Company, def.Scope)

	_, ok = permission.Lookup("account:unknown")
	require.False(t, ok, "an unknown stored key gives nothing")
}

func TestEveryRequiredKeyHasTheSameModuleAndScope(t *testing.T) {
	for _, scope := range []permission.Scope{permission.Company, permission.Group} {
		for _, key := range permission.All(scope) {
			def, ok := permission.Lookup(key)
			require.True(t, ok)
			module, _, _ := strings.Cut(string(key), ":")
			for _, required := range def.Requires {
				other, ok := permission.Lookup(required)
				require.True(t, ok, required)
				require.Equal(t, def.Scope, other.Scope, key)
				require.True(t, strings.HasPrefix(string(required), module+":"), key)
			}
		}
	}
}

func TestNoKeyOpensAReferenceThatNobodyOwns(t *testing.T) {
	require.False(t, permission.Opens(permission.All(permission.Company), "nothing"))
	require.False(t, permission.Opens([]permission.Key{""}, "nothing"))
}
