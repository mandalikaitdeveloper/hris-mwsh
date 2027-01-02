package company_test

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func service(pool *pgxpool.Pool) *company.Service { return company.New(company.Deps{Pool: pool}) }

func newActor(t *testing.T, kit *testkit.DB) actor.Actor {
	t.Helper()
	return actor.Actor{AccountID: kit.NewAccount(t), Audience: actor.AudienceHR}
}

func pointer[T any](value T) *T { return &value }

// tenAtOnce runs ten calls and returns how many succeeded. Each other one must fail with one of the refusals.
func tenAtOnce(t *testing.T, call func(i int) error, refusals ...error) int {
	t.Helper()
	return successes(t, startTen(call), refusals...)
}

// startTen returns a function that waits for the ten calls.
func startTen(call func(i int) error) func() []error {
	errs := make([]error, 10)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = call(i) })
	}
	return func() []error {
		wg.Wait()
		return errs
	}
}

func successes(t *testing.T, wait func() []error, refusals ...error) int {
	t.Helper()
	succeeded := 0
	for _, err := range wait() {
		if err == nil {
			succeeded++
			continue
		}
		expected := false
		for _, refusal := range refusals {
			expected = expected || errors.Is(err, refusal)
		}
		require.True(t, expected, "%v", err)
	}
	return succeeded
}

// AB4: ten people change one Company at the same version.
func TestTenChangesAtOneVersionSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act, id := service(kit.App), newActor(t, kit), kit.NewCompany(t)

	saved := tenAtOnce(t, func(i int) error {
		_, err := svc.Change(t.Context(), act, id, company.CompanyChangeInput{Name: pointer(fmt.Sprintf("PT %d", i)), Version: 1})
		return err
	}, company.ErrStaleVersion)

	require.Equal(t, 1, saved)
	require.Equal(t, 2, kit.Count(t, `SELECT version FROM companies WHERE id = $1`, id))
	require.Equal(t, []string{"company.changed"}, kit.AuditActions(t, id))
}

func TestTenDeactivationsCloseTheCompanyOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act, id := service(kit.App), newActor(t, kit), kit.NewCompany(t)

	closed := tenAtOnce(t, func(int) error {
		_, err := svc.Deactivate(t.Context(), act, id, company.CompanyDeactivationInput{Reason: "other", Version: 1})
		return err
	}, company.ErrInactive)

	require.Equal(t, 1, closed)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM companies WHERE status = 'inactive' AND version = 2`))
	require.Equal(t, []string{"company.deactivated"}, kit.AuditActions(t, id))
}

func TestTenActivationsOpenTheCompanyOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act, id := service(kit.App), newActor(t, kit), newCompany(t, kit, "A", "PT A", "inactive")

	opened := tenAtOnce(t, func(int) error {
		_, err := svc.Activate(t.Context(), act, id, company.CompanyActivationInput{Reason: "other", Version: 1})
		return err
	}, company.ErrActive)

	require.Equal(t, 1, opened)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM companies WHERE status = 'active' AND version = 2`))
	require.Equal(t, []string{"company.activated"}, kit.AuditActions(t, id))
}

func TestTenNewCompaniesWithOneCodeAddOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act := service(kit.App), newActor(t, kit)
	codes := []string{"pta", "PTA"}

	added := tenAtOnce(t, func(i int) error {
		_, err := svc.Add(t.Context(), act, company.CompanyInput{Code: codes[i%2], Name: "PT A"})
		return err
	}, company.ErrCodeTaken)

	require.Equal(t, 1, added)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM companies`))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM audit_logs`))
}

