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
	"hris/api/internal/platform/testkit"
)

const (
	day = 24 * time.Hour
	// margin puts a row on one side of a limit, far enough for the clocks of the test and the database.
	margin = time.Minute
)

// ago is the instant d before now. A negative d is in the future.
func ago(d time.Duration) time.Time { return time.Now().Add(-d) }

func newCleanupService(kit *testkit.DB) *auth.Service { return auth.New(auth.Deps{Pool: kit.App}) }

// cleanupRows collects the rows of one table by the name of their case.
type cleanupRows struct {
	kit      *testkit.DB
	accounts int
	ids      map[string]uuid.UUID
}

func newCleanupRows(kit *testkit.DB) *cleanupRows {
	return &cleanupRows{kit: kit, ids: map[string]uuid.UUID{}}
}

func (r *cleanupRows) add(name string) (uuid.UUID, []byte) {
	id := uuid.NewV7()
	r.ids[name] = id
	hash := sha256.Sum256([]byte(id.String()))
	return id, hash[:]
}

// account makes a new one for each call, because an Account has one open access link at most.
func (r *cleanupRows) account(t *testing.T) uuid.UUID {
	t.Helper()
	n := r.accounts
	r.accounts++
	return newAccount(t, r.kit, string([]byte{'q', byte('a' + n/26), byte('a' + n%26)}))
}

func (r *cleanupRows) left(t *testing.T, table string) []string {
	t.Helper()
	rows, err := r.kit.Owner.Query(t.Context(), `SELECT id FROM `+pgx.Identifier{table}.Sanitize())
	require.NoError(t, err)
	found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	require.NoError(t, err)
	present := map[uuid.UUID]bool{}
	for _, id := range found {
		present[id] = true
	}
	var names []string
	for name, id := range r.ids {
		if present[id] {
			names = append(names, name)
		}
	}
	return names
}

type sessionTimes struct {
	audience         string
	lastSeen         time.Time
	expires, revoked *time.Time
}

func (r *cleanupRows) session(t *testing.T, name string, s sessionTimes) uuid.UUID {
	t.Helper()
	id, hash := r.add(name)
	run(t, r.kit, `INSERT INTO sessions
		(id, account_id, audience, token_hash, password_at, last_seen_at, expires_at, revoked_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $5)`,
		id, r.account(t), s.audience, hash, ago(400*day), s.lastSeen, s.expires, s.revoked)
	return id
}

func at(value time.Time) *time.Time { return &value }

func cleanup(t *testing.T, kit *testkit.DB) auth.CleanupResult {
	t.Helper()
	result, err := newCleanupService(kit).Cleanup(t.Context())
	require.NoError(t, err)
	return result
}

// D11: a session goes 30 days after its end: the revoke, the fixed end, or for an employee the last idle day.
func TestCleanupDeletesASession30DaysAfterItsEnd(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	rows := newCleanupRows(kit)
	past, inside := 30*day+margin, 30*day-margin
	future := at(ago(-time.Hour))
	idled := func(since time.Duration) time.Time { return ago(auth.EmployeeIdle + since) }

	rows.session(t, "hr revoked past", sessionTimes{"hr", ago(past), future, at(ago(past))})
	rows.session(t, "hr revoked inside", sessionTimes{"hr", ago(inside), future, at(ago(inside))})
	rows.session(t, "hr expired past", sessionTimes{"hr", ago(past), at(ago(past)), nil})
	rows.session(t, "hr expired inside", sessionTimes{"hr", ago(inside), at(ago(inside)), nil})
	// The idle time of an employee is no end of an HR session.
	rows.session(t, "hr old use, expired inside", sessionTimes{"hr", idled(past), at(ago(inside)), nil})
	rows.session(t, "hr live", sessionTimes{"hr", ago(0), future, nil})
	rows.session(t, "employee revoked past", sessionTimes{"employee", ago(past), nil, at(ago(past))})
	rows.session(t, "employee revoked inside", sessionTimes{"employee", ago(inside), nil, at(ago(inside))})
	rows.session(t, "employee expired past", sessionTimes{"employee", ago(0), at(ago(past)), nil})
	rows.session(t, "employee idle past", sessionTimes{"employee", idled(past), nil, nil})
	rows.session(t, "employee idle inside", sessionTimes{"employee", idled(inside), nil, nil})
	// The first end counts: a later revoke does not give an ended session a new life.
	rows.session(t, "employee idle past, revoked now", sessionTimes{"employee", idled(past), nil, at(ago(0))})
	rows.session(t, "employee live", sessionTimes{"employee", ago(0), nil, nil})

	result := cleanup(t, kit)

	require.ElementsMatch(t, []string{
		"hr revoked inside", "hr expired inside", "hr old use, expired inside", "hr live",
		"employee revoked inside", "employee idle inside", "employee live",
	}, rows.left(t, "sessions"))
	require.Equal(t, auth.CleanupResult{Sessions: 6}, result)
}

