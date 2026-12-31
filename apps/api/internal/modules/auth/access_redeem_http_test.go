package auth_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

const newPassword = "sandi baru yang panjang 1"

// linkFor issues a link for a new person through the API.
func linkFor(t *testing.T, a *testkit.App) (person, string) {
	t.Helper()
	p := newPerson(t, a)
	return p, requireIssued(t, companyHR(t, a, p.companyID).issue(t, a, p.accountID)).Token
}

// AC20, BR14: the new password holds, every session ends, and nobody is signed in.
func TestARedeemedLinkSetsThePasswordAndEndsEverySession(t *testing.T) {
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)
	sessionsAndDevice(t, a, p.accountID)

	requireDone(t, redeem(t, a, token, newPassword))

	require.Zero(t, liveSessions(t, a, p.accountID))
	require.Zero(t, devicesOf(t, a, p.accountID))
	require.Zero(t, challengesOf(t, a, p.accountID))
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs l JOIN access_links k ON k.id = l.entity_id
		WHERE l.action = 'auth.link_redeemed' AND l.account_id = $1 AND l.details = '{"sessions": 2, "devices": 1}'`, p.accountID))
	requireRefused(t, signIn(t, a, p.username, goodPassword))
	requireSignedIn(t, signIn(t, a, p.username, newPassword))
}

func TestAnAccountWithoutAPasswordIsActivated(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	run(t, a.DB, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, p.accountID)
	token := requireIssued(t, companyHR(t, a, p.companyID).issue(t, a, p.accountID)).Token

	requireDone(t, redeem(t, a, token, newPassword))

	requireSignedIn(t, signIn(t, a, p.username, newPassword))
}

// AC18, BR12: the end of a link is a hard end.
func TestALinkWorksUntilItsEndOnly(t *testing.T) {
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)

	expireLink(t, a, p.accountID, "-1 minute")
	testkit.RequireError(t, redeem(t, a, token, newPassword), http.StatusNotFound, apierror.CodeNotFound)
	expireLink(t, a, p.accountID, "1 minute")
	requireDone(t, redeem(t, a, token, newPassword))
}

// An unknown, used, voided, or expired link and a closed Account give one answer.
func TestEveryDeadLinkHasTheSameAnswer(t *testing.T) {
	a := testkit.NewApp(t)
	used, usedToken := linkFor(t, a)
	requireDone(t, redeem(t, a, usedToken, newPassword))
	voided, voidedToken := linkFor(t, a)
	run(t, a.DB, `UPDATE access_links SET voided_at = now() WHERE account_id = $1`, voided.accountID)
	expired, expiredToken := linkFor(t, a)
	expireLink(t, a, expired.accountID, "-1 minute")
	closed, closedToken := linkFor(t, a)
	closeAccount(t, a, closed.accountID)
	hash := passwordHashOf(t, a, used.accountID)

	var messages []string
	for _, token := range []string{"tidak-dikenal", usedToken, voidedToken, expiredToken, closedToken} {
		// The policy of the password is told only to the holder of a live link.
		for _, password := range []string{"pendek", "sandi lain yang panjang 2"} {
			body := testkit.RequireError(t, redeem(t, a, token, password), http.StatusNotFound, apierror.CodeNotFound)
			require.Empty(t, body.Details)
			messages = append(messages, body.Message)
		}
	}
	require.Len(t, uniq(messages), 1)
	require.Equal(t, hash, passwordHashOf(t, a, used.accountID))
}

func passwordHashOf(t *testing.T, a *testkit.App, accountID uuid.UUID) (hash string) {
	t.Helper()
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT coalesce(password_hash, '') FROM accounts WHERE id = $1`, accountID).Scan(&hash))
	return hash
}

func uniq(values []string) map[string]bool {
	set := map[string]bool{}
	for _, value := range values {
		set[value] = true
	}
	return set
}

// BR16: the shortest length follows the second factor, and a refused password leaves the link usable.
func TestARefusedPasswordLeavesTheLinkUsable(t *testing.T) {
	a := testkit.NewApp(t)
	for name, test := range map[string]struct {
		factor           bool
		password, reason string
		accepted         string
	}{
		"14 without a factor": {password: strings.Repeat("k", 14), reason: "too_short", accepted: strings.Repeat("k", 15)},
		"common":              {password: "passwordpassword", reason: "too_common", accepted: newPassword},
		"too long":            {password: strings.Repeat("k", 129), reason: "too_long", accepted: newPassword},
		"7 with a factor":     {factor: true, password: "k9 lm2q", reason: "too_short", accepted: "k9 lm2qz"},
		"unconfirmed is none": {password: "k9 lm2qz", reason: "too_short", accepted: newPassword},
	} {
		t.Run(name, func(t *testing.T) {
			p, token := linkFor(t, a)
			if test.factor || name == "unconfirmed is none" {
				run(t, a.DB, `INSERT INTO second_factors (account_id, secret, confirmed_at) VALUES ($1, '\x01', CASE WHEN $2 THEN now() END)`,
					p.accountID, test.factor)
			}

			body := testkit.RequireError(t, redeem(t, a, token, test.password), http.StatusUnprocessableEntity, apierror.CodeValidationFailed)

			require.Len(t, body.Details, 1)
			require.Equal(t, "password", body.Details[0].Path)
			require.Equal(t, test.reason, body.Details[0].Code)
			requireDone(t, redeem(t, a, token, test.accepted))
		})
	}
}

