package migrations_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// sharedTables are the five tables of ADR 0032 with a change that each one allows its owner.
var sharedTables = map[string]string{
	"work_hours":          "name = name || ' 2'",
	"work_hours_versions": "valid_to = '2030-01-01'",
	"work_hours_days":     "updated_at = now()",
	"work_shifts":         "name = 'Lain'",
	"work_shift_versions": "valid_to = '2030-01-01'",
}

// BR2, AC2, AB1, D16: no filter stands in these statements, so only the policies decide.
func TestACompanyReadsASharedJamKerjaAndNeverChangesIt(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	for _, owner := range []*uuid.UUID{nil, &ptA, &ptB} {
		newWorkHours(t, kit, owner)
	}
	for table, change := range sharedTables {
		t.Run(table, func(t *testing.T) {
			name := pgx.Identifier{table}.Sanitize()
			owners := func(company *uuid.UUID, query string) (found []string) {
				require.NoError(t, inMode(t, kit, company, func(ctx context.Context, tx pgx.Tx) error {
					rows, err := tx.Query(ctx, query)
					require.NoError(t, err)
					found, err = pgx.CollectRows(rows, pgx.RowTo[string])
					return err
				}))
				return found
			}
			read := `SELECT coalesce(company_id::text, 'shared') FROM ` + name
			shared := kit.Count(t, `SELECT count(*) FROM `+name+` WHERE company_id IS NULL`)
			both := append(repeat("shared", shared), repeat(ptA.String(), shared)...)

			require.ElementsMatch(t, both, owners(&ptA, read))
			require.ElementsMatch(t, both, owners(&ptA, read+` FOR SHARE`), "a save locks the shared row that it uses")
			require.ElementsMatch(t, repeat("shared", shared), owners(nil, read), "the Group mode sees no row of a Company")

			_, err := execIn(t, kit, &ptA, `UPDATE `+name+` SET `+change+` WHERE company_id IS NULL`)
			requireCode(t, err, codeDenied)
			_, err = execIn(t, kit, &ptA, `UPDATE `+name+` SET company_id = $1 WHERE company_id IS NULL`, ptA)
			requireCode(t, err, codeDenied)
			_, err = execIn(t, kit, nil, `UPDATE `+name+` SET company_id = $1`, ptA)
			requireCode(t, err, codeDenied)
			count, err := execIn(t, kit, &ptA, `DELETE FROM `+name+` WHERE company_id IS NULL`)
			require.NoError(t, err)
			require.Zero(t, count)
			for _, statement := range []string{`UPDATE ` + name + ` SET ` + change, `DELETE FROM ` + name} {
				count, err = execIn(t, kit, &ptA, statement+` WHERE company_id = '`+ptB.String()+`'`)
				require.NoError(t, err)
				require.Zero(t, count, "another Company")
				count, err = execIn(t, kit, nil, statement+` WHERE company_id IS NOT NULL`)
				require.NoError(t, err)
				require.Zero(t, count, "the Group mode on a Company")
			}
			require.Equal(t, shared, kit.Count(t, `SELECT count(*) FROM `+name+` WHERE company_id IS NULL`))

			for _, owner := range []*uuid.UUID{nil, &ptA} {
				count, err = execIn(t, kit, owner, `UPDATE `+name+` SET `+change+` WHERE company_id IS NOT DISTINCT FROM $1`, owner)
				require.NoError(t, err)
				require.Equal(t, int64(shared), count, "the owner changes its row")
			}
		})
	}
}

func repeat(value string, n int) []string {
	return strings.Fields(strings.Repeat(value+" ", n))
}

