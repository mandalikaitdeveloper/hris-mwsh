package testkit

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

// AuditActions returns the actions that the audit log holds for a record, oldest first.
func (d *DB) AuditActions(t *testing.T, entityID uuid.UUID) []string {
	t.Helper()
	var actions []string
	err := d.Owner.QueryRow(t.Context(), `
		SELECT coalesce(array_agg(action ORDER BY created_at, id), '{}') FROM audit_logs WHERE entity_id = $1`,
		entityID).Scan(&actions)
	require.NoError(t, err)
	return actions
}

// Count returns the result of a count query that a test reads as the owner.
func (d *DB) Count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, d.Owner.QueryRow(t.Context(), sql, args...).Scan(&n))
	return n
}

// WaitForLockWaiters returns when n sessions of this database wait for a lock. A race test holds a row lock,
// starts its calls, waits here, and then releases the lock. So the calls overlap for certain (T07).
func (d *DB) WaitForLockWaiters(t *testing.T, n int) {
	t.Helper()
	require.Eventually(t, func() bool {
		var waiting int
		err := d.Owner.QueryRow(t.Context(), `
			SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting)
		return err == nil && waiting >= n
	}, 10*time.Second, 20*time.Millisecond)
}
