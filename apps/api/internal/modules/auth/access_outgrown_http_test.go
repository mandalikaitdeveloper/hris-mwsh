package auth_test

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/testkit"
)

// requireOutgrown proves that the link ended because of a gained right: one void by the system and the old password.
func requireOutgrown(t *testing.T, a *testkit.App, accountID uuid.UUID, hash string) {
	t.Helper()
	require.Equal(t, hash, passwordHashOf(t, a, accountID))
	require.Zero(t, openLinks(t, a, accountID))
	require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links WHERE account_id = $1 AND used_at IS NOT NULL`, accountID))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN access_links k ON k.id = l.entity_id
		WHERE l.action = 'auth.link_voided' AND k.account_id = $1 AND l.account_id IS NULL AND l.session_id IS NULL
			AND l.details = jsonb_build_object('account_id', k.account_id, 'reason', 'right_gained')`, accountID))
}

func requireDead(t *testing.T, res testkit.Response) string {
	t.Helper()
	body := testkit.RequireError(t, res, http.StatusNotFound, apierror.CodeNotFound)
	require.Empty(t, body.Details)
	return body.Message
}

// AB8 of organization, S14: a link gives the rights of its issue. One more right ends it, a lost one does not.
func TestAB8ALinkEndsWhenThePersonGainsARight(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	system := caller{session: a.System(t)}
	unknown := requireDead(t, redeem(t, a, "tidak-dikenal", newPassword))
	jabatan := func(companyID uuid.UUID, keys ...permission.Key) func(*testing.T, uuid.UUID) {
		return func(t *testing.T, id uuid.UUID) { a.GiveCompanyRole(t, id, companyID, keys...) }
	}
	groupRole := func(keys ...permission.Key) func(*testing.T, uuid.UUID) {
		return func(t *testing.T, id uuid.UUID) { a.GiveGroupRole(t, id, keys...) }
	}
	// addKey adds a right to the Jabatan that the person holds already.
	addKey := func(key permission.Key) func(*testing.T, uuid.UUID) {
		return func(t *testing.T, id uuid.UUID) {
			run(t, a.DB, `INSERT INTO company_role_keys (company_id, role_id, key)
				SELECT company_id, role_id, $2 FROM account_company_roles WHERE account_id = $1`, id, key)
		}
	}
	giveSystem := func(t *testing.T, id uuid.UUID) { giveSystemRole(t, a, id) }
	loseAll := func(t *testing.T, id uuid.UUID) {
		run(t, a.DB, `DELETE FROM account_company_roles WHERE account_id = $1`, id)
		run(t, a.DB, `DELETE FROM account_group_roles WHERE account_id = $1`, id)
	}
	nothing := func(*testing.T, uuid.UUID) {}
	client := 0

	for name, test := range map[string]struct {
		before, after func(t *testing.T, id uuid.UUID)
		ends          bool
	}{
		"a Jabatan with a right":               {nothing, jabatan(ptA, permission.AccountRead), true},
		"a Group role with a right":            {nothing, groupRole(permission.AccountSetupRead), true},
		"the system role":                      {nothing, giveSystem, true},
		"a right for a Jabatan without one":    {jabatan(ptA), addKey(permission.AccountRead), true},
		"a second right for the held Jabatan":  {jabatan(ptA, permission.AccountRead), addKey(permission.AccountWrite), true},
		"the same right in a second Company":   {jabatan(ptA, permission.AccountRead), jabatan(ptB, permission.AccountRead), true},
		"a Group role for a holder of a right": {jabatan(ptA, permission.AccountRead), groupRole(permission.AccountSetupRead), true},
		"the system role for a Group holder":   {groupRole(permission.AccountSetupRead), giveSystemInstead(a), true},
		"another right in place of the old one": {jabatan(ptA, permission.AccountRead), func(t *testing.T, id uuid.UUID) {
			loseAll(t, id)
			a.GiveCompanyRole(t, id, ptA, permission.AccountWrite)
		}, true},
		"a right in an inactive Company": {nothing, func(t *testing.T, id uuid.UUID) {
			companyID := a.NewCompany(t)
			a.GiveCompanyRole(t, id, companyID, permission.AccountRead)
			closeCompany(t, a, companyID)
		}, true},

		"no change with rights in both": {func(t *testing.T, id uuid.UUID) {
			a.GiveCompanyRole(t, id, ptA, permission.AccountRead, permission.AccountWrite)
			a.GiveCompanyRole(t, id, ptB, permission.AccountRead)
			a.GiveGroupRole(t, id, permission.AccountSetupRead)
		}, nothing, false},
		"a Jabatan and a Group role without a right": {nothing, func(t *testing.T, id uuid.UUID) { a.GiveCompanyRole(t, id, ptA); a.GiveGroupRole(t, id) }, false},
		"a key that the registry does not know":      {jabatan(ptA), addKey("gone:read"), false},
		"every right lost": {func(t *testing.T, id uuid.UUID) {
			a.GiveCompanyRole(t, id, ptA, permission.AccountRead)
			a.GiveGroupRole(t, id, permission.AccountSetupRead)
		}, loseAll, false},
		"a Jabatan for a holder of the system role": {giveSystem, jabatan(ptA, permission.AccountRead), false},
	} {
		t.Run(name, func(t *testing.T) {
			client++ // each case has its own limit of redeems
			redeem := func(token, password string) testkit.Response {
				return a.Do(t, testkit.Request{
					Method: http.MethodPost, Path: redeemPath, Header: from("192.0.2." + strconv.Itoa(client)), Body: redeemBody(token, password),
				})
			}
			id := a.NewAccount(t)
			test.before(t, id)
			link := requireIssued(t, system.issue(t, a, id))
			require.NotNil(t, requireState(t, system.state(t, a, id)).LinkPurpose)
			hash := passwordHashOf(t, a, id)

			test.after(t, id)

			state := requireState(t, system.state(t, a, id))
			if !test.ends {
				require.Equal(t, "activate", *state.LinkPurpose)
				require.NotNil(t, state.LinkExpiresAt)
				requireDone(t, redeem(link.Token, newPassword))
				return
			}
			require.Nil(t, state.LinkPurpose)
			require.Nil(t, state.LinkExpiresAt)
			require.Equal(t, 1, openLinks(t, a, id), "a read changes nothing")
			// The policy of the password is told only to the holder of a live link.
			for _, password := range []string{"pendek", newPassword, newPassword} {
				require.Equal(t, unknown, requireDead(t, redeem(link.Token, password)))
				requireOutgrown(t, a, id, hash)
			}
			requireDone(t, redeem(requireIssued(t, system.issue(t, a, id)).Token, newPassword))
		})
	}
}

