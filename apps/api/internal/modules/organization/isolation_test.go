package organization_test

import (
	"net/netip"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/testkit"
)

// T10: the owner of the tables passes every policy here, so only the filter of each query keeps the Companies apart
// (S09). The HTTP tests prove the same as hris_app, with the policies.
func TestTheQueriesKeepTheCompaniesApartWithoutThePolicies(t *testing.T) {
	kit := testkit.NewDB(t)
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	svc := organization.New(organization.Deps{
		Pool: kit.Owner, Companies: companies.New(companies.Deps{Pool: kit.Owner}),
		Limiter: ratelimit.New(cache, []byte(t.Name()+kit.NewCompany(t).String())), HolderNames: noNames,
	})
	ptA, ptB := kit.NewCompany(t), kit.NewCompany(t)
	who := companyActor(t, kit, ptA, permission.All(permission.Company)...)
	own, division := kit.NewDivision(t, ptA), kit.NewDivision(t, ptB)
	role := kit.NewCompanyRole(t, ptB, permission.AccountRead)
	budi := hold(t, kit, ptB, role)
	name := "Lain"

	structure, err := svc.Structure(t.Context(), who, ptA)
	require.NoError(t, err)
	require.Len(t, structure.Divisions, 2)
	require.Len(t, structure.Roles, 1)
	offered, err := svc.CompanyRoleOptions(t.Context(), who, ptA, organization.OptionQuery{}, netip.Addr{})
	require.NoError(t, err)
	require.Len(t, offered.Items, 1)

	_, err = svc.ChangeDivision(t.Context(), who, ptA, division, organization.DivisionChange{Name: &name, Version: 1})
	require.ErrorIs(t, err, organization.ErrDivisionNotFound)
	_, err = svc.ChangeDivision(t.Context(), who, ptA, own,
		organization.DivisionChange{ParentID: organization.ParentChoice{Sent: true, ID: &division}, Version: 1})
	require.ErrorIs(t, err, organization.ErrParentNotFound)
	require.ErrorIs(t, svc.DeleteDivision(t.Context(), who, ptA, division), organization.ErrDivisionNotFound)
	_, err = svc.AddCompanyRole(t.Context(), who, ptA, organization.NewCompanyRole{DivisionID: division, PositionID: kit.NewPosition(t)})
	require.ErrorIs(t, err, organization.ErrDivisionNotFound)
	_, err = svc.CompanyRole(t.Context(), who, ptA, role)
	require.ErrorIs(t, err, organization.ErrRoleNotFound)
	_, err = svc.SetCompanyRoleKeys(t.Context(), who, ptA, role,
		organization.RoleKeysInput{Keys: []string{}, Reason: organization.ReasonOther, Version: 1})
	require.ErrorIs(t, err, organization.ErrRoleNotFound)
	require.ErrorIs(t, svc.DeleteCompanyRole(t.Context(), who, ptA, role), organization.ErrRoleNotFound)

	require.Equal(t, []string{"account:read"}, storedKeys(t, kit, role))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM account_company_roles WHERE account_id = $1 AND role_id = $2`, budi, role))
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM audit_logs`))
}
