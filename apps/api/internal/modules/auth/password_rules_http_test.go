package auth_test

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// The passwords that AC22 refuses for Budi Santoso, whose username is bus.
var refusedPasswords = []struct{ password, reason string }{
	{"Kuda-laut-bir1", "too_short"},
	{"kuda-laut-biru-7", "missing_kind"},
	{"Kuda-laut-birux", "missing_kind"},
	{"Kudalautbiru771x", "missing_kind"},
	{"Passwordpassword1!", "too_common"},
	{"Aaaaa-bbbb-cccc-1", "too_simple"},
	{"Sepeda-12345-biru", "too_simple"},
	{"Kopi-Santoso-77x", "has_name"},
	{"Bus-kota-biru-7x", "has_name"},
	// The display name of the Account counts beside the name of the Employee.
	{"Kopi-Wijaya-77xy", "has_name"},
}

const acceptedPassword = "Kuda-laut-biru7" // 15 characters

func nameBudi(t *testing.T, a *testkit.App, accountID uuid.UUID) {
	t.Helper()
	run(t, a.DB, `UPDATE accounts SET username = 'bus', display_name = 'Wijaya' WHERE id = $1`, accountID)
	run(t, a.DB, `UPDATE employees SET name = 'Budi Santoso'
		WHERE id = (SELECT employee_id FROM account_employees WHERE account_id = $1)`, accountID)
}

// AC22 for the access link.
func TestALinkRefusesAWeakPassword(t *testing.T) {
	a := testkit.NewApp(t)
	p, token := linkFor(t, a)
	nameBudi(t, a, p.accountID)

	for _, c := range refusedPasswords {
		requireField(t, redeem(t, a, token, c.password), "password", c.reason)
	}

	requireDone(t, redeem(t, a, token, acceptedPassword))
}

// AC22 for both own-password operations.
func TestAnOwnPasswordChangeRefusesAWeakPassword(t *testing.T) {
	type app = *testkit.App
	for name, c := range map[string]struct {
		path    string
		person  func(t *testing.T, a app) person
		session func(t *testing.T, a app, p person) string
	}{
		"employee app": {myPasswordPath, newPerson, appSession},
		"HR app": {hrPasswordPath, newHRPerson, func(t *testing.T, a app, p person) string {
			return enroll(t, a, p).session.Token
		}},
	} {
		t.Run(name, func(t *testing.T) {
			a := testkit.NewApp(t) // each app has its own person with the username bus
			p := c.person(t, a)
			token := c.session(t, a, p)
			nameBudi(t, a, p.accountID)
			// With a factor the shortest password has 8 characters, so 14 are enough in the HR app.
			refused := refusedPasswords
			if c.path == hrPasswordPath {
				refused = refused[1:]
			}

			for _, one := range refused {
				requireField(t, changePassword(t, a, c.path, token, passwordBody(goodPassword, one.password)), "password", one.reason)
			}

			requireDone(t, changePassword(t, a, c.path, token, passwordBody(goodPassword, acceptedPassword)))
		})
	}
}

// BR16: a password that was set before stays valid.
func TestASignInNeverChecksThePasswordRule(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	const old = "kata sandi lama sekali"
	setPassword(t, a, p.accountID, passwordHash(t, old))

	require.NotEmpty(t, requireSignedIn(t, signIn(t, a, p.username, old)).Token)
}