// giveSystemInstead replaces the Group role of the Account.
func giveSystemInstead(a *testkit.App) func(*testing.T, uuid.UUID) {
	return func(t *testing.T, id uuid.UUID) {
		run(t, a.DB, `DELETE FROM account_group_roles WHERE account_id = $1`, id)
		giveSystemRole(t, a, id)
	}
}

// AB8 through the operations: the helper with the link right alone keeps the link, and the person then gets a right.
func TestAB8AKeptLinkOpensNothingAfterAGive(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	strong := a.NewCompanyRole(t, companyID, permission.AccountRead)
	helper, giver := groupHR(t, a), peopleGroup(t, a, permission.OrganizationSetupGrant)
	id := a.NewAccount(t)
	kept := requireIssued(t, helper.issue(t, a, id))

	body := fields{"role_id": strong, "version": 1, "reason": "first_setup"}
	decoded[changedRole](t, giver.give(t, a, id, companyID, body), http.StatusOK)

	hr := companyHR(t, a, companyID, permission.AccountRead)
	require.Nil(t, requireState(t, hr.state(t, a, id)).LinkPurpose, "the Company mode")
	require.Nil(t, requireState(t, helper.state(t, a, id)).LinkPurpose, "the Group mode")
	requireDead(t, redeem(t, a, kept.Token, newPassword))
	requireOutgrown(t, a, id, "")
}

