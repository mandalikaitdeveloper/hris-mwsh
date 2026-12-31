package auth_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/testkit"
)

func bootstrap(t *testing.T, kit *testkit.DB, name, email string) (auth.FirstHolder, error) {
	t.Helper()
	return auth.New(auth.Deps{Organization: organization.New(organization.Deps{})}).GiveFirstSystemRole(t.Context(), kit.Owner, name, email)
}

func systemHolders(t *testing.T, kit *testkit.DB) int {
	t.Helper()
	return kit.Count(t, `SELECT count(*) FROM account_group_roles g JOIN group_roles r ON r.id = g.role_id WHERE r.is_system`)
}

// bootstrapRows counts what one run writes, so a refused run can prove that it wrote nothing.
func bootstrapRows(t *testing.T, kit *testkit.DB) [4]int {
	t.Helper()
	return [4]int{
		kit.Count(t, `SELECT count(*) FROM accounts`), systemHolders(t, kit),
		kit.Count(t, `SELECT count(*) FROM access_links`), kit.Count(t, `SELECT count(*) FROM audit_logs`),
	}
}

// AC41, BR29: one Account without a password holds the role, with one activation link of 24 hours.
func TestTheFirstHolderGetsAnAccountTheRoleAndAnActivationLink(t *testing.T) {
	kit := testkit.NewDB(t)

	holder, err := bootstrap(t, kit, "  Rudi Hartono ", " Rudi@Contoh.ID ")

	require.NoError(t, err)
	require.Equal(t, "ruh", holder.Username)
	require.NotEmpty(t, holder.Token)
	require.Equal(t, [4]int{1, 1, 1, 2}, bootstrapRows(t, kit))
	require.Equal(t, 1, kit.Count(t, `
		SELECT count(*) FROM accounts a
		JOIN account_group_roles g ON g.account_id = a.id
		JOIN group_roles r ON r.id = g.role_id AND r.is_system AND r.first_held_at IS NOT NULL
		JOIN access_links l ON l.account_id = a.id AND l.purpose = 'activate'
			AND l.expires_at - l.created_at = interval '24 hours'
		WHERE a.username = 'ruh' AND a.email = 'rudi@contoh.id' AND a.display_name = 'Rudi Hartono'
			AND a.password_hash IS NULL AND a.status = 'active'`))
	// Both entries come from the system: no Account and no session acted.
	require.Equal(t, 1, kit.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN accounts a ON a.id = l.entity_id
		WHERE l.action = 'auth.system_role_given' AND l.account_id IS NULL AND l.session_id IS NULL AND l.company_id IS NULL`))
	require.Equal(t, 1, kit.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN access_links k ON k.id = l.entity_id
		WHERE l.action = 'auth.link_issued' AND l.account_id IS NULL AND l.details->>'account_id' = k.account_id::text`))
}

func TestTheFirstHolderNeedsNoEmail(t *testing.T) {
	kit := testkit.NewDB(t)

	_, err := bootstrap(t, kit, "Rudi Hartono", "")

	require.NoError(t, err)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM accounts WHERE email IS NULL`))
}

// BR21: a name without letters still gets a username of three letters.
func TestANameWithoutLettersGetsAFreeUsername(t *testing.T) {
	kit := testkit.NewDB(t)

	holder, err := bootstrap(t, kit, "123", "")

	require.NoError(t, err)
	require.Regexp(t, `^[a-z]{3}$`, holder.Username)
}

// BR21: the username of another Account is not given twice.
func TestTheFirstHolderGetsAUsernameThatNobodyHas(t *testing.T) {
	kit := testkit.NewDB(t)
	newAccount(t, kit, "ruh")

	holder, err := bootstrap(t, kit, "Rudi Hartono", "")

	require.NoError(t, err)
	require.NotEqual(t, "ruh", holder.Username)
}

func TestABadNameOrEmailWritesNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	long := make([]byte, 201)
	for i := range long {
		long[i] = 'a'
	}

	for name, in := range map[string]struct {
		name, email string
		want        error
	}{
		"empty name":      {name: "  ", want: auth.ErrBadHolderName},
		"long name":       {name: string(long), want: auth.ErrBadHolderName},
		"no at sign":      {name: "Rudi", email: "rudi", want: auth.ErrBadHolderEmail},
		"two addresses":   {name: "Rudi", email: "a@contoh.id, b@contoh.id", want: auth.ErrBadHolderEmail},
		"a shown name":    {name: "Rudi", email: "Rudi <rudi@contoh.id>", want: auth.ErrBadHolderEmail},
		"too long e-mail": {name: "Rudi", email: string(long) + "@" + string(long[:60]) + ".id", want: auth.ErrBadHolderEmail},
	} {
		_, err := bootstrap(t, kit, in.name, in.email)
		require.ErrorIs(t, err, in.want, name)
	}

	require.Equal(t, [4]int{}, bootstrapRows(t, kit))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM group_roles WHERE is_system AND first_held_at IS NULL`))
}