func TestCleanupDeletesAnAccessLink30DaysAfterUseVoidOrExpiry(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	rows := newCleanupRows(kit)
	past, inside := 30*day+margin, 30*day-margin
	link := func(name string, expires time.Time, used, voided *time.Time) {
		id, hash := rows.add(name)
		run(t, kit, `INSERT INTO access_links (id, account_id, token_hash, purpose, expires_at, used_at, voided_at)
			VALUES ($1, $2, $3, 'activate', $4, $5, $6)`, id, rows.account(t), hash, expires, used, voided)
	}
	future := ago(-time.Hour)
	link("used past", future, at(ago(past)), nil)
	link("used inside", future, at(ago(inside)), nil)
	link("void past", future, nil, at(ago(past)))
	link("void inside", future, nil, at(ago(inside)))
	link("expired past", ago(past), nil, nil)
	link("expired inside", ago(inside), nil, nil)
	link("live", future, nil, nil)

	result := cleanup(t, kit)

	require.ElementsMatch(t, []string{"used inside", "void inside", "expired inside", "live"}, rows.left(t, "access_links"))
	require.Equal(t, auth.CleanupResult{AccessLinks: 3}, result)
}

func TestCleanupDeletesATrustedDevice30DaysAfterItsEnd(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	rows := newCleanupRows(kit)
	device := func(name string, expires time.Time) {
		id, hash := rows.add(name)
		run(t, kit, `INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at, created_at)
			VALUES ($1, $2, $3, 'Laptop', $4, $5)`, id, rows.account(t), hash, expires, ago(400*day))
	}
	device("past", ago(30*day+margin))
	device("inside", ago(30*day-margin))
	device("live", ago(-time.Hour))

	result := cleanup(t, kit)

	require.ElementsMatch(t, []string{"inside", "live"}, rows.left(t, "trusted_devices"))
	require.Equal(t, auth.CleanupResult{TrustedDevices: 1}, result)
}

func TestCleanupDeletesAChallenge1DayAfterUseOrExpiry(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	rows := newCleanupRows(kit)
	past, inside := day+margin, day-margin
	challenge := func(name string, expires time.Time, used *time.Time) {
		id, hash := rows.add(name)
		run(t, kit, `INSERT INTO sign_in_challenges (id, account_id, token_hash, kind, password_at, expires_at, used_at)
			VALUES ($1, $2, $3, 'code', now(), $4, $5)`, id, rows.account(t), hash, expires, used)
	}
	future := ago(-time.Hour)
	challenge("used past", future, at(ago(past)))
	challenge("used inside", future, at(ago(inside)))
	challenge("expired past", ago(past), nil)
	challenge("expired inside", ago(inside), nil)
	challenge("live", future, nil)

	result := cleanup(t, kit)

	require.ElementsMatch(t, []string{"used inside", "expired inside", "live"}, rows.left(t, "sign_in_challenges"))
	require.Equal(t, auth.CleanupResult{Challenges: 2}, result)
}

func (r *cleanupRows) handoffKey(t *testing.T, name string, sessionID uuid.UUID, expires time.Time, used *time.Time) {
	t.Helper()
	id, hash := r.add(name)
	run(t, r.kit, `INSERT INTO handoff_keys (id, session_id, token_hash, audience, expires_at, used_at)
		VALUES ($1, $2, $3, 'hr', $4, $5)`, id, sessionID, hash, expires, used)
}