// BR16, AB8: the link of an add is issued after the roles, so the roles of the add do not end it. A later one does.
func TestTheLinkOfAnAddHoldsTheRolesOfTheAdd(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	ptA, ptB := a.NewCompany(t), a.NewCompany(t)
	roleA := a.NewCompanyRole(t, ptA, permission.AccountRead)
	roleB := a.NewCompanyRole(t, ptB, permission.AccountRead, permission.AccountWrite)
	groupRole := a.NewGroupRole(t, permission.AccountSetupRead)
	rina, sari := peopleGroup(t, a, permission.OrganizationSetupGrant), peopleHR(t, a, ptA)

	for name, test := range map[string]struct {
		who      caller
		body     fields
		snapshot fields
	}{
		"Group mode": {rina, fields{
			"roles":         []fields{{"company_id": ptA, "role_id": roleA}, {"company_id": ptB, "role_id": roleB}},
			"group_role_id": groupRole, "reason": "first_setup",
		}, fields{
			"group": []string{"account_setup:read"},
			"companies": fields{
				ptA.String(): []string{"account:read"}, ptB.String(): []string{"account:read", "account:write"},
			},
		}},
		"Company mode": {sari, fields{"role_id": roleA}, fields{"companies": fields{ptA.String(): []string{"account:read"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			test.body["name"] = "Budi Santoso"
			first := decoded[addedPerson](t, test.who.add(t, a, test.body), http.StatusCreated)
			second := decoded[addedPerson](t, test.who.add(t, a, test.body), http.StatusCreated)

			// S28: ids and keys only.
			require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM access_links WHERE account_id = $1 AND rights = $2`, first.Account.ID, test.snapshot))
			requireDone(t, redeem(t, a, first.Link.Token, newPassword))

			a.GiveCompanyRole(t, second.Account.ID, a.NewCompany(t), permission.AccountRead)
			requireDead(t, redeem(t, a, second.Link.Token, newPassword))
			requireOutgrown(t, a, second.Account.ID, "")
		})
	}
}

func giveIn(ctx context.Context, companyID, accountID, roleID uuid.UUID) func(tx pgx.Tx) error {
	return func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`,
			companyID, accountID, roleID)
		return err
	}
}

// L001, D14: the right arrives after the first check of the redeem and before its lock.
func TestARedeemThatWaitedReadsTheRightsAgain(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)
	hash := passwordHashOf(t, a, p.accountID)
	role := a.NewCompanyRole(t, p.companyID, permission.AccountRead)

	res := answerAfter(t, a, `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, p.accountID,
		giveIn(t.Context(), p.companyID, p.accountID, role), func() testkit.Response { return redeem(t, a, token, newPassword) })

	requireDead(t, res)
	requireOutgrown(t, a, p.accountID, hash)
}

// AB8, T07: ten redeems of the old link run while a Jabatan with a right is given. A redeem that ran before the give
// was legal: the person had no right yet. A redeem that ran after it changes nothing. The ids of the audit entries are
// made under the lock of the Account and rise with the time, so they show which one ran first.
func TestTenRedeemsWhileARightIsGivenNeverSetThePasswordAfterIt(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID, permission.AccountRead)
	giver, helper := peopleGroup(t, a, permission.OrganizationSetupGrant), groupHR(t, a)

	for round := range 6 {
		id := a.NewAccount(t)
		token := requireIssued(t, helper.issue(t, a, id)).Token
		give := func() int {
			return giver.give(t, a, id, companyID, fields{"role_id": role, "version": 1, "reason": "first_setup"}).Status
		}
		// The hash of a password takes long, so a give that starts with the redeems runs first. In each second round it
		// waits for the first answer, so a redeem runs before it.
		redeemFirst := round%2 == 1
		answered := make(chan struct{})
		var once sync.Once
		address := "192.0.2." + strconv.Itoa(round+1) // each round has its own limit of redeems

		statuses := statusesOf(11, func(i int) int {
			if i == 5 {
				if redeemFirst {
					<-answered
				}
				return give()
			}
			defer once.Do(func() { close(answered) })
			return redeemFrom(t, a, address, token).Status
		})

		require.Equal(t, 1, statuses[http.StatusOK], "the give")
		require.Equal(t, []uuid.UUID{role}, heldIn(t, a, id, companyID))
		require.Zero(t, openLinks(t, a, id))
		if !redeemFirst && statuses[http.StatusNoContent] == 0 {
			require.Equal(t, 10, statuses[http.StatusNotFound])
			requireOutgrown(t, a, id, "")
			continue
		}
		require.Equal(t, 1, statuses[http.StatusNoContent])
		require.Equal(t, 9, statuses[http.StatusNotFound])
		require.Equal(t, 1, a.Count(t, `
			SELECT count(*) FROM audit_logs used, audit_logs given
			WHERE used.action = 'auth.link_redeemed' AND used.account_id = $1
				AND given.action = 'organization.role_given' AND given.details->>'account_id' = used.account_id::text
				AND used.id < given.id`, id), "the password came before the right")
	}
}

// AB8, T07: the give holds the Account, so each of the ten redeems runs after it. One of them writes the void.
func TestTenRedeemsThatWaitForAGiveAllFindADeadLink(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)
	hash := passwordHashOf(t, a, p.accountID)
	role := a.NewCompanyRole(t, p.companyID, permission.AccountRead)
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`, p.accountID)
	require.NoError(t, err)
	require.NoError(t, giveIn(t.Context(), p.companyID, p.accountID, role)(holder))

	answers := make(chan testkit.Response, 10)
	for range 10 {
		go func() { answers <- redeem(t, a, token, newPassword) }()
	}
	a.WaitForLockWaiters(t, 2)
	require.NoError(t, holder.Commit(t.Context()))

	for range 10 {
		requireDead(t, <-answers)
	}
	requireOutgrown(t, a, p.accountID, hash)
}

// T09: a redeem, a dead redeem, and the read of the access cost the same for rights in 1 and in 20 Companies.
func TestTheStatementsOfALinkDoNotGrowWithTheCompanies(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	options, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(options)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	companies := company.New(company.Deps{Pool: a.App})
	svc := auth.New(auth.Deps{
		Pool: a.App, Companies: companies, EmployeeFacts: employee.FactsOf, Limiter: ratelimit.New(cache, key),
		Organization: organization.New(organization.Deps{Pool: a.App, Companies: companies}),
	})
	system, reader := caller{session: a.System(t)}, groupActor(t, a, permission.AccountSetupRead)

	type costs struct{ state, redeemed, dead int64 }
	measure := func(companies int) (found costs) {
		id := a.NewAccount(t)
		for range companies {
			a.GiveCompanyRole(t, id, a.NewCompany(t), permission.AccountRead)
		}
		open := func() auth.RedeemLinkInput {
			token := requireIssued(t, system.issue(t, a, id)).Token
			return auth.RedeemLinkInput{Token: auth.Secret(token), Password: auth.Secret(newPassword)}
		}
		in := open()
		found.state = testkit.CountStatements(t.Context(), func(ctx context.Context) {
			state, err := svc.AccessState(ctx, reader, id)
			require.NoError(t, err)
			require.NotNil(t, state.LinkPurpose)
		})
		found.redeemed = testkit.CountStatements(t.Context(), func(ctx context.Context) {
			require.NoError(t, svc.RedeemAccessLink(ctx, in, netip.MustParseAddr("192.0.2.1")))
		})
		in = open()
		run(t, a.DB, `INSERT INTO company_role_keys (company_id, role_id, key)
			SELECT company_id, role_id, 'account:write' FROM account_company_roles WHERE account_id = $1`, id)
		found.dead = testkit.CountStatements(t.Context(), func(ctx context.Context) {
			require.ErrorIs(t, svc.RedeemAccessLink(ctx, in, netip.MustParseAddr("192.0.2.1")), auth.ErrLinkDead)
		})
		return found
	}

	one := measure(1)
	require.Positive(t, one.state)
	require.Positive(t, one.redeemed)
	require.Positive(t, one.dead)
	require.Equal(t, one, measure(20))
}
