package migrations_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

func addProposal(t *testing.T, kit *testkit.DB, p planned) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	must(t, kit, `INSERT INTO schedule_proposals (id, company_id, employee_id, kind, reason, proposed_by) VALUES ($1, $2, $3, 'days', 'Contoh', $4)`,
		id, p.company, p.employee, p.account)
	return id
}

func addProposalDay(t *testing.T, kit *testkit.DB, p planned, proposal uuid.UUID, day, value string, shift any) error {
	t.Helper()
	return run(t, kit, `INSERT INTO schedule_proposal_days (company_id, proposal_id, employee_id, work_date, value, shift_id)
		VALUES ($1, $2, $3, $4::text::date, $5, $6)`, p.company, proposal, p.employee, day, value, shift)
}

var scheduleTables = []string{
	"work_hours_defaults", "schedule_days", "schedule_day_changes", "schedule_proposals", "schedule_proposal_days", "location_opening_hours",
	"schedule_settings", "company_holidays",
}

// S09, D16: no filter stands in these queries, so only the policy hides the other Company.
func TestEachScheduleTableShowsOneCompanyOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newPlanned(t, kit, "PTA", "sri", "ani"), newPlanned(t, kit, "PTB", "bds", "tno")
	for _, p := range []planned{a, b} {
		must(t, kit, `INSERT INTO work_hours_defaults (id, company_id, level, work_hours_id, valid_from) VALUES ($1, $2, 'company', $3, '2027-02-01')`,
			uuid.NewV7(), p.company, p.hours.fixed)
		must(t, kit, `INSERT INTO schedule_days (company_id, employee_id, work_date, value) VALUES ($1, $2, '2027-02-01', 'off')`, p.company, p.employee)
		must(t, kit, `INSERT INTO schedule_day_changes (id, company_id, employee_id, work_date, new_value, changed_by)
			VALUES ($1, $2, $3, '2027-02-01', 'off', $4)`, uuid.NewV7(), p.company, p.employee, p.account)
		require.NoError(t, addProposalDay(t, kit, p, addProposal(t, kit, p), "2027-02-01", "off", nil))
		must(t, kit, `INSERT INTO location_opening_hours (company_id, location_id, weekday, opens_at, closes_at) VALUES ($1, $2, 1, '10:00', '22:00')`,
			p.company, p.location)
		must(t, kit, `INSERT INTO schedule_settings (company_id) VALUES ($1)`, p.company)
		must(t, kit, `INSERT INTO company_holidays (id, company_id, decision, holiday_date, name) VALUES ($1, $2, 'own', '2027-02-02', 'Contoh')`,
			uuid.NewV7(), p.company)
	}
	for _, table := range scheduleTables {
		t.Run(table, func(t *testing.T) {
			name := pgx.Identifier{table}.Sanitize()
			for _, state := range []struct {
				company *uuid.UUID
				want    []uuid.UUID
			}{{&a.company, []uuid.UUID{a.company}}, {&b.company, []uuid.UUID{b.company}}, {nil, nil}} {
				require.NoError(t, inMode(t, kit, state.company, func(ctx context.Context, tx pgx.Tx) error {
					rows, err := tx.Query(ctx, `SELECT company_id FROM `+name)
					require.NoError(t, err)
					found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
					require.ElementsMatch(t, state.want, found)
					return err
				}))
			}
		})
	}
	_, err := execIn(t, kit, &a.company, `INSERT INTO schedule_settings (company_id) VALUES ($1)`, newCompany(t, kit, "PTC"))
	requireCode(t, err, codeDenied)
}