func TestEachModeAddsOnlyItsOwnJamKerja(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	add := func(mode, owner *uuid.UUID) error {
		_, err := execIn(t, kit, mode, insertHours, uuid.NewV7(), owner, "Kantor", "fixed")
		return err
	}
	requireCode(t, add(&ptA, nil), codeDenied)
	requireCode(t, add(&ptA, &ptB), codeDenied)
	requireCode(t, add(nil, &ptA), codeDenied)
	require.NoError(t, add(&ptA, &ptA))
	require.NoError(t, add(nil, nil))

	requireViolation(t, add(&ptA, &ptA), "work_hours_name_uq")
	requireViolation(t, add(nil, nil), "work_hours_name_uq")
	require.NoError(t, add(&ptB, &ptB), "the name is free in another Company")
	requireViolation(t, run(t, kit, insertHours, uuid.NewV7(), nil, "KANTOR", "fixed"), "work_hours_name_uq")
}

// ADR 0032: a part has the owner of its parent, also when one of both is shared. The owner of the database passes the
// policies, so here only the trigger refuses.
func TestEachPartHasTheOwnerOfItsJamKerja(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	all := map[string]workHours{"shared": newWorkHours(t, kit, nil), "PTA": newWorkHours(t, kit, &ptA), "PTB": newWorkHours(t, kit, &ptB)}
	for parent, w := range all {
		for child, owner := range all {
			version := uuid.NewV7()
			fresh := uuid.NewV7()
			must(t, kit, insertHours, fresh, w.company, "Baru "+child, "fixed")
			newShift := uuid.NewV7()
			must(t, kit, insertShift, newShift, w.company, w.rotating, "N-"+child)
			freshVersion := uuid.NewV7()
			emptyHours := uuid.NewV7()
			must(t, kit, insertHours, emptyHours, w.company, "Kosong "+child, "fixed")
			must(t, kit, insertVersion, freshVersion, w.company, emptyHours, "fixed", 1, "2027-01-04", nil)
			for constraint, err := range map[string]error{
				"work_hours_versions_owner_ck": run(t, kit, insertVersion, version, owner.company, fresh, "fixed", 1, "2027-01-04", nil),
				"work_hours_days_owner_ck":     run(t, kit, insertDay, owner.company, freshVersion),
				"work_shifts_owner_ck":         run(t, kit, insertShift, uuid.NewV7(), owner.company, w.rotating, "X-"+child),
				"work_shift_versions_owner_ck": run(t, kit, insertShiftVersion, uuid.NewV7(), owner.company, newShift),
			} {
				if parent == child {
					require.NoError(t, err, "%s: %s in %s", constraint, child, parent)
					continue
				}
				requireViolation(t, err, constraint)
			}
		}
	}
}

// The later tables too: whoever points at a table with shared rows needs the trigger in place of the composite key.
func TestEachPointerToASharedTableHasItsTrigger(t *testing.T) {
	kit := testkit.NewDB(t)
	pointers := names(t, kit, `
		SELECT c.conrelid::regclass::text || '.' || a.attname FROM pg_constraint c
		JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
		WHERE c.contype = 'f' AND c.confrelid IN ('work_hours'::regclass, 'work_hours_versions'::regclass, 'work_shifts'::regclass)
		ORDER BY 1`)
	require.Equal(t, []string{
		"schedule_day_changes.new_shift_id", "schedule_day_changes.old_shift_id", "schedule_days.shift_id",
		"schedule_proposal_days.shift_id", "work_hours_days.version_id", "work_hours_defaults.work_hours_id",
		"work_hours_versions.work_hours_id", "work_shift_versions.shift_id", "work_shifts.work_hours_id",
	}, pointers)
	require.Equal(t, pointers, names(t, kit, `
		SELECT t.tgrelid::regclass::text || '.' || split_part(encode(t.tgargs, 'escape'), '\000', 2) FROM pg_trigger t
		WHERE t.tgfoid = 'check_shared_owner'::regproc AND t.tgconstraint <> 0 ORDER BY 1`))
}

