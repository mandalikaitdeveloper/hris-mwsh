# Business Time and History by Date (D18, D19)

The code was compiled and tested on 2026-12-31. `employee_assignments` is an example. Which facts have a history, and who may
change the past, is a
decision of the owner in each design.

## Which type?

| Question | Type | Example |
|---|---|---|
| When did it happen? | instant: `TIMESTAMPTZ` | clock-in, approval |
| On which day does it count? | `DATE`, `localtime.Date` | hire date, leave day, `business_date` |
| When does the plan say? | time of day and the zone of the place | shift start 22:00 |

Zones of Indonesia: WIB is `Asia/Jakarta` (also `Asia/Pontianak`), WITA is `Asia/Makassar`, WIT is `Asia/Jayapura`. Store the IANA
name, never "WIB" or "+7". The
source of the zone is ADR 0014 (proposed).

## `internal/platform/localtime/localtime.go`

```go
// Package localtime holds the calendar date and the only code that turns an instant into a business day (D18).
package localtime

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // a server without zone files still knows every zone

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

// Date is a calendar day without a time and a zone. JSON and SQL read it as 2027-01-31. Use *Date for "no date".
type Date struct {
	year  int
	month time.Month
	day   int
}

// LoadZone reads an IANA name that comes from data. Go accepts "" and "Local" as zones; both would hide a missing value.
func LoadZone(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, errors.New("time zone is not set")
	}
	return time.LoadLocation(name)
}

// DateIn returns the calendar day that a clock in the zone shows at the instant.
func DateIn(instant time.Time, zone *time.Location) Date {
	year, month, day := instant.In(zone).Date()
	return Date{year, month, day}
}

// Parse reads 2027-01-31.
func Parse(text string) (Date, error) {
	t, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return Date{}, errors.New("date is not valid") // the cause quotes the input (S03)
	}
	return DateIn(t, time.UTC), nil
}

// At returns the instant when a clock in the zone shows the time on this day. Hour 24 and more reaches the next day.
func (d Date) At(hour, minute int, zone *time.Location) time.Time {
	return time.Date(d.year, d.month, d.day, hour, minute, 0, 0, zone)
}

// Bounds returns the first instant of the day and of the next one: from <= t AND t < to.
func (d Date) Bounds(zone *time.Location) (from, to time.Time) {
	return d.At(0, 0, zone), d.AddDays(1).At(0, 0, zone)
}

// AddDays moves the date by n days.
func (d Date) AddDays(n int) Date { return DateIn(d.At(0, 0, time.UTC).AddDate(0, 0, n), time.UTC) }

// Compare returns -1, 0, or +1, for slices.SortFunc and a comparison with 0.
func (d Date) Compare(other Date) int { return d.At(0, 0, time.UTC).Compare(other.At(0, 0, time.UTC)) }

func (d Date) String() string { return d.At(0, 0, time.UTC).Format(time.DateOnly) }

// MarshalText serves JSON.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText serves JSON, a path, and a query value.
func (d *Date) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// Schema documents the type as a string of the format date. A field *Date needs the tag nullable:"true": Huma does not
// see that a type with its own schema can be null.
func (Date) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "date"}
}

// ScanDate reads a DATE column. pgx calls it; NULL needs a *Date.
func (d *Date) ScanDate(v pgtype.Date) error {
	if !v.Valid || v.InfinityModifier != pgtype.Finite {
		return fmt.Errorf("date column holds no calendar day (valid: %t)", v.Valid)
	}
	*d = DateIn(v.Time, time.UTC)
	return nil
}

// DateValue writes a DATE parameter.
func (d Date) DateValue() (pgtype.Date, error) {
	return pgtype.Date{Time: d.At(0, 0, time.UTC), Valid: true}, nil
}
```

```go
// The instants of one business day for a query: occurred_at >= @from AND occurred_at < @to
from, to := day.Bounds(zone)

// A night shift from 22:00 to 06:00 belongs to the day of its start.
start, end := day.At(22, 0, zone), day.At(24+6, 0, zone)
```

- Get the clock once per operation (`now := time.Now()`, or `RETURNING occurred_at`), and pass it down. A pure function then has a
  test for each edge (T14).
- The zone of the PostgreSQL session decides about `::date`, `CURRENT_DATE`, and `date_trunc`. So the SQL never makes a day.
- `localtime_test.go`: one instant in three zones, the bounds of a day, a shift over midnight, JSON, a query value, and a `DATE`
  column in three
  session zones.

## A fact with periods

```sql
-- once per database, in its own migration; the owner of the database may create it
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE employee_assignments (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    division_id UUID NOT NULL,
    valid_from  DATE NOT NULL,
    valid_to    DATE, -- the first day that is no longer valid; NULL means "until further notice"
    period      DATERANGE NOT NULL GENERATED ALWAYS AS (daterange(valid_from, valid_to, '[)')) STORED,
    version     INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_assignments_period_ck CHECK (valid_to IS NULL OR valid_to > valid_from),
    CONSTRAINT employee_assignments_overlap_uq UNIQUE (company_id, employee_id, period WITHOUT OVERLAPS),
    CONSTRAINT employee_assignments_employee_fk FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id),
    CONSTRAINT employee_assignments_division_fk FOREIGN KEY (company_id, division_id) REFERENCES divisions (company_id, id)
);
CREATE INDEX employee_assignments_employee_idx ON employee_assignments (company_id, employee_id, valid_from);
CREATE INDEX employee_assignments_division_idx ON employee_assignments (company_id, division_id, valid_from);
-- then the policy block of D16 and the grants

-- name: GetAssignmentOn :one
SELECT id, division_id, valid_from, valid_to, version FROM employee_assignments
WHERE company_id = @company_id AND employee_id = @employee_id
  AND valid_from <= @day AND (valid_to IS NULL OR valid_to > @day);
```

- The constraint refuses an overlap with the code `23P01`; `db.IsConstraint` maps it by its name. Two parallel requests cannot
  both pass.
- Read with the two dates, not with `period @> @day`: a range operator is not an index condition under the policy (D20).
- `sqlc` 1.32 reads this syntax. Name the columns: `SELECT *` would bring the range type into Go.
- Do not copy "the current value" into `employees`: it would need a job at midnight in each zone, and it would be wrong until that
  job ran.

## Changes

| Action | Steps in one transaction |
|---|---|
| New period from a day | lock the employee row (`FOR UPDATE`); set `valid_to = @day` on the period that covers the day; insert the new one with the old `valid_to` |
| End | set `valid_to` |
| Take back a planned change | delete the future row, set the `valid_to` of the row before it again; audit both |
| Correction of a wrong row | `UPDATE` with `version`, its own operation, a reason, and its own key when the past counts for pay |

- The unique constraint checks after each statement. So close the old period before the insert.
- **A posted result keeps its inputs.** A payroll or a balance stores the values or the row ids that it used. A later correction
  then never changes it silently; the difference
  becomes a new entry (S13).
- The module lists who uses the fact. A correction that reaches a closed period is refused or creates a new entry; the owner
  decides which.
- "What did we believe on 5 March?" needs a second time axis (`recorded_at`, rows that are never updated). Add it when an audit or
  a dispute asks that question; the
  audit log answers "who changed it, and when".