// The held table makes the overlap certain: all ten calls wait before the first one can count.
func TestTenNewCompaniesAtTheLastFreePlaceAddOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act := service(kit.App), newActor(t, kit)
	addCompanies(t, kit, 99)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `LOCK TABLE companies IN ACCESS EXCLUSIVE MODE`)
	require.NoError(t, err)
	wait := startTen(func(i int) error {
		_, err := svc.Add(t.Context(), act, company.CompanyInput{Code: fmt.Sprintf("K%d", i), Name: "PT Baru"})
		return err
	})
	kit.WaitForLockWaiters(t, 10)

	require.NoError(t, holder.Commit(t.Context()))

	require.Equal(t, 1, successes(t, wait, company.ErrLimitReached))
	require.Equal(t, 100, kit.Count(t, `SELECT count(*) FROM companies`))
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM audit_logs`))
}

func TestTenSavesOfTheGroupNameAtOneVersionSaveOne(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act := service(kit.App), newActor(t, kit)

	for version := range int32(2) { // 0 is the first save
		saved := tenAtOnce(t, func(i int) error {
			_, err := svc.RenameGroup(t.Context(), act, company.GroupProfileInput{Name: fmt.Sprintf("Grup %d", i), Version: version})
			return err
		}, company.ErrStaleVersion)

		require.Equal(t, 1, saved)
		require.Equal(t, int(version)+1, kit.Count(t, `SELECT version FROM group_profile`))
		require.Equal(t, int(version)+1, kit.Count(t, `SELECT count(*) FROM audit_logs`))
	}
}

// The held lock makes the overlap certain: the change waits for a deactivation that is not committed yet, and must see it.
func TestTwoStepsThatOverlapNeverChangeAnInactiveCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act, id := service(kit.App), newActor(t, kit), kit.NewCompany(t)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	// The version stays, so only the condition on the status can refuse the change.
	_, err = holder.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, id)
	require.NoError(t, err)
	result := make(chan error, 1)
	go func() {
		_, err := svc.Change(t.Context(), act, id, company.CompanyChangeInput{Name: pointer("PT Baru"), Version: 1})
		result <- err
	}()
	kit.WaitForLockWaiters(t, 1)

	require.NoError(t, holder.Commit(t.Context()))

	require.ErrorIs(t, <-result, company.ErrInactive)
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM companies WHERE name = 'PT Baru'`))
}

func TestTheListRunsTheSameStatementsForOneAndTwentyCompanies(t *testing.T) {
	kit := testkit.NewDB(t)
	svc, act := service(kit.App), newActor(t, kit)
	count := func(rows int) int64 {
		return testkit.CountStatements(t.Context(), func(ctx context.Context) {
			page, err := svc.List(ctx, company.CompanyListInput{Page: 1, Limit: 100})
			require.NoError(t, err)
			require.Len(t, page.Items, rows)
		})
	}
	add := func(from, to int) {
		for i := from; i < to; i++ {
			_, err := svc.Add(t.Context(), act, company.CompanyInput{Code: fmt.Sprintf("K%d", i), Name: "PT Contoh"})
			require.NoError(t, err)
		}
	}

	add(0, 1)
	one := count(1)
	add(1, 20)

	require.Positive(t, one)
	require.Equal(t, one, count(20))
}

// One address gets more calls than one Account, because an office shares it. Each call here is another Account.
func TestTheOptionsHaveALimitPerClientAddress(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := company.New(company.Deps{Pool: kit.App, Limiter: newLimiter(t)})
	call := func(address string) error {
		_, err := svc.Options(t.Context(), actor.Actor{AccountID: uuid.NewV7()}, netip.MustParseAddr(address), company.CompanyOptionsInput{})
		return err
	}

	for range 600 {
		require.NoError(t, call("203.0.113.7"))
	}

	require.ErrorContains(t, call("203.0.113.7"), "rate_limited")
	require.NoError(t, call("203.0.113.8"))
}

func TestTheNameOfTheGroupIsMissingUntilItsFirstSave(t *testing.T) {
	kit := testkit.NewDB(t)
	svc := service(kit.App)
	name := func() (found *string) {
		require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) (err error) {
			found, err = svc.GroupName(ctx, tx)
			return err
		}))
		return found
	}
	require.Nil(t, name())

	_, err := svc.RenameGroup(t.Context(), newActor(t, kit), company.GroupProfileInput{Name: "Grup Contoh"})
	require.NoError(t, err)

	require.Equal(t, "Grup Contoh", *name())
}
