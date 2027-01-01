package auth_test

import (
	"context"
	"net/http"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// AB7 of organization, S14: a link gives the rights of its person, so the link right alone does not open a person with a
// right in some Company. The other changes need no second right.
func TestAB7ALinkForAPersonWithCompanyRightsNeedsTheRightToGive(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	helper := groupHR(t, a, permission.AccountSetupResetFactor)
	giver := groupHR(t, a, permission.OrganizationSetupGrant)
	system := caller{session: a.System(t)}

	for name, test := range map[string]struct {
		prepare func(t *testing.T, id uuid.UUID)
		refused bool
	}{
		"a right in one of two Companies": {func(t *testing.T, id uuid.UUID) {
			a.GiveCompanyRole(t, id, a.NewCompany(t))
			a.GiveCompanyRole(t, id, a.NewCompany(t), permission.AccountRead)
		}, true},
		// The right works again after the activation, and a password lasts.
		"a right in an inactive Company": {func(t *testing.T, id uuid.UUID) {
			companyID := a.NewCompany(t)
			a.GiveCompanyRole(t, id, companyID, permission.AccountRead)
			closeCompany(t, a, companyID)
		}, true},
		"a Jabatan without a right": {func(t *testing.T, id uuid.UUID) { a.GiveCompanyRole(t, id, a.NewCompany(t)) }, false},
		"a Group role within the own keys": {func(t *testing.T, id uuid.UUID) {
			a.GiveGroupRole(t, id, permission.AccountSetupAccess)
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			id := a.NewAccount(t)
			test.prepare(t, id)
			if !test.refused {
				requireIssued(t, helper.issue(t, a, id))
				return
			}
			testkit.RequireError(t, helper.issue(t, a, id), http.StatusForbidden, apierror.CodePermissionDenied)
			require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links WHERE account_id = $1`, id))

			requireIssued(t, system.issue(t, a, id))
			link := requireIssued(t, giver.issue(t, a, id))
			// A refused issue leaves the open link of somebody else as it is.
			testkit.RequireError(t, helper.issue(t, a, id), http.StatusForbidden, apierror.CodePermissionDenied)
			requireDone(t, redeem(t, a, link.Token, newPassword))

			requireIssued(t, giver.issue(t, a, id))
			requireDone(t, helper.void(t, a, id))
			requireDone(t, helper.end(t, a, id))
			requireDone(t, helper.reset(t, a, id))
		})
	}
}

// answerAfter holds the row of the lock query, waits until the call waits for it, runs the change, and commits.
func answerAfter(
	t *testing.T, a *testkit.App, lock string, id uuid.UUID, change func(tx pgx.Tx) error, call func() testkit.Response,
) testkit.Response {
	t.Helper()
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), lock, id)
	require.NoError(t, err)
	answer := make(chan testkit.Response, 1)
	go func() { answer <- call() }()
	a.WaitForLockWaiters(t, 1)
	require.NoError(t, change(holder))
	require.NoError(t, holder.Commit(t.Context()))
	return <-answer
}

// loseGrant takes the right to give Company rights from the Group role of the Account.
func loseGrant(ctx context.Context, accountID uuid.UUID) func(tx pgx.Tx) error {
	return func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM group_role_keys WHERE key = $2
			AND role_id = (SELECT role_id FROM account_group_roles WHERE account_id = $1)`, accountID, permission.OrganizationSetupGrant)
		return err
	}
}

// L001, D14: an issue that waited for the Account reads the rights of the person and of the actor again.
func TestALinkThatWaitedReadsBothRightsAgain(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	role := a.NewCompanyRole(t, companyID, permission.AccountRead)
	const lock = `SELECT 1 FROM accounts WHERE id = $1 FOR UPDATE`

	t.Run("the person gets a right", func(t *testing.T) {
		helper, id := groupHR(t, a), a.NewAccount(t)
		res := answerAfter(t, a, lock, id, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(),
				`INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES ($1, $2, $3)`, companyID, id, role)
			return err
		}, func() testkit.Response { return helper.issue(t, a, id) })

		testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
		require.Zero(t, openLinks(t, a, id))
	})
	t.Run("the actor loses the right to give", func(t *testing.T) {
		giver, id := groupHR(t, a, permission.OrganizationSetupGrant), a.NewAccount(t)
		hold(t, a, id, companyID, role)
		res := answerAfter(t, a, lock, id, loseGrant(t.Context(), giver.session.AccountID),
			func() testkit.Response { return giver.issue(t, a, id) })

		testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
		require.Zero(t, openLinks(t, a, id))
	})
}

// BR16, BR18, AB7: the activation link of a new person follows the rule of a later link.
func TestTheActivationLinkOfAnAddFollowsTheRuleOfALink(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	plain, strong := a.NewCompanyRole(t, companyID), a.NewCompanyRole(t, companyID, permission.AccountRead)
	body := func(role uuid.UUID) fields {
		return fields{"name": "Budi", "roles": []fields{{"company_id": companyID, "role_id": role}}, "reason": "first_setup"}
	}
	helper := peopleGroup(t, a, permission.AccountSetupAccess)
	giver := peopleGroup(t, a, permission.AccountSetupAccess, permission.OrganizationSetupGrant)
	accounts := accountsOf(t, a)
	refused := func(t *testing.T, res testkit.Response) {
		t.Helper()
		testkit.RequireError(t, res, http.StatusForbidden, apierror.CodePermissionDenied)
		require.Equal(t, accounts, accountsOf(t, a))
		require.Zero(t, a.Count(t, `SELECT count(*) FROM access_links`))
	}

	refused(t, helper.add(t, a, body(strong)))
	loser := peopleGroup(t, a, permission.OrganizationSetupGrant)
	accounts = accountsOf(t, a)
	refused(t, answerAfter(t, a, `SELECT 1 FROM group_roles WHERE is_system AND id <> $1 FOR UPDATE`, uuid.Nil(),
		loseGrant(t.Context(), loser.session.AccountID), func() testkit.Response { return loser.add(t, a, body(strong)) }))

	for name, test := range map[string]struct {
		who    caller
		role   uuid.UUID
		status int
	}{
		"a Jabatan without a right": {helper, plain, http.StatusCreated},
		"a Jabatan with a right":    {giver, strong, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			added := decoded[addedPerson](t, test.who.add(t, a, body(test.role)), http.StatusCreated)
			require.NotEmpty(t, added.Link.Token)
			require.Equal(t, test.status, helper.issue(t, a, added.Account.ID).Status)
			require.Equal(t, 1, openLinks(t, a, added.Account.ID))
			requireIssued(t, giver.issue(t, a, added.Account.ID))
		})
	}
}
