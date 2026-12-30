package auth_test

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/testkit"
)

const (
	devicesPath = "/hr/account/trusted-devices"
	deviceLabel = "Chrome di Windows"
)

type hrEntry struct {
	Next        string     `json:"next"`
	Challenge   string     `json:"challenge"`
	Token       string     `json:"token"`
	ExpiresAt   *time.Time `json:"expires_at"`
	IdleEndsAt  *time.Time `json:"idle_ends_at"`
	DeviceToken string     `json:"device_token"`
}

type deviceItem struct {
	ID         uuid.UUID `json:"id"`
	Label      string    `json:"label"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type deviceList struct {
	Items      []deviceItem `json:"items"`
	NextCursor *string      `json:"next_cursor"`
}

func trustBody(challenge, code string) map[string]any {
	return map[string]any{"challenge": challenge, "code": code, "trust_device": true, "device_label": deviceLabel}
}

type trusted struct {
	device  string
	session hrEntry
}

// trustDevice signs in with a code and asks to trust the browser. It forgets the time step, so the next code of
// the test works at once.
func trustDevice(t *testing.T, a *testkit.App, p person, factor enrolled) trusted {
	t.Helper()
	res := post(t, a, codePath, trustBody(startHR(t, a, p).Challenge, codeNow(t, factor.secret)))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	entry := testkit.JSON[hrEntry](t, res)
	require.NotEmpty(t, entry.DeviceToken)
	require.NotEmpty(t, entry.Token)
	forgetStep(t, a, p.accountID)
	return trusted{device: entry.DeviceToken, session: entry}
}

func enterWithDevice(t *testing.T, a *testkit.App, name, device string) hrEntry {
	t.Helper()
	body := signInBody(name, goodPassword)
	body["device_token"] = device
	res := post(t, a, hrSignInPath, body)
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[hrEntry](t, res)
}

// requireAskedForCode is the answer of a device that is not trusted: a code, and no hint why.
func requireAskedForCode(t *testing.T, entry hrEntry) {
	t.Helper()
	require.Equal(t, "code", entry.Next)
	require.NotEmpty(t, entry.Challenge)
	require.Empty(t, entry.Token)
	require.Empty(t, entry.DeviceToken)
	require.Nil(t, entry.ExpiresAt)
	require.Nil(t, entry.IdleEndsAt)
}

func ageDevices(t *testing.T, a *testkit.App, accountID uuid.UUID, by string) {
	t.Helper()
	run(t, a.DB, `UPDATE trusted_devices SET created_at = created_at - $2::interval, expires_at = expires_at - $2::interval,
		last_used_at = last_used_at - $2::interval WHERE account_id = $1`, accountID, by)
}

// AC29, BR23: thirty days from the choice, and a use does not extend them.
func TestATrustedDeviceOpensTheHRAppWithThePasswordAloneForThirtyDays(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	first := trustDevice(t, a, p, factor)

	sum := sha256.Sum256([]byte(first.device))
	var id uuid.UUID
	var life time.Duration
	require.NoError(t, a.Owner.QueryRow(t.Context(), `
		SELECT id, expires_at - created_at FROM trusted_devices WHERE token_hash = $1 AND account_id = $2 AND label = $3`,
		sum[:], p.accountID, deviceLabel).Scan(&id, &life))
	require.InDelta(t, float64(30*24*time.Hour), float64(life), float64(time.Second))
	require.Equal(t, []string{"auth.device_trusted"}, a.AuditActions(t, id))

	ageDevices(t, a, p.accountID, "29 days")
	var before time.Time
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT expires_at FROM trusted_devices`).Scan(&before))
	entry := enterWithDevice(t, a, p.username, first.device)

	require.Equal(t, "session", entry.Next)
	require.Empty(t, entry.Challenge)
	require.Empty(t, entry.DeviceToken)
	require.WithinDuration(t, time.Now().Add(12*time.Hour), *entry.ExpiresAt, time.Minute)
	require.WithinDuration(t, time.Now().Add(30*time.Minute), *entry.IdleEndsAt, time.Minute)
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: hrSessionPath, Token: entry.Token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	var after, used time.Time
	require.NoError(t, a.Owner.QueryRow(t.Context(), `SELECT expires_at, last_used_at FROM trusted_devices`).
		Scan(&after, &used))
	require.True(t, after.Equal(before), "a use moved the end")
	require.WithinDuration(t, time.Now(), used, time.Minute)
	require.Equal(t, 1, a.Count(t, `
		SELECT count(*) FROM audit_logs WHERE action = 'auth.sign_in' AND account_id = $1 AND details->>'way' = 'trusted_device'`,
		p.accountID))

	ageDevices(t, a, p.accountID, "1 day 1 minute")
	requireAskedForCode(t, enterWithDevice(t, a, p.username, first.device))
}

