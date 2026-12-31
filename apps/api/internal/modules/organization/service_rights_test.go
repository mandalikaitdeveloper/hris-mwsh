package organization_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const unknownKey permission.Key = "removed:write"

type work = func(ctx context.Context, tx pgx.Tx) error

// asAccount runs the work in the transaction that shows the rows of the Account.
func asAccount(t *testing.T, kit *testkit.DB, accountID uuid.UUID, fn work) {
	t.Helper()
	require.NoError(t, db.InAccount(t.Context(), kit.App, accountID, fn))
}

func giveSystemRole(t *testing.T, kit *testkit.DB, accountID uuid.UUID) {
	t.Helper()
	_, err := kit.Owner.Exec(t.Context(),
		`INSERT INTO account_group_roles (account_id, role_id) SELECT $1, id FROM group_roles WHERE is_system`, accountID)
	require.NoError(t, err)
}

func TestCompanyRightsAreThoseOfTheOwnJabatanInThatCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := organization.New(organization.Deps{})
	a, b, c := kit.NewCompany(t), kit.NewCompany(t), kit.NewCompany(t)
	accountID, colleague := kit.NewAccount(t), kit.NewAccount(t)
	kit.GiveCompanyRole(t, accountID, a, permission.AccountAccess, unknownKey, permission.AccountSetupAccess)
	kit.GiveCompanyRole(t, accountID, b)
	kit.GiveCompanyRole(t, colleague, c, permission.AccountAccess)

	asAccount(t, kit, accountID, func(ctx context.Context, tx pgx.Tx) error {
		for company, want := range map[uuid.UUID]organization.CompanyRights{
			a: {Held: true, Keys: []permission.Key{permission.AccountAccess}}, // no unknown key, no Group key
			b: {Held: true},                                                   // a Jabatan without keys is still a Jabatan
			c: {},                                                             // the Jabatan of a colleague is not mine
		} {
			found, err := svc.CompanyRights(ctx, tx, company, accountID)
			require.NoError(t, err)
			require.Equal(t, want.Held, found.Held)
			require.ElementsMatch(t, want.Keys, found.Keys)
		}
		with, err := svc.CompaniesWithRole(ctx, tx, accountID)
		require.NoError(t, err)
		require.ElementsMatch(t, []uuid.UUID{a, b}, with)
		right, err := svc.CompaniesWithRight(ctx, tx, accountID)
		require.NoError(t, err)
		require.Equal(t, []uuid.UUID{a}, right)
		return nil
	})

	// The policy of the Company shows the row of the colleague, so only the filter can leave it out.
	require.NoError(t, db.InCompany(t.Context(), kit.App, c, func(ctx context.Context, tx pgx.Tx) error {
		found, err := svc.CompanyRights(ctx, tx, c, accountID)
		require.False(t, found.Held)
		return err
	}))
	// The filter names the colleague, so only the policy can hide the row.
	asAccount(t, kit, accountID, func(ctx context.Context, tx pgx.Tx) error {
		found, err := svc.CompanyRights(ctx, tx, c, colleague)
		require.False(t, found.Held)
		return err
	})
}

// T10, T09: the rights of every Company with one statement. The filter and the policy each keep a colleague out.
func TestKeysPerCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := organization.New(organization.Deps{})
	accountID, colleague := kit.NewAccount(t), kit.NewAccount(t)
	want := map[uuid.UUID][]permission.Key{}
	for range 5 {
		companyID := kit.NewCompany(t)
		kit.GiveCompanyRole(t, accountID, companyID, permission.AccountWrite, permission.AccountRead)
		want[companyID] = []permission.Key{permission.AccountRead, permission.AccountWrite}
	}
	inactive := kit.NewCompany(t)
	kit.GiveCompanyRole(t, accountID, inactive, permission.AccountRead)
	want[inactive] = []permission.Key{permission.AccountRead}
	_, err := kit.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, inactive)
	require.NoError(t, err)
	kit.GiveCompanyRole(t, accountID, kit.NewCompany(t))
	kit.GiveCompanyRole(t, accountID, kit.NewCompany(t), unknownKey, permission.AccountSetupAccess)
	kit.GiveCompanyRole(t, colleague, kit.NewCompany(t), permission.AccountAccess)
	read := func(ctx context.Context, tx pgx.Tx, id uuid.UUID) map[uuid.UUID][]permission.Key {
		found, err := svc.KeysPerCompany(ctx, tx, id)
		require.NoError(t, err)
		return found
	}

	asAccount(t, kit, accountID, func(ctx context.Context, tx pgx.Tx) error {
		require.Equal(t, int64(1), testkit.CountStatements(ctx, func(ctx context.Context) {
			require.Equal(t, want, read(ctx, tx, accountID))
		}))
		require.Empty(t, read(ctx, tx, colleague), "the policy alone")
		return nil
	})
	// The owner passes the policies, so only the filter leaves the colleague out.
	require.NoError(t, db.InAccount(t.Context(), kit.Owner, accountID, func(ctx context.Context, tx pgx.Tx) error {
		require.Equal(t, want, read(ctx, tx, accountID))
		return nil
	}))
}