// BR2, AB1
func TestThePointerToAnotherCompanyIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newPlanned(t, kit, "PTA", "sri", "ani"), newPlanned(t, kit, "PTB", "bds", "tno")
	shared := newWorkHours(t, kit, nil)
	pointers := map[string]func(w workHours, day string) error{
		"work_hours_defaults_owner_ck": func(w workHours, day string) error {
			return run(t, kit, `INSERT INTO work_hours_defaults (id, company_id, level, employee_id, work_hours_id, valid_from, valid_to)
				VALUES ($1, $2, 'employee', $3, $4, $5::text::date, $5::text::date + 1)`, uuid.NewV7(), a.company, a.employee, w.fixed, day)
		},
		"schedule_days_owner_ck": func(w workHours, day string) error {
			return run(t, kit, `INSERT INTO schedule_days (company_id, employee_id, work_date, value, shift_id)
				VALUES ($1, $2, $3::text::date, 'shift', $4)`, a.company, a.employee, day, w.shift)
		},
		"schedule_day_changes_old_owner_ck": func(w workHours, day string) error {
			return run(t, kit, `INSERT INTO schedule_day_changes (id, company_id, employee_id, work_date, old_value, old_shift_id, changed_by)
				VALUES ($1, $2, $3, $4::text::date, 'shift', $5, $6)`, uuid.NewV7(), a.company, a.employee, day, w.shift, a.account)
		},
		"schedule_day_changes_new_owner_ck": func(w workHours, day string) error {
			return run(t, kit, `INSERT INTO schedule_day_changes (id, company_id, employee_id, work_date, new_value, new_shift_id, changed_by)
				VALUES ($1, $2, $3, $4::text::date, 'shift', $5, $6)`, uuid.NewV7(), a.company, a.employee, day, w.shift, a.account)
		},
		"schedule_proposal_days_owner_ck": func(w workHours, day string) error {
			return addProposalDay(t, kit, a, addProposal(t, kit, a), day, "shift", w.shift)
		},
	}
	for constraint, point := range pointers {
		t.Run(constraint, func(t *testing.T) {
			require.NoError(t, point(a.hours, "2027-02-01"))
			require.NoError(t, point(shared, "2027-02-02"))
			requireViolation(t, point(b.hours, "2027-02-03"), constraint)
		})
	}
	requireViolation(t, run(t, kit, `UPDATE schedule_days SET shift_id = $1 WHERE work_date = '2027-02-01'`, b.hours.shift),
		"schedule_days_owner_ck")
	// The application cannot see the row of PT B, and the answer is the same.
	requireViolation(t, inCompany(t, kit, a.company, `UPDATE schedule_days SET shift_id = $1 WHERE work_date = '2027-02-01'`, b.hours.shift),
		"schedule_days_owner_ck")
}

// BR32: the key refuses, also for a shared one that only a Company uses, which the Group mode cannot see.
func TestAUsedJamKerjaCannotBeDeletedInTheTable(t *testing.T) {
	kit := testkit.NewDB(t)
	a, shared := newPlanned(t, kit, "PTA", "sri", "ani"), newWorkHours(t, kit, nil)
	must(t, kit, `INSERT INTO work_hours_defaults (id, company_id, level, work_hours_id, valid_from) VALUES ($1, $2, 'company', $3, '2027-02-01')`,
		uuid.NewV7(), a.company, shared.fixed)
	must(t, kit, `INSERT INTO schedule_days (company_id, employee_id, work_date, value, shift_id) VALUES ($1, $2, '2027-02-01', 'shift', $3)`,
		a.company, a.employee, shared.shift)

	_, err := execIn(t, kit, nil, `DELETE FROM work_hours WHERE id = $1`, shared.fixed)
	requireViolation(t, err, "work_hours_defaults_work_hours_id_fk")
	_, err = execIn(t, kit, nil, `DELETE FROM work_hours WHERE id = $1`, shared.rotating)
	requireViolation(t, err, "schedule_days_shift_id_fk")

	// An unused one goes with its parts.
	for _, id := range []uuid.UUID{a.hours.fixed, a.hours.rotating} {
		count, err := execIn(t, kit, &a.company, `DELETE FROM work_hours WHERE id = $1`, id)
		require.NoError(t, err)
		require.Equal(t, int64(1), count)
	}
	for table := range sharedTables {
		require.Zero(t, kit.Count(t, `SELECT count(*) FROM `+pgx.Identifier{table}.Sanitize()+` WHERE company_id = $1`, a.company), table)
	}
}

