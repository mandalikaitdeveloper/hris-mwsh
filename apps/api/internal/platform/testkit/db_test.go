package testkit_test

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

func databaseName(t *testing.T, kit *testkit.DB) (name string) {
	t.Helper()
	require.NoError(t, kit.App.QueryRow(t.Context(), `SELECT current_database()`).Scan(&name))
	return name
}

func exists(t *testing.T, kit *testkit.DB, name string) bool {
	t.Helper()
	return kit.Count(t, `SELECT count(*) FROM pg_database WHERE datname = $1`, name) == 1
}

func TestEachTestGetsItsOwnMigratedDatabaseThatIsDroppedAtTheEnd(t *testing.T) {
	keeper := testkit.NewDB(t)
	var first, second string

	t.Run("inner", func(t *testing.T) {
		one, two := testkit.NewDB(t), testkit.NewDB(t)
		first, second = databaseName(t, one), databaseName(t, two)
		require.Zero(t, one.Count(t, `SELECT count(*) FROM audit_logs`), "the migrations ran")
	})

	require.NotEqual(t, first, second)
	require.Regexp(t, `^hris_core_test_[0-9a-f]{32}$`, first)
	require.False(t, exists(t, keeper, first))
	require.False(t, exists(t, keeper, second))
}

const failOnPurpose = "TESTKIT_FAIL_ON_PURPOSE"

// TestAFailingChild is the child of the next test. Alone it does nothing.
func TestAFailingChild(t *testing.T) {
	if os.Getenv(failOnPurpose) == "" {
		return
	}
	t.Log("database=" + databaseName(t, testkit.NewDB(t)))
	t.Fatal("failed on purpose")
}

func TestTheDatabaseIsDroppedAlsoAfterAFailedTest(t *testing.T) {
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAFailingChild$", "-test.v")
	child.Env = append(os.Environ(), failOnPurpose+"=1")

	out, err := child.CombinedOutput()

	require.Error(t, err, "the child must fail")
	name := regexp.MustCompile(`database=(hris_core_test_[0-9a-f]+)`).FindSubmatch(out)
	require.NotNil(t, name, "%s", out)
	require.False(t, exists(t, testkit.NewDB(t), string(name[1])))
}

func TestTheCodeUnderTestIsNoSuperuserAndOwnsNoTable(t *testing.T) {
	kit := testkit.NewDB(t)

	var role string
	var superuser, bypass bool
	var owned int
	require.NoError(t, kit.App.QueryRow(t.Context(), `
		SELECT r.rolname, r.rolsuper, r.rolbypassrls,
		       (SELECT count(*) FROM pg_class c WHERE c.relowner = r.oid)
		FROM pg_roles r WHERE r.rolname = current_user`).Scan(&role, &superuser, &bypass, &owned))

	require.Equal(t, "hris_app", role)
	require.False(t, superuser)
	require.False(t, bypass)
	require.Zero(t, owned)
}

func TestStatementsAreCountedForTheirContextOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	one := func(ctx context.Context) {
		var n int
		require.NoError(t, kit.App.QueryRow(ctx, `SELECT 1`).Scan(&n))
	}

	count := testkit.CountStatements(t.Context(), func(ctx context.Context) {
		one(ctx)
		one(ctx)
		one(t.Context())
	})

	require.Equal(t, int64(2), count)
}

func TestWaitForLockWaitersReturnsWhenASessionWaits(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `CREATE TABLE locked (id INTEGER); INSERT INTO locked VALUES (1)`)
	require.NoError(t, err)
	holder, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	// Without this, a failure would leave the lock and the connection, and the close of the pool would hang.
	defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // an error after the commit
	_, err = holder.Exec(t.Context(), `SELECT id FROM locked FOR UPDATE`)
	require.NoError(t, err)
	waiter := make(chan error, 1)
	go func() {
		waiter <- pgx.BeginFunc(t.Context(), kit.Owner, func(tx pgx.Tx) error {
			// The sleep in the database makes the waiter late, so a helper that does not wait is caught.
			if _, err := tx.Exec(t.Context(), `SELECT pg_sleep(0.3)`); err != nil {
				return err
			}
			_, err := tx.Exec(t.Context(), `SELECT id FROM locked FOR UPDATE`)
			return err
		})
	}()

	kit.WaitForLockWaiters(t, 1)

	require.Equal(t, 1, kit.Count(t, `
		SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`))
	select {
	case err := <-waiter:
		t.Fatalf("the waiter did not wait: %v", err)
	default:
	}
	require.NoError(t, holder.Commit(t.Context()))
	require.NoError(t, <-waiter)
}
