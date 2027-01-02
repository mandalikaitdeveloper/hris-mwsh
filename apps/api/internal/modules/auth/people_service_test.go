package auth_test

import (
	"context"
	"net/netip"
	"os"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/location"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/testkit"
)

// peopleService works on one of the two pools. The owner passes the policies, so only the filters keep Companies apart.
func peopleService(pool *pgxpool.Pool) *auth.Service {
	companies := company.New(company.Deps{Pool: pool})
	return auth.New(auth.Deps{
		Pool: pool, Companies: companies, EmployeeFacts: employee.FactsOf,
		Organization: organization.New(organization.Deps{Pool: pool, Companies: companies}),
		Locations:    location.New(location.Deps{}),
	})
}

func companyActor(t *testing.T, a *testkit.App, companyID uuid.UUID, keys ...permission.Key) actor.Actor {
	t.Helper()
	session := a.HR(t, companyID, keys...)
	return actor.Actor{AccountID: session.AccountID, SessionID: session.SessionID, CompanyID: companyID, Audience: actor.AudienceHR}.WithKeys(keys...)
}

func groupActor(t *testing.T, a *testkit.App, keys ...permission.Key) actor.Actor {
	t.Helper()
	session := a.Group(t, keys...)
	return actor.Actor{AccountID: session.AccountID, SessionID: session.SessionID, Audience: actor.AudienceHR}.WithKeys(keys...)
}

// T10, S09, AB1: HR of PT A reaches no person of PT B, with the policies and without them.
func TestThePeopleOfTwoCompaniesStayApart(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	roleB := namedRole(t, a, ptB, "Gudang", "Lead")
	cici := namedHolder(t, a, "Cici", ptB, roleB)
	both := namedHolder(t, a, "Budi", ptB, roleB)
	manager := namedRole(t, a, ptA, "HR", "Manager")
	hold(t, a, both, ptA, manager)
	sari := companyActor(t, a, ptA, permission.AccountRead, permission.AccountWrite)
	denied := func(t *testing.T, err error, code apierror.Code) {
		t.Helper()
		var body *apierror.ErrorBody
		require.ErrorAs(t, err, &body)
		require.Equal(t, code, body.Code)
	}

	for name, pool := range map[string]*pgxpool.Pool{"with the policies": a.App, "without the policies": a.Owner} {
		t.Run(name, func(t *testing.T) {
			svc := peopleService(pool)

			page, err := svc.SearchAccounts(t.Context(), sari, auth.AccountSearch{AccountFilter: auth.AccountFilter{Q: "i"}, Page: 1, Limit: 20})
			require.NoError(t, err)
			var ids []uuid.UUID
			for _, row := range page.Items {
				ids = append(ids, row.ID)
			}
			require.Contains(t, ids, both)
			require.NotContains(t, ids, cici)
			found, err := svc.Account(t.Context(), sari, both)
			require.NoError(t, err)
			require.Equal(t, "HR · Manager", found.Role.Name)

			_, err = svc.Account(t.Context(), sari, cici)
			require.ErrorIs(t, err, auth.ErrAccountNotFound)
			name := "Lain"
			_, err = svc.ChangeAccount(t.Context(), sari, cici, auth.AccountChange{Name: &name, Version: 1})
			require.ErrorIs(t, err, auth.ErrAccountNotFound)
			_, err = svc.GiveAccountRole(t.Context(), sari, organization.CompanyRoleGrant{CompanyID: ptA, AccountID: cici, RoleID: manager}, 1)
			require.ErrorIs(t, err, auth.ErrAccountNotFound)
			err = svc.TakeAccountRole(t.Context(), sari, organization.CompanyRoleRemoval{CompanyID: ptA, AccountID: cici}, 1)
			require.ErrorIs(t, err, auth.ErrAccountNotFound)
			err = svc.TakeAccountRole(t.Context(), sari, organization.CompanyRoleRemoval{CompanyID: ptA, AccountID: both}, 1)
			denied(t, err, apierror.CodePermissionDenied)

			require.Equal(t, 1, versionOf(t, a, cici))
			require.Equal(t, []uuid.UUID{roleB}, heldIn(t, a, cici, ptB))
			require.Equal(t, []uuid.UUID{roleB}, heldIn(t, a, both, ptB))
		})
	}
}