// BR10: a level has exactly its own target, and the target belongs to the Company.
func TestALevelHasItsOwnTarget(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newPlanned(t, kit, "PTA", "sri", "ani"), newPlanned(t, kit, "PTB", "bds", "tno")
	type target struct{ division, kind, role, employee any }
	add := func(level string, to target, from, until any) error {
		return run(t, kit, `INSERT INTO work_hours_defaults
			(id, company_id, level, division_id, location_kind, role_id, employee_id, work_hours_id, valid_from, valid_to)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::text::date, $10::text::date)`,
			uuid.NewV7(), a.company, level, to.division, to.kind, to.role, to.employee, a.hours.fixed, from, until)
	}
	own := map[string]target{
		"company": {}, "division": {division: a.division}, "location_kind": {kind: "store"}, "role": {role: a.role}, "employee": {employee: a.employee},
	}
	for level := range own {
		for of, to := range own {
			if level == of {
				continue
			}
			requireViolation(t, add(level, to, "2027-02-01", nil), "work_hours_defaults_target_ck")
		}
	}
	requireViolation(t, add("role", target{role: a.role, employee: a.employee}, "2027-02-01", nil), "work_hours_defaults_target_ck")
	requireViolation(t, add("team", target{}, "2027-02-01", nil), "work_hours_defaults_level_ck")
	requireViolation(t, add("location_kind", target{kind: "shop"}, "2027-02-01", nil), "work_hours_defaults_location_kind_ck")
	requireViolation(t, add("division", target{division: b.division}, "2027-02-01", nil), "work_hours_defaults_company_id_division_id_fk")
	requireViolation(t, add("role", target{role: b.role}, "2027-02-01", nil), "work_hours_defaults_company_id_role_id_fk")
	requireViolation(t, add("employee", target{employee: b.employee}, "2027-02-01", nil), "work_hours_defaults_company_id_employee_id_fk")

	// D19: one value per level and target on a day.
	for level, to := range own {
		require.NoError(t, add(level, to, "2027-02-01", "2027-03-01"), level)
		requireViolation(t, add(level, to, "2027-02-28", nil), "work_hours_defaults_span_ex")
		require.NoError(t, add(level, to, "2027-03-01", nil), level)
		requireViolation(t, add(level, to, "2026-01-01", "2026-01-01"), "work_hours_defaults_period_ck")
	}
	require.NoError(t, add("location_kind", target{kind: "office"}, "2027-02-01", nil), "another target")
	require.NoError(t, add("employee", target{employee: a.colleague}, "2027-02-01", nil), "another target")
}

// dayValue holds the columns of a value. A nil is NULL.
type dayValue struct {
	name, value              string
	shift, start, end, pause any
	place                    any
	valid                    bool
}

// BR13
func TestAValueOfTheCalendarHoldsItsOwnFieldsOnly(t *testing.T) {
	kit := testkit.NewDB(t)
	a := newPlanned(t, kit, "PTA", "sri", "ani")
	shift := a.hours.shift
	values := []dayValue{
		{name: "a shift", value: "shift", shift: shift, valid: true},
		{name: "a shift with a place", value: "shift", shift: shift, place: "wfa", valid: true},
		{name: "no shift", value: "shift"},
		{name: "a shift with hours", value: "shift", shift: shift, start: "08:00", end: "17:00", pause: 0},
		{name: "a shift with a break", value: "shift", shift: shift, pause: 30},
		{name: "hours", value: "hours", start: "08:00", end: "17:00", pause: 0, place: "wfo", valid: true},
		{name: "hours without a place", value: "hours", start: "08:00", end: "17:00", pause: 0},
		{name: "hours without a break", value: "hours", start: "08:00", end: "17:00", place: "wfo"},
		{name: "hours without an end", value: "hours", start: "08:00", pause: 0, place: "wfo"},
		{name: "hours with a shift", value: "hours", shift: shift, start: "08:00", end: "17:00", pause: 0, place: "wfo"},
		{name: "a day off", value: "off", valid: true},
		{name: "a day off with a place", value: "off", place: "wfo"},
		{name: "a day off with a shift", value: "off", shift: shift},
		{name: "a place", value: "place", place: "wfa", valid: true},
		{name: "no place", value: "place"},
		{name: "a place with a shift", value: "place", shift: shift, place: "wfa"},
		{name: "another value", value: "other"},
	}
	proposal := addProposal(t, kit, a)
	tables := map[string]func(v dayValue) error{
		"schedule_days": func(v dayValue) error {
			return run(t, kit, `INSERT INTO schedule_days
				(company_id, employee_id, work_date, value, shift_id, start_time, end_time, break_minutes, place)
				VALUES ($1, $2, '2027-02-01', $3, $4, $5::text::time, $6::text::time, $7, $8)`,
				a.company, a.employee, v.value, v.shift, v.start, v.end, v.pause, v.place)
		},
		"schedule_proposal_days": func(v dayValue) error {
			return run(t, kit, `INSERT INTO schedule_proposal_days
				(company_id, proposal_id, employee_id, work_date, value, shift_id, start_time, end_time, break_minutes, place)
				VALUES ($1, $2, $3, '2027-02-01', $4, $5, $6::text::time, $7::text::time, $8, $9)`,
				a.company, proposal, a.employee, v.value, v.shift, v.start, v.end, v.pause, v.place)
		},
	}
	for table, add := range tables {
		for _, v := range values {
			t.Run(table+", "+v.name, func(t *testing.T) {
				err := add(v)
				if !v.valid {
					pgErr := violation(t, err)
					// Hours without an end break both rules.
					require.Contains(t, []string{table + "_value_ck", table + "_hours_ck"}, pgErr)
					return
				}
				require.NoError(t, err)
				must(t, kit, `DELETE FROM `+pgx.Identifier{table}.Sanitize())
			})
		}
	}
	// "Ikut Jam Kerja" removes the value: a proposal can ask for it, and no day stores it.
	requireViolation(t, tables["schedule_days"](dayValue{value: "default"}), "schedule_days_value_ck")
	require.NoError(t, tables["schedule_proposal_days"](dayValue{value: "default"}))
	requireViolation(t, run(t, kit, `UPDATE schedule_proposal_days SET place = 'wfo'`), "schedule_proposal_days_value_ck")
}