func TestADeviceIsTrustedOnlyWhenTheRequestAsksAfterACodeOfTheAuthenticator(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)

	plain := requireSignedIn(t, post(t, a, codePath, codeBody(startHR(t, a, p).Challenge, codeNow(t, factor.secret))))
	require.NotEmpty(t, plain.Token)
	res := post(t, a, codePath, trustBody(startHR(t, a, p).Challenge, factor.recoveryCodes[0]))

	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	require.Empty(t, testkit.JSON[hrEntry](t, res).DeviceToken)
	require.Zero(t, devicesOf(t, a, p.accountID))
	require.Zero(t, auditCount(t, a, "auth.device_trusted"))
}

func TestAWrongCodeTrustsNoDevice(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)

	requireRefused(t, post(t, a, codePath, trustBody(startHR(t, a, p).Challenge, wrongCodeFor(t, factor.secret))))

	require.Zero(t, devicesOf(t, a, p.accountID))
}

func TestATrustedDeviceNeedsAShortLabel(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	challenge := startHR(t, a, p).Challenge
	before := attemptsOf(t, a, p.accountID)

	for name, label := range map[string]any{"missing": nil, "blank": "  ", "too long": strings.Repeat("a", 201)} {
		t.Run(name, func(t *testing.T) {
			body := map[string]any{"challenge": challenge, "code": codeNow(t, factor.secret), "trust_device": true}
			if label != nil {
				body["device_label"] = label
			}
			res := post(t, a, codePath, body)
			got := testkit.RequireError(t, res, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
			require.Equal(t, "device_label", got.Details[0].Path)
		})
	}
	require.Equal(t, before, attemptsOf(t, a, p.accountID))
}

// AC30, AB10: the trust belongs to one Account and one browser.
func TestADeviceTokenOpensNothingForAnotherAccountOrAnotherBrowser(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	sari, rina := newHRPerson(t, a), newHRPerson(t, a)
	sariFactor := enroll(t, a, sari)
	enroll(t, a, rina)
	laptop := trustDevice(t, a, sari, sariFactor)
	before := sessionsOf(t, a, rina.accountID)

	requireAskedForCode(t, enterWithDevice(t, a, rina.username, laptop.device))
	requireAskedForCode(t, enterWithDevice(t, a, sari.username, "token-browser-lain"))
	requireAskedForCode(t, startEntry(t, a, sari))

	require.Equal(t, before, sessionsOf(t, a, rina.accountID))
	require.Equal(t, "session", enterWithDevice(t, a, sari.username, laptop.device).Next)
}

func startEntry(t *testing.T, a *testkit.App, p person) hrEntry {
	t.Helper()
	res := post(t, a, hrSignInPath, signInBody(p.username, goodPassword))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[hrEntry](t, res)
}

// BR24: a trusted device never replaces the password, and a trusted device needs a confirmed factor.
func TestADeviceTokenNeverReplacesThePasswordOrTheFactor(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	factor := enroll(t, a, p)
	laptop := trustDevice(t, a, p, factor)
	before := sessionsOf(t, a, p.accountID)

	body := signInBody(p.username, wrongPassword)
	body["device_token"] = laptop.device
	requireRefused(t, post(t, a, hrSignInPath, body))
	run(t, a.DB, `DELETE FROM second_factors WHERE account_id = $1`, p.accountID)

	require.Equal(t, "setup", enterWithDevice(t, a, p.username, laptop.device).Next)
	require.Equal(t, before, sessionsOf(t, a, p.accountID))
}

func devices(t *testing.T, a *testkit.App, token string) []deviceItem {
	t.Helper()
	res := a.Do(t, testkit.Request{Method: http.MethodGet, Path: devicesPath, Token: token})
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	list := testkit.JSON[deviceList](t, res)
	require.NotNil(t, list.Items)
	require.Nil(t, list.NextCursor)
	return list.Items
}

func removeDevice(t *testing.T, a *testkit.App, token, id string) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodDelete, Path: devicesPath + "/" + id, Token: token})
}