func TestTheWayAndTheStateOfAJamKerjaComeFromAList(t *testing.T) {
	kit := testkit.NewDB(t)
	w := newWorkHours(t, kit, nil)
	requireViolation(t, run(t, kit, insertHours, uuid.NewV7(), nil, "X", "other"), "work_hours_way_ck")
	requireViolation(t, run(t, kit, `UPDATE work_hours SET status = 'x'`), "work_hours_status_ck")
	requireViolation(t, run(t, kit, `UPDATE work_hours SET name = '' WHERE id = $1`, w.fixed), "work_hours_name_ck")
	requireViolation(t, run(t, kit, `UPDATE work_shifts SET status = 'x'`), "work_shifts_status_ck")
	requireViolation(t, run(t, kit, `UPDATE work_shifts SET code = ''`), "work_shifts_code_ck")
	requireViolation(t, run(t, kit, `UPDATE work_shifts SET name = ''`), "work_shifts_name_ck")
	requireViolation(t, run(t, kit, insertShift, uuid.NewV7(), nil, w.rotating, "pagi"), "work_shifts_code_uq")
	// Two shifts change their codes with each other in one statement.
	other := uuid.NewV7()
	must(t, kit, insertShift, other, nil, w.rotating, "SIANG")
	must(t, kit, `UPDATE work_shifts SET code = CASE code WHEN 'PAGI' THEN 'SIANG' ELSE 'PAGI' END WHERE work_hours_id = $1`, w.rotating)
}

// BR3, BR5, BR7
func TestAVersionFitsTheWayOfItsJamKerja(t *testing.T) {
	kit := testkit.NewDB(t)
	hours := map[string]uuid.UUID{"fixed": uuid.NewV7(), "flexible": uuid.NewV7(), "shift": uuid.NewV7()}
	for way, id := range hours {
		must(t, kit, insertHours, id, nil, way, way)
	}
	for _, test := range []struct {
		name, way      string
		weeks          any
		monday, target any
		constraint     string
	}{
		{"one week", "fixed", 1, "2027-01-04", nil, ""},
		{"four weeks", "fixed", 4, "2027-01-04", nil, ""},
		{"no week", "fixed", nil, "2027-01-04", nil, "work_hours_versions_weeks_ck"},
		{"zero weeks", "fixed", 0, "2027-01-04", nil, "work_hours_versions_weeks_ck"},
		{"five weeks", "fixed", 5, "2027-01-04", nil, "work_hours_versions_weeks_ck"},
		{"a Tuesday", "fixed", 2, "2027-01-05", nil, "work_hours_versions_anchor_ck"},
		{"no Monday", "fixed", 2, nil, nil, "work_hours_versions_anchor_ck"},
		{"a target for Jam Tetap", "fixed", 1, "2027-01-04", 480, "work_hours_versions_target_ck"},
		{"a target of a minute", "flexible", nil, nil, 1, ""},
		{"a target of 16 hours", "flexible", nil, nil, 960, ""},
		{"no target", "flexible", nil, nil, nil, "work_hours_versions_target_ck"},
		{"a target of zero", "flexible", nil, nil, 0, "work_hours_versions_target_ck"},
		{"a target above 16 hours", "flexible", nil, nil, 961, "work_hours_versions_target_ck"},
		{"weeks for Bebas", "flexible", 2, nil, 480, "work_hours_versions_weeks_ck"},
		{"a Monday for Bebas", "flexible", nil, "2027-01-04", 480, "work_hours_versions_anchor_ck"},
		{"shifts", "shift", nil, nil, nil, ""},
		{"a target for shifts", "shift", nil, nil, 480, "work_hours_versions_target_ck"},
	} {
		t.Run(test.name, func(t *testing.T) {
			id := uuid.NewV7()
			err := run(t, kit, insertVersion, id, nil, hours[test.way], test.way, test.weeks, test.monday, test.target)
			if test.constraint != "" {
				requireViolation(t, err, test.constraint)
				return
			}
			require.NoError(t, err)
			must(t, kit, `DELETE FROM work_hours_versions WHERE id = $1`, id)
		})
	}
	requireViolation(t, run(t, kit, insertVersion, uuid.NewV7(), nil, hours["fixed"], "shift", nil, nil, nil),
		"work_hours_versions_work_hours_id_way_fk")

	for way, allowed := range map[string]bool{"fixed": true, "flexible": false, "shift": false} {
		id := uuid.NewV7()
		args := map[string][]any{"fixed": {1, "2027-01-04", nil}, "flexible": {nil, nil, 480}, "shift": {nil, nil, nil}}[way]
		must(t, kit, insertVersion, append([]any{id, nil, hours[way], way}, args...)...)
		for minutes, valid := range map[int]bool{0: true, 240: allowed, 1: allowed, -1: false, 241: false} {
			err := run(t, kit, `UPDATE work_hours_versions SET tolerance_minutes = $2 WHERE id = $1`, id, minutes)
			if valid {
				require.NoError(t, err)
				continue
			}
			requireViolation(t, err, "work_hours_versions_tolerance_ck")
		}
	}
}