// BR13, D12: the key is the last judge of two parallel saves.
func TestAPersonHasOneValuePerDayInTheTable(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newPlanned(t, kit, "PTA", "sri", "ani"), newPlanned(t, kit, "PTB", "bds", "tno")
	const insert = `INSERT INTO schedule_days (company_id, employee_id, work_date, value) VALUES ($1, $2, '2027-02-01', 'off')`
	must(t, kit, insert, a.company, a.employee)
	must(t, kit, insert, a.company, a.colleague)
	requireViolation(t, run(t, kit, insert, a.company, a.employee), "schedule_days_pk")
	requireViolation(t, run(t, kit, insert, a.company, b.employee), "schedule_days_company_id_employee_id_fk")
}

// The history keeps its rows: the application adds one, and only the job of the erasure takes it away.
func TestTheHistoryOfADayCannotChange(t *testing.T) {
	kit := testkit.NewDB(t)
	a := newPlanned(t, kit, "PTA", "sri", "ani")
	add := func(old, next, reason, approver any) error {
		_, err := execIn(t, kit, &a.company, `INSERT INTO schedule_day_changes
			(id, company_id, employee_id, work_date, old_value, new_value, reason, changed_by, approved_by)
			VALUES ($1, $2, $3, '2027-02-01', $4, $5, $6, $7, $8)`, uuid.NewV7(), a.company, a.employee, old, next, reason, a.account, approver)
		return err
	}
	require.NoError(t, add(nil, "off", nil, nil))
	require.NoError(t, add("off", nil, "Contoh", a.other))
	requireViolation(t, add("default", "off", nil, nil), "schedule_day_changes_old_value_ck")
	requireViolation(t, add("off", "default", nil, nil), "schedule_day_changes_new_value_ck")
	requireViolation(t, add(nil, "off", "", nil), "schedule_day_changes_reason_ck")
	requireViolation(t, add(nil, "off", text(501), nil), "schedule_day_changes_reason_ck")
	requireViolation(t, add(nil, "off", "Contoh", a.account), "schedule_day_changes_approver_ck")
	_, err := execIn(t, kit, &a.company, `UPDATE schedule_day_changes SET reason = 'Lain'`)
	requireCode(t, err, codeDenied)
}

