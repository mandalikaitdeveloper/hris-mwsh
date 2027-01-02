package auth_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// C07: the answer is the only place of the token, so a phone that cannot be read must not lose it.
func TestAPhoneThatCannotBeReadKeepsTheIssuedLink(t *testing.T) {
	a := testkit.NewApp(t)
	p := newPerson(t, a)
	hr := companyHR(t, a, p.companyID)
	group := groupHR(t, a)
	run(t, a.DB, `UPDATE employees SET phone = '6281234567890' WHERE id = $1`, p.employeeID)
	logs := captureLog(t)

	for _, c := range []caller{hr, group} {
		// A real fault of the database, after the commit of the link. The redeem reads the Employee too, so the fault ends before.
		run(t, a.DB, `ALTER TABLE employees RENAME COLUMN phone TO phone_moved`)
		link := requireIssued(t, c.issue(t, a, p.accountID))
		run(t, a.DB, `ALTER TABLE employees RENAME COLUMN phone_moved TO phone`)

		require.Nil(t, link.Phone)
		require.Equal(t, 1, openLinks(t, a, p.accountID))
		requireDone(t, redeem(t, a, link.Token, goodPassword+" lagi"))
	}
	require.Contains(t, logs(), "phone of the access link not read")
	require.Contains(t, logs(), p.accountID.String())
	require.NotContains(t, logs(), "6281234567890")
}