// AC41: two runs at the same time give one holder. The row lock is held until both wait, so they overlap.
func TestTwoRunsAtTheSameTimeGiveOneHolder(t *testing.T) {
	kit := testkit.NewDB(t)
	lock, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	// A failed wait must give the connection back, or the close of the pool waits forever.
	t.Cleanup(func() { _ = lock.Rollback(context.Background()) }) // after the commit below this does nothing
	_, err = lock.Exec(t.Context(), `SELECT id FROM group_roles WHERE is_system FOR NO KEY UPDATE`)
	require.NoError(t, err)

	errs := make([]error, 2)
	var group sync.WaitGroup
	for i := range errs {
		group.Go(func() { _, errs[i] = bootstrap(t, kit, "Rudi Hartono", "") })
	}
	kit.WaitForLockWaiters(t, 2)
	require.NoError(t, lock.Rollback(t.Context()))
	group.Wait()

	if errs[0] != nil {
		errs[0], errs[1] = errs[1], errs[0]
	}
	require.NoError(t, errs[0])
	require.ErrorIs(t, errs[1], auth.ErrSystemRoleTaken)
	require.Equal(t, [4]int{1, 1, 1, 2}, bootstrapRows(t, kit))
}

// AC41: a later loss of every holder is no way in.
func TestARunAfterTheLastHolderIsGoneChangesNothing(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := bootstrap(t, kit, "Rudi Hartono", "")
	require.NoError(t, err)
	run(t, kit, `DELETE FROM account_group_roles`)
	before := bootstrapRows(t, kit)

	_, err = bootstrap(t, kit, "Sari Dewi", "")

	require.ErrorIs(t, err, auth.ErrSystemRoleTaken)
	require.Equal(t, before, bootstrapRows(t, kit))
}

// The role of the API may not give the system role, also when a program calls the method with its pool.
func TestTheRoleOfTheAPICannotBootstrap(t *testing.T) {
	kit := testkit.NewDB(t)

	_, err := auth.New(auth.Deps{Organization: organization.New(organization.Deps{})}).GiveFirstSystemRole(t.Context(), kit.App, "Rudi Hartono", "")

	require.ErrorContains(t, err, "permission denied")
	require.Equal(t, [4]int{}, bootstrapRows(t, kit))
}

// The printed token really activates the Account: the person sets a password and the HR sign-in asks for the setup
// of the second factor.
func TestTheTokenOfTheFirstHolderActivatesTheAccount(t *testing.T) {
	a := testkit.NewApp(t)
	holder, err := bootstrap(t, a.DB, "Rudi Hartono", "")
	require.NoError(t, err)

	requireDone(t, redeem(t, a, holder.Token, goodPassword))

	res := post(t, a, hrSignInPath, signInBody(holder.Username, goodPassword))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Equal(t, "setup", testkit.JSON[hrStep](t, res).Next)
}