// BR19, BR35, AC34
func TestAProposalHasOneDecisionOfAnotherPerson(t *testing.T) {
	kit := testkit.NewDB(t)
	a := newPlanned(t, kit, "PTA", "sri", "ani")
	id := addProposal(t, kit, a)
	decide := func(status string, by, at, reason any) error {
		return run(t, kit, `UPDATE schedule_proposals SET status = $2, decided_by = $3, decided_at = $4::text::timestamptz, decision_reason = $5
			WHERE id = $1`, id, status, by, at, reason)
	}
	const now = "2027-02-01T00:00:00Z"
	for _, test := range []struct {
		name, status   string
		by, at, reason any
		constraint     string
	}{
		{"approved", "approved", a.other, now, nil, ""},
		{"rejected", "rejected", a.other, now, "Contoh", ""},
		{"withdrawn", "withdrawn", nil, now, nil, ""},
		{"open", "open", nil, nil, nil, ""},
		{"approved by the proposer", "approved", a.account, now, nil, "schedule_proposals_decider_ck"},
		{"rejected by the proposer", "rejected", a.account, now, "Contoh", "schedule_proposals_decider_ck"},
		{"approved by nobody", "approved", nil, now, nil, "schedule_proposals_decision_ck"},
		{"approved without a time", "approved", a.other, nil, nil, "schedule_proposals_decision_ck"},
		{"rejected without a reason", "rejected", a.other, now, nil, "schedule_proposals_decision_ck"},
		{"open with a decider", "open", a.other, nil, nil, "schedule_proposals_decision_ck"},
		{"open with a time", "open", nil, now, nil, "schedule_proposals_decision_ck"},
		{"withdrawn without a time", "withdrawn", nil, nil, nil, "schedule_proposals_decision_ck"},
		{"another status", "other", nil, nil, nil, "schedule_proposals_status_ck"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := decide(test.status, test.by, test.at, test.reason)
			if test.constraint == "" {
				require.NoError(t, err)
				return
			}
			requireViolation(t, err, test.constraint)
		})
	}
	requireViolation(t, run(t, kit, `UPDATE schedule_proposals SET reason = ''`), "schedule_proposals_reason_ck")
	requireViolation(t, run(t, kit, `UPDATE schedule_proposals SET kind = 'x'`), "schedule_proposals_kind_ck")
}