// BR9, D19: a shared day is an overlap, and the next day is not.
func TestVersionsHaveNoSharedDay(t *testing.T) {
	kit := testkit.NewDB(t)
	w := newWorkHours(t, kit, nil)
	for table, insert := range map[string]string{
		"work_hours_versions": `INSERT INTO work_hours_versions (id, work_hours_id, way, weeks, first_monday, valid_from, valid_to)
			SELECT gen_random_uuid(), work_hours_id, way, weeks, first_monday, $1::text::date, $2::text::date
			FROM work_hours_versions WHERE way = 'fixed' LIMIT 1`,
		"work_shift_versions": `INSERT INTO work_shift_versions (id, shift_id, start_time, end_time, break_minutes, place, valid_from, valid_to)
			SELECT gen_random_uuid(), shift_id, start_time, end_time, break_minutes, place, $1::text::date, $2::text::date
			FROM work_shift_versions LIMIT 1`,
	} {
		requireViolation(t, run(t, kit, insert, "2027-03-01", nil), table+"_span_uq")
		must(t, kit, `UPDATE `+pgx.Identifier{table}.Sanitize()+` SET valid_to = '2027-03-01'`)
		requireViolation(t, run(t, kit, insert, "2027-02-28", nil), table+"_span_uq")
		must(t, kit, insert, "2027-03-01", "2027-03-02")
		requireViolation(t, run(t, kit, insert, "2027-04-01", "2027-04-01"), table+"_period_ck")
		requireViolation(t, run(t, kit, insert, "2027-04-01", "2027-03-31"), table+"_period_ck")
	}
	require.NotEqual(t, w.fixed, w.rotating)
}

// workTime is the part that a weekday, a shift, and a day of the calendar share.
type workTime struct {
	name, start, end string
	nextDay          bool
	pause            int
	place            string
	violation        string // the end of the name of the constraint
}