func TestGroupRightsAndTheSystemRole(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := organization.New(organization.Deps{})
	company := kit.NewCompany(t)
	system, ordinary, none := kit.NewAccount(t), kit.NewAccount(t), kit.NewAccount(t)
	giveSystemRole(t, kit, system)
	kit.GiveGroupRole(t, ordinary, permission.AccountSetupAccess, permission.AccountAccess, unknownKey)
	rights := func(accountID uuid.UUID) (found organization.GroupRights, keys []permission.Key, allowed bool) {
		asAccount(t, kit, accountID, func(ctx context.Context, tx pgx.Tx) (err error) {
			if found, err = svc.GroupRights(ctx, tx, accountID); err != nil {
				return err
			}
			keys, allowed, err = svc.KeysInCompany(ctx, tx, company, accountID)
			return err
		})
		return found, keys, allowed
	}

	found, keys, allowed := rights(system)
	require.Equal(t, organization.GroupRights{Held: true, System: true, Keys: permission.All(permission.Group)}, found)
	require.True(t, allowed)
	require.Equal(t, permission.All(permission.Company), keys)

	found, keys, allowed = rights(ordinary) // BR11: no Company through a Group role
	require.Equal(t, organization.GroupRights{Held: true, Keys: []permission.Key{permission.AccountSetupAccess}}, found)
	require.False(t, allowed)
	require.Empty(t, keys)

	found, _, allowed = rights(none)
	require.Equal(t, organization.GroupRights{}, organization.GroupRights{Held: found.Held, System: found.System})
	require.Empty(t, found.Keys)
	require.False(t, allowed)
}

// BR12: one known right of the matching scope is enough, and nothing else counts.
func TestHasAnyRight(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := organization.New(organization.Deps{})
	for name, test := range map[string]struct {
		give func(accountID uuid.UUID)
		want bool
	}{
		"nothing":                   {give: func(uuid.UUID) {}},
		"a Jabatan without keys":    {give: func(id uuid.UUID) { kit.GiveCompanyRole(t, id, kit.NewCompany(t)) }},
		"an unknown key":            {give: func(id uuid.UUID) { kit.GiveCompanyRole(t, id, kit.NewCompany(t), unknownKey) }},
		"a Group key in a Jabatan":  {give: func(id uuid.UUID) { kit.GiveCompanyRole(t, id, kit.NewCompany(t), permission.AccountSetupAccess) }},
		"a Group role without keys": {give: func(id uuid.UUID) { kit.GiveGroupRole(t, id) }},
		"a Company key":             {give: func(id uuid.UUID) { kit.GiveCompanyRole(t, id, kit.NewCompany(t), permission.AccountAccess) }, want: true},
		"a Group key":               {give: func(id uuid.UUID) { kit.GiveGroupRole(t, id, permission.AccountSetupAccess) }, want: true},
		"the system role":           {give: func(id uuid.UUID) { giveSystemRole(t, kit, id) }, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			accountID := kit.NewAccount(t)
			test.give(accountID)
			asAccount(t, kit, accountID, func(ctx context.Context, tx pgx.Tx) error {
				got, err := svc.HasAnyRight(ctx, tx, accountID)
				require.Equal(t, test.want, got)
				return err
			})
		})
	}
}

func TestTheFirstHolderOfTheSystemRole(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := organization.New(organization.Deps{})
	first, second := kit.NewAccount(t), kit.NewAccount(t)
	hold := func(accountID uuid.UUID) error {
		return db.InTx(t.Context(), kit.Owner, func(ctx context.Context, tx pgx.Tx) error {
			role, err := svc.LockSystemRole(ctx, tx)
			require.NoError(t, err)
			return svc.HoldSystemRoleFirst(ctx, tx, accountID, role.ID)
		})
	}

	require.NoError(t, hold(first))
	require.ErrorIs(t, hold(second), organization.ErrSystemRoleTaken)

	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		role, err := svc.LockSystemRole(ctx, tx)
		require.NoError(t, err)
		require.NotNil(t, role.FirstHeldAt)
		holders, err := svc.SystemRoleHolders(ctx, tx)
		require.Equal(t, []uuid.UUID{first}, holders)
		return err
	}))
	// The application may not do it, also not for a role that nobody held (AB5).
	fresh := testkit.NewDB(t)
	require.Error(t, db.InTx(t.Context(), fresh.App, func(ctx context.Context, tx pgx.Tx) error {
		role, err := svc.LockSystemRole(ctx, tx)
		require.NoError(t, err)
		return svc.HoldSystemRoleFirst(ctx, tx, uuid.NewV7(), role.ID)
	}))
}