// BR35: the status of a proposal reaches its days, so one person and day is open once.
func TestAPersonAndDayHasOneOpenProposal(t *testing.T) {
	kit := testkit.NewDB(t)
	a := newPlanned(t, kit, "PTA", "sri", "ani")
	first, second := addProposal(t, kit, a), addProposal(t, kit, a)
	require.NoError(t, addProposalDay(t, kit, a, first, "2027-02-01", "off", nil))
	requireViolation(t, addProposalDay(t, kit, a, first, "2027-02-01", "off", nil), "schedule_proposal_days_pk")
	requireViolation(t, addProposalDay(t, kit, a, second, "2027-02-01", "off", nil), "schedule_proposals_open_uq")
	require.NoError(t, addProposalDay(t, kit, a, second, "2027-02-02", "off", nil))

	count, err := execIn(t, kit, &a.company, `UPDATE schedule_proposals SET status = 'withdrawn', decided_at = now() WHERE id = $1`, first)
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM schedule_proposal_days WHERE proposal_id = $1 AND status = 'withdrawn'`, first))
	require.NoError(t, addProposalDay(t, kit, a, second, "2027-02-01", "off", nil))
	requireViolation(t, run(t, kit, `UPDATE schedule_proposals SET status = 'open', decided_at = NULL WHERE id = $1`, first), "schedule_proposals_open_uq")
	// Nobody writes the copy alone.
	requireViolation(t, run(t, kit, `UPDATE schedule_proposal_days SET status = 'open' WHERE proposal_id = $1 AND status = 'withdrawn'`, first),
		"schedule_proposals_open_uq")
	requireViolation(t, run(t, kit, `UPDATE schedule_proposal_days SET status = 'approved' WHERE proposal_id = $1`, first),
		"schedule_proposal_days_company_id_proposal_id_status_fk")
}

// BR30, BR34
func TestTheOpeningHoursAndTheRestHaveTheirLimits(t *testing.T) {
	kit := testkit.NewDB(t)
	a, b := newPlanned(t, kit, "PTA", "sri", "ani"), newPlanned(t, kit, "PTB", "bds", "tno")
	open := func(location uuid.UUID, weekday int, from, until string, nextDay bool) error {
		return run(t, kit, `INSERT INTO location_opening_hours (company_id, location_id, weekday, opens_at, closes_at, closes_next_day)
			VALUES ($1, $2, $3, $4::text::time, $5::text::time, $6)`, a.company, location, weekday, from, until, nextDay)
	}
	require.NoError(t, open(a.location, 1, "10:00", "22:00", false))
	require.NoError(t, open(a.location, 2, "18:00", "02:00", true))
	require.NoError(t, open(a.location, 7, "00:00", "00:00", true), "the whole day")
	requireViolation(t, open(a.location, 1, "10:00", "22:00", false), "location_opening_hours_pk")
	requireViolation(t, open(a.location, 3, "22:00", "10:00", false), "location_opening_hours_hours_ck")
	requireViolation(t, open(a.location, 3, "10:00", "10:00", false), "location_opening_hours_hours_ck")
	requireViolation(t, open(a.location, 3, "10:00", "11:00", true), "location_opening_hours_hours_ck")
	requireViolation(t, open(a.location, 0, "10:00", "22:00", false), "location_opening_hours_weekday_ck")
	requireViolation(t, open(a.location, 8, "10:00", "22:00", false), "location_opening_hours_weekday_ck")
	requireViolation(t, open(b.location, 3, "10:00", "22:00", false), "location_opening_hours_company_id_location_id_fk")

	must(t, kit, `INSERT INTO schedule_settings (company_id) VALUES ($1)`, a.company)
	require.Equal(t, 11, kit.Count(t, `SELECT rest_hours FROM schedule_settings`))
	for hours, valid := range map[int]bool{0: true, 24: true, -1: false, 25: false} {
		err := run(t, kit, `UPDATE schedule_settings SET rest_hours = $1`, hours)
		if valid {
			require.NoError(t, err)
			continue
		}
		requireViolation(t, err, "schedule_settings_rest_ck")
	}
}

// D02: an index for the calendar of a Company, its history, and its open proposals.
func TestTheReadsOfTheScheduleHaveTheirIndexes(t *testing.T) {
	kit := testkit.NewDB(t)
	require.Equal(t, []string{
		"schedule_day_changes (company_id, employee_id, id)", "schedule_day_changes (company_id, work_date)",
		"schedule_days (company_id, work_date)", "schedule_proposals (company_id, status, created_at)",
	}, names(t, kit, `
		SELECT tablename || ' ' || substring(indexdef FROM '\(.*\)') FROM pg_indexes
		WHERE indexname IN ('schedule_day_changes_company_id_employee_id_id_idx', 'schedule_day_changes_company_id_work_date_idx',
			'schedule_days_company_id_work_date_idx', 'schedule_proposals_company_id_status_created_at_idx') ORDER BY 1`))
}

// D01: the way down takes each table and the function away; a second up gives the same schema.
func TestTheMigrationsOfTheScheduleGoDownAndUpAgain(t *testing.T) {
	kit := testkit.NewDB(t)
	provider := newProvider(t, kit)
	const beforeTheSchedule = 20270102999999
	latest := catalog(t, kit)

	_, err := provider.DownTo(context.WithoutCancel(t.Context()), beforeTheSchedule)
	require.NoError(t, err)
	require.Empty(t, names(t, kit, `
		SELECT relname FROM pg_class WHERE relnamespace = 'public'::regnamespace
			AND relname ~ '^(work_hours|work_shift|schedule_|location_opening|holiday|company_holiday)'
		UNION ALL SELECT proname FROM pg_proc WHERE proname = 'check_shared_owner'`))

	_, err = provider.Up(t.Context())
	require.NoError(t, err)
	require.Equal(t, latest, catalog(t, kit))
}