// T09, D09: a page costs the same for 1 and 20 rows, in both modes and with a filter.
func TestTheStatementsOfThePeopleListDoNotGrowWithTheRows(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role, groupRole := a.NewCompanyRole(t, companyID), a.NewGroupRole(t)
	for range 20 {
		id := namedHolder(t, a, "Orang", companyID, role)
		holdGroup(t, a, id, groupRole)
	}
	svc, sari := peopleService(a.App), companyActor(t, a, companyID, permission.AccountRead)
	for name, list := range map[string]func(ctx context.Context, in auth.AccountSearch) (int, error){
		"Company mode": func(ctx context.Context, in auth.AccountSearch) (int, error) {
			page, err := svc.SearchAccounts(ctx, sari, in)
			return len(page.Items), err
		},
		"Group mode": func(ctx context.Context, in auth.AccountSearch) (int, error) {
			page, err := svc.SearchGroupAccounts(ctx, auth.GroupAccountSearch{AccountSearch: in})
			return len(page.Items), err
		},
		"Group mode with a Company": func(ctx context.Context, in auth.AccountSearch) (int, error) {
			page, err := svc.SearchGroupAccounts(ctx, auth.GroupAccountSearch{AccountSearch: in, CompanyID: &companyID})
			return len(page.Items), err
		},
	} {
		t.Run(name, func(t *testing.T) {
			count := func(rows int) int64 {
				return testkit.CountStatements(t.Context(), func(ctx context.Context) {
					found, err := list(ctx, auth.AccountSearch{AccountFilter: auth.AccountFilter{Q: "orang"}, Page: 1, Limit: rows})
					require.NoError(t, err)
					require.Equal(t, rows, found)
				})
			}
			require.Positive(t, count(1))
			require.Equal(t, count(1), count(20))
		})
	}
}

// ADR 0025: the detail of the Group costs a fixed number of statements per Company.
func TestTheStatementsOfAGroupPersonAreFixedPerCompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	svc, rina := peopleService(a.App), groupActor(t, a, permission.AccountSetupRead)
	count := func(companies int) int64 {
		id := a.NewAccount(t)
		for range companies {
			a.GiveCompanyRole(t, id, a.NewCompany(t))
		}
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			found, err := svc.GroupAccount(ctx, rina, id)
			require.NoError(t, err)
			require.Len(t, found.Roles, companies)
		})
	}

	one, two, ten := count(1), count(2), count(10)
	require.Positive(t, two-one)
	require.Equal(t, 8*(two-one), ten-two)
}

// T09, ADR 0025: a fixed number of statements per Company, for any number of people in it.
func TestTheStatementsOfTheSetupSummaryAreFixedPerCompany(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	svc := peopleService(a.App)
	made := 0
	add := func(companies, people int) {
		for range companies {
			companyID := a.NewCompany(t)
			role := a.NewCompanyRole(t, companyID, permission.AccountRead)
			for range people {
				namedHolder(t, a, "Orang", companyID, role)
				newLocation(t, a, companyID, uuid.NewV7().String()[20:], "active")
			}
			made++
		}
	}
	count := func() int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			found, err := svc.SetupSummary(ctx)
			require.NoError(t, err)
			require.Equal(t, made, found.ActiveCompanies)
			require.Empty(t, found.WithoutPeople)
			require.Empty(t, found.WithoutLocations)
		})
	}

	none := count()
	add(1, 1)
	one := count()
	add(1, 20)
	two := count()
	add(8, 2)

	require.Positive(t, one-none)
	require.Equal(t, one-none, two-one)
	require.Equal(t, 8*(one-none), count()-two)
}

// T09, D09: a report costs the same for 1 and 31 rows.
func TestTheStatementsOfAReportOfPeopleDoNotGrowWithTheRows(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID)
	settings, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(settings)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	companies := company.New(company.Deps{Pool: a.App})
	svc := auth.New(auth.Deps{
		Pool: a.App, Companies: companies, EmployeeFacts: employee.FactsOf,
		Organization: organization.New(organization.Deps{Pool: a.App, Companies: companies}),
		Reports:      report.NewMaker(a.App, ratelimit.New(cache, []byte(uuid.NewV7().String()))),
	})
	sari := companyActor(t, a, companyID, permission.AccountRead, permission.AccountExport)
	count := func(rows int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			table, err := auth.ReportAccounts(svc, ctx, sari, netip.MustParseAddr("203.0.113.1"), auth.ActionPeopleExported, auth.AccountReport{})
			require.NoError(t, err)
			require.Len(t, table.Rows, rows)
		})
	}

	one := count(1)
	for range 30 {
		namedHolder(t, a, "Budi", companyID, role)
	}
	require.Equal(t, one, count(31))
}