func TestTheOwnDevicesAreListedAndARemovedOneAsksForTheCodeAgain(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	sari, rina := newHRPerson(t, a), newHRPerson(t, a)
	sariFactor, rinaFactor := enroll(t, a, sari), enroll(t, a, rina)
	old := trustDevice(t, a, sari, sariFactor)
	ageDevices(t, a, sari.accountID, "31 days")
	require.Empty(t, devices(t, a, old.session.Token), "an ended device is not listed")
	laptop := trustDevice(t, a, sari, sariFactor)
	other := trustDevice(t, a, rina, rinaFactor)

	listed := devices(t, a, laptop.session.Token)

	require.Len(t, listed, 1)
	require.Equal(t, deviceLabel, listed[0].Label)
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), listed[0].ExpiresAt, time.Minute)
	theirs := devices(t, a, other.session.Token)[0].ID
	testkit.RequireError(t, removeDevice(t, a, laptop.session.Token, theirs.String()),
		http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, 1, devicesOf(t, a, rina.accountID))

	res := removeDevice(t, a, laptop.session.Token, listed[0].ID.String())

	require.Equal(t, http.StatusNoContent, res.Status, "body: %s", res.Body)
	require.Empty(t, devices(t, a, laptop.session.Token))
	requireAskedForCode(t, enterWithDevice(t, a, sari.username, laptop.device))
	require.Equal(t, []string{"auth.device_trusted", "auth.device_removed"}, a.AuditActions(t, listed[0].ID))
	testkit.RequireError(t, removeDevice(t, a, laptop.session.Token, listed[0].ID.String()),
		http.StatusNotFound, apierror.CodeNotFound)
	require.Equal(t, 1, auditCount(t, a, "auth.device_removed"))
}

// D12: one removal wins, and it has one audit entry.
func TestTenRemovalsOfOneDeviceAtOnceRemoveItOnce(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	p := newHRPerson(t, a)
	laptop := trustDevice(t, a, p, enroll(t, a, p))
	id := devices(t, a, laptop.session.Token)[0].ID.String()

	statuses := statusesOf(10, func(int) int { return removeDevice(t, a, laptop.session.Token, id).Status })

	require.Equal(t, map[int]int{http.StatusNoContent: 1, http.StatusNotFound: 9}, statuses)
	require.Equal(t, 1, auditCount(t, a, "auth.device_removed"))
}

// deleteDeviceAccess is the row of the matrix for the removal of a device.
func deleteDeviceAccess(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	missing := uuid.NewV7().String()
	testkit.RequireError(t, removeDevice(t, a, "", missing), http.StatusUnauthorized, apierror.CodeUnauthenticated)
	testkit.RequireError(t, removeDevice(t, a, sessionFor(t, a, employeeAudience).Token, missing),
		http.StatusUnauthorized, apierror.CodeUnauthenticated)
	own := sessionFor(t, a, hrAudience).Token
	testkit.RequireError(t, removeDevice(t, a, own, missing), http.StatusNotFound, apierror.CodeNotFound)
	testkit.RequireError(t, removeDevice(t, a, own, "bukan-uuid"),
		http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}

// T09: the list takes the same statements for one device and for twenty.
func TestTheStatementsOfTheDeviceListDoNotGrowWithTheDevices(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	service := auth.New(auth.Deps{Pool: a.App})
	count := func(devices int) int64 {
		caller := actor.Actor{AccountID: a.NewAccount(t)}
		run(t, a.DB, `
			INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at)
			SELECT uuidv7(), $1, sha256(convert_to($1::uuid::text || n, 'UTF8')), 'Peramban', now() + interval '30 days'
			FROM generate_series(1, $2::int) n`, caller.AccountID, devices)
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			list, err := service.TrustedDevices(ctx, caller)
			require.NoError(t, err)
			require.Len(t, list.Items, devices)
		})
	}

	require.Equal(t, count(1), count(20))
}
