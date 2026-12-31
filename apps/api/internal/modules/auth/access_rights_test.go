package auth

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// AB4, AB11: the whole rule of "Rights of a target". The registry holds one Company key, so a Company key that the
// actor lacks is shown here with a key of a later module.
func TestWhoMayTouchTheAccessOfATarget(t *testing.T) {
	const later permission.Key = "later:write"
	companyID := uuid.NewV7()
	company := actor.Actor{AccountID: uuid.NewV7(), CompanyID: companyID}.WithKeys(permission.AccountAccess)
	group := actor.Actor{AccountID: uuid.NewV7()}.WithKeys(permission.AccountSetupAccess)

	for name, test := range map[string]struct {
		caller      actor.Actor
		callerGroup organization.GroupRights
		target      targetRights
		want        bool
	}{
		"company: no rights":            {caller: company, want: true},
		"company: same key":             {caller: company, target: targetRights{companyKeys: []permission.Key{permission.AccountAccess}}, want: true},
		"company: a key that it lacks":  {caller: company, target: targetRights{companyKeys: []permission.Key{later}}},
		"company: another Company":      {caller: company, target: targetRights{otherCompany: true}},
		"company: a Group role":         {caller: company, target: targetRights{groupRole: true}},
		"company: system target":        {caller: company, target: targetRights{system: true}},
		"company: system actor too":     {caller: company, callerGroup: organization.GroupRights{System: true}, target: targetRights{system: true, groupRole: true}},
		"group: no rights":              {caller: group, want: true},
		"group: rights in Companies":    {caller: group, target: targetRights{otherCompany: true, companyKeys: []permission.Key{later}}, want: true},
		"group: same Group key":         {caller: group, target: targetRights{groupRole: true, groupKeys: []permission.Key{permission.AccountSetupAccess}}, want: true},
		"group: a Group key it lacks":   {caller: group, target: targetRights{groupRole: true, groupKeys: []permission.Key{permission.AccountSetupResetFactor}}},
		"group: system target":          {caller: group, target: targetRights{system: true, groupRole: true}},
		"group: system actor, a holder": {caller: group, callerGroup: organization.GroupRights{System: true}, target: targetRights{system: true, groupRole: true}, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, mayTouch(test.caller, test.callerGroup, test.target))
		})
	}
}