var workTimes = []workTime{
	{"a day", "08:00", "17:00", false, 60, "wfo", ""},
	{"a night", "22:00", "06:00", true, 0, "wfa", ""},
	{"16 hours", "06:00", "22:00", false, 0, "wfo", ""},
	{"more than 16 hours", "06:00", "22:01", false, 0, "wfo", "hours_ck"},
	{"more than 16 hours over midnight", "14:00", "06:01", true, 0, "wfo", "hours_ck"},
	{"an end before the start", "22:00", "06:00", false, 0, "wfo", "hours_ck"},
	{"an end at the start", "08:00", "08:00", false, 0, "wfo", "hours_ck"},
	{"a later end on the next day", "08:00", "09:00", true, 0, "wfo", "hours_ck"},
	{"a break below the work", "08:00", "09:00", false, 59, "wfo", ""},
	{"a break as long as the work", "08:00", "09:00", false, 60, "wfo", "break_ck"},
	{"a break as long as a night", "22:00", "06:00", true, 480, "wfo", "break_ck"},
	{"a negative break", "08:00", "09:00", false, -1, "wfo", "break_ck"},
	{"another place", "08:00", "17:00", false, 60, "home", "place_ck"},
}

func TestTheHoursTheBreakAndThePlaceHaveTheirLimits(t *testing.T) {
	kit := testkit.NewDB(t)
	a := newPlanned(t, kit, "PTA", "sri", "ani")
	must(t, kit, `INSERT INTO schedule_days (company_id, employee_id, work_date, value, start_time, end_time, break_minutes, place)
		VALUES ($1, $2, '2027-02-01', 'hours', '08:00', '17:00', 60, 'wfo')`, a.company, a.employee)
	proposal := addProposal(t, kit, a)
	must(t, kit, `INSERT INTO schedule_proposal_days (company_id, proposal_id, employee_id, work_date, value, start_time, end_time, break_minutes, place)
		VALUES ($1, $2, $3, '2027-02-01', 'hours', '08:00', '17:00', 60, 'wfo')`, a.company, proposal, a.employee)
	for _, table := range []string{"work_hours_days", "work_shift_versions", "schedule_days", "schedule_proposal_days"} {
		for _, w := range workTimes {
			t.Run(table+", "+w.name, func(t *testing.T) {
				err := run(t, kit, `UPDATE `+pgx.Identifier{table}.Sanitize()+`
					SET start_time = $1::text::time, end_time = $2::text::time, ends_next_day = $3, break_minutes = $4, place = $5`,
					w.start, w.end, w.nextDay, w.pause, w.place)
				if w.violation == "" {
					require.NoError(t, err)
					return
				}
				requireViolation(t, err, table+"_"+w.violation)
			})
		}
	}
	// A working day of Bebas has no hours, so it has no break and no next day (BR5).
	must(t, kit, `UPDATE work_hours_days SET start_time = NULL, end_time = NULL, ends_next_day = false, break_minutes = 0, place = 'wfo'`)
	for statement, constraint := range map[string]string{
		`UPDATE work_hours_days SET start_time = '08:00'`:        "work_hours_days_hours_ck",
		`UPDATE work_hours_days SET end_time = '08:00'`:          "work_hours_days_hours_ck",
		`UPDATE work_hours_days SET ends_next_day = true`:        "work_hours_days_hours_ck",
		`UPDATE work_hours_days SET break_minutes = 30`:          "work_hours_days_break_ck",
		`UPDATE work_hours_days SET week = 0`:                    "work_hours_days_week_ck",
		`UPDATE work_hours_days SET week = 5`:                    "work_hours_days_week_ck",
		`UPDATE work_hours_days SET weekday = 0`:                 "work_hours_days_weekday_ck",
		`UPDATE work_hours_days SET weekday = 8`:                 "work_hours_days_weekday_ck",
		`UPDATE work_shift_versions SET tolerance_minutes = -1`:  "work_shift_versions_tolerance_ck",
		`UPDATE work_shift_versions SET tolerance_minutes = 241`: "work_shift_versions_tolerance_ck",
	} {
		requireViolation(t, run(t, kit, statement), constraint)
	}
}
