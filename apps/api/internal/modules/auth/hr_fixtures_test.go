package auth_test

import (
	"bytes"
	"encoding/base32"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

const (
	hrSignInPath      = "/auth/hr/sign-in"
	codePath          = "/auth/hr/sign-in/code"
	setupPath         = "/auth/hr/sign-in/setup"
	confirmPath       = "/auth/hr/sign-in/setup/confirm"
	recoveryCodesPath = "/hr/account/recovery-codes"
)

// Each test with its own database hashes passwords with 64 MiB a hash, so only a few run at once.
var testSlots = make(chan struct{}, 4)

func parallel(t *testing.T) {
	t.Helper()
	t.Parallel()
	testSlots <- struct{}{}
	t.Cleanup(func() { <-testSlots })
}

type hrStep struct {
	Next      string `json:"next"`
	Challenge string `json:"challenge"`
}

type factorSetup struct {
	Secret     string `json:"secret"`
	OtpauthURL string `json:"otpauth_url"`
}

type setupDone struct {
	signedIn
	RecoveryCodes []string `json:"recovery_codes"`
}

type newCodes struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

// newHRPerson is a person with a right in the own Company, so the HR app opens to them.
func newHRPerson(t *testing.T, a *testkit.App) person {
	t.Helper()
	p := newPerson(t, a)
	a.GiveCompanyRole(t, p.accountID, p.companyID, permission.AccountAccess)
	return p
}

func post(t *testing.T, a *testkit.App, path string, body map[string]any) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: path, Body: body})
}

func postFrom(t *testing.T, a *testkit.App, address, path string, body map[string]any) testkit.Response {
	t.Helper()
	return a.Do(t, testkit.Request{Method: http.MethodPost, Path: path, Header: from(address), Body: body})
}

func startHR(t *testing.T, a *testkit.App, p person) hrStep {
	t.Helper()
	res := post(t, a, hrSignInPath, signInBody(p.username, goodPassword))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	step := testkit.JSON[hrStep](t, res)
	require.NotEmpty(t, step.Challenge)
	return step
}

func challengeBody(challenge string) map[string]any { return map[string]any{"challenge": challenge} }

func codeBody(challenge, code string) map[string]any {
	return map[string]any{"challenge": challenge, "code": code}
}

func setUp(t *testing.T, a *testkit.App, challenge string) factorSetup {
	t.Helper()
	res := post(t, a, setupPath, challengeBody(challenge))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[factorSetup](t, res)
}

// codeNow is what the authenticator app shows for the secret.
func codeNow(t *testing.T, secret string) string {
	t.Helper()
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	require.NoError(t, err)
	return auth.CodeAt(raw, time.Now().Unix()/30)
}

// wrongCodeFor is a code that no step near now gives.
func wrongCodeFor(t *testing.T, secret string) string {
	t.Helper()
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	require.NoError(t, err)
	now := time.Now().Unix() / 30
	right := map[string]bool{}
	for step := now - 2; step <= now+2; step++ {
		right[auth.CodeAt(raw, step)] = true
	}
	for _, code := range []string{"000000", "111111", "222222", "333333", "444444", "555555"} {
		if !right[code] {
			return code
		}
	}
	require.FailNow(t, "no wrong code")
	return ""
}

type enrolled struct {
	secret        string
	recoveryCodes []string
	session       signedIn
}

func confirmSetup(t *testing.T, a *testkit.App, challenge, secret string) setupDone {
	t.Helper()
	res := post(t, a, confirmPath, codeBody(challenge, codeNow(t, secret)))
	require.Equal(t, http.StatusOK, res.Status, "body: %s", res.Body)
	return testkit.JSON[setupDone](t, res)
}

// enroll sets up the second factor through the API. It then forgets the used time step, so the next code of the
// test works without a wait of 30 seconds.
func enroll(t *testing.T, a *testkit.App, p person) enrolled {
	t.Helper()
	challenge := startHR(t, a, p).Challenge
	secret := setUp(t, a, challenge).Secret
	done := confirmSetup(t, a, challenge, secret)
	forgetStep(t, a, p.accountID)
	return enrolled{secret: secret, recoveryCodes: done.RecoveryCodes, session: done.signedIn}
}

func forgetStep(t *testing.T, a *testkit.App, accountID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `UPDATE second_factors SET last_step = NULL WHERE account_id = $1`, accountID)
}

func attemptsOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT coalesce(sum(attempts), 0) FROM sign_in_challenges WHERE account_id = $1`, accountID)
}

func challengesOf(t *testing.T, a *testkit.App, accountID uuid.UUID) int {
	t.Helper()
	return a.Count(t, `SELECT count(*) FROM sign_in_challenges WHERE account_id = $1`, accountID)
}

// statusesOf sends the calls at the same time and counts each status.
func statusesOf(count int, call func(i int) int) map[int]int {
	var lock sync.Mutex
	var group sync.WaitGroup
	statuses := map[int]int{}
	for i := range count {
		group.Go(func() {
			status := call(i)
			lock.Lock()
			defer lock.Unlock()
			statuses[status]++
		})
	}
	group.Wait()
	return statuses
}

// captureLog replaces the default logger, so its test must not run beside another one.
func captureLog(t *testing.T) func() string {
	t.Helper()
	var output bytes.Buffer
	var lock sync.Mutex
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(lockedWriter{&lock, &output}, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return func() string {
		lock.Lock()
		defer lock.Unlock()
		return output.String()
	}
}
