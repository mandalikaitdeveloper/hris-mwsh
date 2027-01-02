package auth_test

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/employee"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestNewSessionStoresTheHashAndTheEndOfTheAudience(t *testing.T) {
	parallel(t)
	a := testkit.NewApp(t)
	companyID := a.NewCompany(t)
	accountID := a.NewAccount(t)
	a.GiveCompanyRole(t, accountID, companyID)
	a.GiveGroupRole(t, accountID)
	passwordAt := time.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	open := func(audience actor.Audience) (id uuid.UUID, token string) {
		require.NoError(t, db.InTx(t.Context(), a.App, func(ctx context.Context, tx pgx.Tx) error {
			created, secret, err := auth.NewSession(ctx, tx, accountID, audience, passwordAt)
			id, token = created, string(secret)
			return err
		}))
		return id, token
	}
	row := func(id uuid.UUID) (audience string, hash []byte, at time.Time, lifetime *time.Duration) {
		var seconds *float64
		require.NoError(t, a.Owner.QueryRow(t.Context(), `
			SELECT audience, token_hash, password_at, extract(epoch FROM expires_at - created_at)::float8
			FROM sessions WHERE id = $1 AND account_id = $2`, id, accountID).Scan(&audience, &hash, &at, &seconds))
		if seconds != nil {
			d := time.Duration(*seconds * float64(time.Second))
			lifetime = &d
		}
		return audience, hash, at, lifetime
	}

	hrID, hrToken := open(actor.AudienceHR)
	employeeID, employeeToken := open(actor.AudienceEmployee)

	audience, hash, at, lifetime := row(hrID)
	sum := sha256.Sum256([]byte(hrToken))
	require.Equal(t, "hr", audience)
	require.Equal(t, sum[:], hash, "only the hash of the token is stored")
	require.True(t, passwordAt.Equal(at))
	require.NotNil(t, lifetime)
	require.Equal(t, 12*time.Hour, *lifetime)

	audience, _, _, lifetime = row(employeeID)
	require.Equal(t, "employee", audience)
	require.Nil(t, lifetime, "an employee session has no fixed end")

	// Both tokens are accepted by the Authenticator.
	require.NotEqual(t, hrToken, employeeToken)
	_, err := a.Owner.Exec(t.Context(), `INSERT INTO account_employees (account_id, company_id, employee_id) VALUES ($1, $2, $3)`,
		accountID, companyID, a.NewEmployee(t, companyID))
	require.NoError(t, err)
	service := auth.New(auth.Deps{Pool: a.App, Companies: company.New(company.Deps{}), EmployeeFacts: employee.FactsOf, Organization: organization.New(organization.Deps{})})
	for audience, token := range map[actor.Audience]string{actor.AudienceHR: hrToken, actor.AudienceEmployee: employeeToken} {
		found, err := service.Authenticate(t.Context(), actor.Credentials{Token: token, Audience: audience})
		require.NoError(t, err)
		require.Equal(t, accountID, found.AccountID)
	}
}

// N5: the owner approved these values; a change of one is a change of a business rule.
func TestTheTimesAreTheOnesTheOwnerApproved(t *testing.T) {
	parallel(t)
	require.Equal(t, 12*time.Hour, auth.HRSessionLife) // BR7
	require.Equal(t, 30*time.Minute, auth.HRIdle)
	require.Equal(t, 30*24*time.Hour, auth.EmployeeIdle)
	require.Equal(t, 8*time.Hour, auth.PasswordFreshFor)      // BR9
	require.Equal(t, 24*time.Hour, auth.ActivationLinkLife)   // BR12
	require.Equal(t, time.Hour, auth.ResetLinkLife)           // BR12
	require.Equal(t, 10, auth.SignInAttempts)                 // BR18
	require.Equal(t, 15*time.Minute, auth.SignInWindow)       // BR18
	require.Equal(t, 30*24*time.Hour, auth.TrustedDeviceLife) // BR23
}
