# Schedules (J09)

A schedule inserts a job, and a worker runs it. All schedules are in `internal/app/jobs.go` → `Schedules()`
(`module-jobs.md` shows the file). Every worker process registers the same list. River elects one leader, and only the leader inserts.

| Schedule | Time (UTC) | Work |
|---|---|---|
| `division_retention` (example) | 19:30 daily | archive and purge per Company (D11) |
| `idempotency_keys` | hourly | delete rows older than 24 hours, 1 000 per statement (S11) |
| `<module>_stale_runs` | every 5 minutes | end runs without progress (J11) |

Write the time zone next to the time. 19:30 UTC is 02:30 the next day in Jakarta. A schedule of the business ("every working day at 8")
belongs to the time zone of the Company, and its rule comes from the owner.

## Why `dailyAt`

`river.PeriodicInterval(24 * time.Hour)` starts to count when the process starts. A deploy every day would move the time each day and could
skip the job. `dailyAt` computes the next fixed time. Any type with `Next(time.Time) time.Time` works, so no cron library is needed.

## Rules

- The job is idempotent and catches up by itself: "all rows older than 30 days", never "the rows of yesterday". A leader change can miss
  or repeat a tick.
- It works in batches and stops when a batch is not full. One long statement would hold its locks.
- Company data: the worker loops over the Companies, one transaction for each (ADR 0009). One failure does not stop the others:
  `errors.Join` returns all of them, and the retry repeats the loop.
- For many Companies, let the job insert one job per Company with `InsertManyTx`. Then each one has its own retry.
- Log one line per run with counts and time, without names.

## Tests

- The service method with a time that the test sets back in the database.
- `Next` with a time before, at, and after the fixed hour (`internal/app/jobs_test.go`):

```go
package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDailyScheduleDoesNotMoveWithTheStartOfTheProcess(t *testing.T) {
	daily := dailyAt{Hour: 19, Minute: 30}
	want := time.Date(2027, 1, 5, 19, 30, 0, 0, time.UTC)

	require.Equal(t, want, daily.Next(time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)))
	require.Equal(t, want, daily.Next(time.Date(2027, 1, 5, 19, 29, 59, 0, time.UTC)))
	require.Equal(t, want.AddDate(0, 0, 1), daily.Next(want))
}
```