// AB3, D12, D14: of 20 parallel redeems one wins.
func TestTwentyParallelRedeemsHaveOneWinner(t *testing.T) {
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)

	statuses := parallelWhileLocked(t, a, p.accountID, 20, func() testkit.Response { return redeem(t, a, token, newPassword) })

	require.Equal(t, map[int]int{http.StatusNoContent: 1, http.StatusNotFound: 19}, statuses)
	require.Equal(t, 1, auditCount(t, a, "auth.link_redeemed"))
	require.Equal(t, 1, a.Count(t, `SELECT count(*) FROM access_links WHERE account_id = $1 AND used_at IS NOT NULL`, p.accountID))
}

func redeemFrom(t *testing.T, a *testkit.App, address, token string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: redeemPath, Header: from(address), Body: redeemBody(token, newPassword)})
}

// S15: 20 attempts in 15 minutes for one client address.
func TestTheTwentyFirstRedeemOfOneClientWaits(t *testing.T) {
	a := testkit.NewApp(t)
	for range 20 {
		testkit.RequireError(t, redeemFrom(t, a, "192.0.2.10", "tidak-dikenal"), http.StatusNotFound, apierror.CodeNotFound)
	}

	testkit.RequireError(t, redeemFrom(t, a, "192.0.2.10", "tidak-dikenal"), http.StatusTooManyRequests, apierror.CodeRateLimited)
	testkit.RequireError(t, redeemFrom(t, a, "192.0.2.11", "tidak-dikenal"), http.StatusNotFound, apierror.CodeNotFound)
}

func TestARedeemWithoutALimiterAnswers503(t *testing.T) {
	a := testkit.NewApp(t, testkit.WithRedisDown())

	testkit.RequireError(t, redeem(t, a, "tidak-dikenal", newPassword), http.StatusServiceUnavailable, apierror.CodeUnavailable)
}

func TestABadRedeemBodyIsRefused(t *testing.T) {
	a := testkit.NewApp(t)
	for name, body := range map[string]map[string]any{
		"no token":      {"password": newPassword},
		"no password":   {"token": "x"},
		"long password": redeemBody("x", strings.Repeat("k", 513)),
		"long token":    redeemBody(strings.Repeat("x", 129), newPassword),
		"unknown field": {"token": "x", "password": newPassword, "account_id": uuid.NewV7()},
	} {
		t.Run(name, func(t *testing.T) {
			res := a.Do(t, testkit.Request{Method: http.MethodPost, Path: redeemPath, Body: body})

			testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
		})
	}
}

// D14: the factor is read again under the lock. A reset that ran after the first check asks for 15 characters.
func TestAFactorThatGoesAwayDuringARedeemRefusesAShortPassword(t *testing.T) {
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)
	run(t, a.DB, `INSERT INTO second_factors (account_id, secret, confirmed_at) VALUES ($1, '\x01', now())`, p.accountID)
	holder, err := a.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(t.Context()) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, p.accountID)
	require.NoError(t, err)
	answer := make(chan testkit.Response, 1)
	go func() { answer <- redeem(t, a, token, "k9 lm2qz") }()

	a.WaitForLockWaiters(t, 1)
	_, err = holder.Exec(t.Context(), `DELETE FROM second_factors WHERE account_id = $1`, p.accountID)
	require.NoError(t, err)
	require.NoError(t, holder.Commit(t.Context()))

	testkit.RequireError(t, <-answer, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, 1, openLinks(t, a, p.accountID))
}

// BR13, D12: the update itself has one winner, without the read before it.
func TestALinkIsUsedByOneUpdateOnly(t *testing.T) {
	a := testkit.NewApp(t)
	p, _ := linkFor(t, a)
	var id uuid.UUID
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT id FROM access_links WHERE account_id = $1`, p.accountID).Scan(&id))
	use := func() error {
		return db.InTx(t.Context(), a.App, func(ctx context.Context, tx pgx.Tx) error { return auth.UseAccessLink(ctx, tx, id) })
	}

	require.NoError(t, use())

	require.ErrorIs(t, use(), auth.ErrLinkDead)
}
