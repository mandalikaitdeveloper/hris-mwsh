package migrations_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// workHours is a Jam Tetap with one version and one day, and a Jam Kerja of shifts with one shift. A nil company is a
// shared one (ADR 0032).
type workHours struct {
	company                *uuid.UUID
	fixed, version         uuid.UUID
	rotating, shiftVersion uuid.UUID // the Jam Kerja of shifts, and the version of its shift
	shift                  uuid.UUID
}

const (
	insertHours   = `INSERT INTO work_hours (id, company_id, name, way) VALUES ($1, $2, $3, $4)`
	insertVersion = `INSERT INTO work_hours_versions (id, company_id, work_hours_id, way, weeks, first_monday, target_minutes, valid_from)
		VALUES ($1, $2, $3, $4, $5, $6::text::date, $7, '2027-01-04')`
	insertDay = `INSERT INTO work_hours_days (company_id, version_id, week, weekday, start_time, end_time, break_minutes, place)
		VALUES ($1, $2, 1, 1, '08:00', '17:00', 60, 'wfo')`
	insertShift        = `INSERT INTO work_shifts (id, company_id, work_hours_id, code, name) VALUES ($1, $2, $3, $4, 'Contoh')`
	insertShiftVersion = `INSERT INTO work_shift_versions (id, company_id, shift_id, start_time, end_time, break_minutes, place, valid_from)
		VALUES ($1, $2, $3, '10:00', '18:00', 60, 'wfo', '2027-01-04')`
)

func newWorkHours(t *testing.T, kit *testkit.DB, company *uuid.UUID) workHours {
	t.Helper()
	w := workHours{
		company: company, fixed: uuid.NewV7(), version: uuid.NewV7(), rotating: uuid.NewV7(), shift: uuid.NewV7(), shiftVersion: uuid.NewV7(),
	}
	must(t, kit, insertHours, w.fixed, company, "Kantor", "fixed")
	must(t, kit, insertVersion, w.version, company, w.fixed, "fixed", 1, "2027-01-04", nil)
	must(t, kit, insertDay, company, w.version)
	must(t, kit, insertHours, w.rotating, company, "Toko", "shift")
	must(t, kit, insertVersion, uuid.NewV7(), company, w.rotating, "shift", nil, nil, nil)
	must(t, kit, insertShift, w.shift, company, w.rotating, "PAGI")
	must(t, kit, insertShiftVersion, w.shiftVersion, company, w.shift)
	return w
}

// planned is a Company with an Employee, an Account, a Location, and its own Jam Kerja.
type planned struct {
	company, employee, colleague, account, other uuid.UUID
	location, division, role                     uuid.UUID
	hours                                        workHours
}

func newPlanned(t *testing.T, kit *testkit.DB, code, username, second string) planned {
	t.Helper()
	p := planned{company: newCompany(t, kit, code)}
	p.employee, p.colleague = newEmployee(t, kit, p.company, "0007"), newEmployee(t, kit, p.company, "0008")
	p.account, p.other = newAccount(t, kit, username), newAccount(t, kit, second)
	p.division, p.role = kit.NewDivision(t, p.company), kit.NewCompanyRole(t, p.company)
	require.NoError(t, addLocation(t, kit, p.company, validLocation()))
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM locations WHERE company_id = $1`, p.company).Scan(&p.location))
	p.hours = newWorkHours(t, kit, &p.company)
	return p
}

// inMode runs fn as the application: in the Company, or in the Group mode for nil.
func inMode(t *testing.T, kit *testkit.DB, company *uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	if company == nil {
		return db.InTx(t.Context(), kit.App, fn)
	}
	return db.InCompany(t.Context(), kit.App, *company, fn)
}

// execIn returns the number of changed rows of one statement of the application.
func execIn(t *testing.T, kit *testkit.DB, company *uuid.UUID, sql string, args ...any) (int64, error) {
	t.Helper()
	var count int64
	err := inMode(t, kit, company, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		count = tag.RowsAffected()
		return err
	})
	return count, err
}