func TestCleanupDeletesAHandoffKey1DayAfterUseOrExpiry(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	sessions, keys := newCleanupRows(kit), newCleanupRows(kit)
	live := sessions.session(t, "live", sessionTimes{"employee", ago(0), nil, nil})
	past, inside, future := day+margin, day-margin, ago(-time.Hour)
	keys.handoffKey(t, "used past", live, future, at(ago(past)))
	keys.handoffKey(t, "used inside", live, future, at(ago(inside)))
	keys.handoffKey(t, "expired past", live, ago(past), nil)
	keys.handoffKey(t, "expired inside", live, ago(inside), nil)
	keys.handoffKey(t, "live", live, future, nil)

	result := cleanup(t, kit)

	require.ElementsMatch(t, []string{"used inside", "expired inside", "live"}, keys.left(t, "handoff_keys"))
	require.Equal(t, auth.CleanupResult{HandoffKeys: 2}, result)
}

// The foreign key holds a session while a key of it stays.
func TestCleanupDeletesAHandoffKeyBeforeItsSession(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	sessions, keys := newCleanupRows(kit), newCleanupRows(kit)
	revoked := sessionTimes{"employee", ago(40 * day), nil, at(ago(40 * day))}
	ended := sessions.session(t, "ended", revoked)
	held := sessions.session(t, "held by a young key", revoked)
	keys.handoffKey(t, "old", ended, ago(40*day), nil)
	keys.handoffKey(t, "young", held, ago(-time.Hour), nil)

	result := cleanup(t, kit)

	require.Equal(t, []string{"held by a young key"}, sessions.left(t, "sessions"))
	require.Equal(t, []string{"young"}, keys.left(t, "handoff_keys"))
	require.Equal(t, auth.CleanupResult{HandoffKeys: 1, Sessions: 1}, result)
}

// endedDevices makes n rows that are past their limit.
func endedDevices(t *testing.T, kit *testkit.DB, n int) {
	t.Helper()
	account := newAccount(t, kit, "sri")
	run(t, kit, `INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at, created_at)
		SELECT gen_random_uuid(), $1, sha256(i::text::bytea), 'Laptop', $2, $3 FROM generate_series(1, $4::int) i`,
		account, ago(40*day), ago(400*day), n)
}

func TestCleanupWorksInBatchesEachInItsOwnTransaction(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	endedDevices(t, kit, 2500)
	// The trigger records the size and the transaction of each delete statement.
	run(t, kit, `CREATE TABLE delete_log (tx xid8 NOT NULL, size bigint NOT NULL);
		CREATE FUNCTION log_delete() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER AS $$
		BEGIN INSERT INTO delete_log SELECT pg_current_xact_id(), count(*) FROM gone; RETURN NULL; END $$;
		CREATE TRIGGER log_delete AFTER DELETE ON trusted_devices REFERENCING OLD TABLE AS gone
		FOR EACH STATEMENT EXECUTE FUNCTION log_delete()`)

	result := cleanup(t, kit)

	require.Equal(t, auth.CleanupResult{TrustedDevices: 2500}, result)
	var statements, transactions, largest int
	require.NoError(t, kit.Owner.QueryRow(t.Context(),
		`SELECT count(*), count(DISTINCT tx), max(size) FROM delete_log`).Scan(&statements, &transactions, &largest))
	require.Equal(t, 1000, largest)
	require.Equal(t, 3, statements)
	require.Equal(t, 3, transactions)
}

// J03: River can run a job more than once.
func TestASecondCleanupFindsNothing(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	endedDevices(t, kit, 3)

	require.Equal(t, auth.CleanupResult{TrustedDevices: 3}, cleanup(t, kit))
	require.Equal(t, auth.CleanupResult{}, cleanup(t, kit))
}

// A row that a request holds waits for the next run, so the job never blocks a request and never waits for one.
func TestCleanupSkipsALockedRow(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	endedDevices(t, kit, 2)
	tx, err := kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, tx.Rollback(context.WithoutCancel(t.Context()))) }()
	_, err = tx.Exec(t.Context(), `SELECT 1 FROM trusted_devices LIMIT 1 FOR UPDATE`)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	result, err := newCleanupService(kit).Cleanup(ctx)

	require.NoError(t, err)
	require.Equal(t, auth.CleanupResult{TrustedDevices: 1}, result)
}

// J12: the end of the time limit stops the job with an error, so River tries again.
func TestCleanupStopsWhenItsTimeEnds(t *testing.T) {
	parallel(t)
	kit := testkit.NewDB(t)
	endedDevices(t, kit, 1)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := newCleanupService(kit).Cleanup(ctx)

	require.ErrorIs(t, err, context.Canceled)
}
