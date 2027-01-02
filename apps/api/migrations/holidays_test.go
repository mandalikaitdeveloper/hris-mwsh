package migrations_test

import (
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/testkit"
)

// violation returns the name of the constraint that refused the statement.
func violation(t *testing.T, err error) string {
	t.Helper()
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok, "want a violation, got %v", err)
	return pgErr.ConstraintName
}

type holiday struct {
	date, kind, source string
	key, sourceDate    any
}

func addHoliday(t *testing.T, kit *testkit.DB, h holiday) (uuid.UUID, error) {
	t.Helper()
	id := uuid.NewV7()
	return id, run(t, kit, `INSERT INTO holidays (id, holiday_date, name, kind, source, source_key, source_date)
		VALUES ($1, $2::text::date, 'Contoh', $3, $4, $5, $6::text::date)`, id, h.date, h.kind, h.source, h.key, h.sourceDate)
}

// BR24, N13: two holidays of a source can share a date.
func TestTheHolidaysOfTheGroupKeepTheirKeys(t *testing.T) {
	kit := testkit.NewDB(t)
	add := func(h holiday) error { _, err := addHoliday(t, kit, h); return err }
	const day = "2027-05-06"
	first := holiday{day, "national", "nager_date", "national 2027 a", day}
	require.NoError(t, add(first))
	require.NoError(t, add(holiday{day, "national", "nager_date", "national 2027 b", day}), "another holiday on the date")
	require.NoError(t, add(holiday{day, "joint_leave", "public_calendar", "joint 2027 a", day}))
	first.date = "2027-05-07"
	requireViolation(t, add(first), "holidays_source_uq")
	manual := holiday{day, "national", "manual", nil, nil}
	require.NoError(t, add(manual))
	requireViolation(t, add(manual), "holidays_date_uq")
	must(t, kit, `UPDATE holidays SET active = false WHERE source = 'manual'`)
	require.NoError(t, add(manual), "the other one is off")

	requireViolation(t, add(holiday{day, "other", "manual", nil, nil}), "holidays_kind_ck")
	requireViolation(t, add(holiday{day, "national", "other", "k", day}), "holidays_source_ck")
	requireViolation(t, add(holiday{day, "national", "manual", "k", day}), "holidays_source_key_ck")
	requireViolation(t, add(holiday{day, "national", "nager_date", nil, day}), "holidays_source_key_ck")
	requireViolation(t, add(holiday{day, "national", "nager_date", "k", nil}), "holidays_source_key_ck")
	requireViolation(t, run(t, kit, `UPDATE holidays SET name = ''`), "holidays_name_ck")
}

// BR25
func TestAHolidayHasOneWaitingChange(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	id, err := addHoliday(t, kit, holiday{"2027-03-10", "national", "nager_date", "k", "2027-03-10"})
	require.NoError(t, err)
	const insert = `INSERT INTO holiday_changes (id, holiday_id, new_date) VALUES ($1, $2, $3::text::date)`
	must(t, kit, insert, uuid.NewV7(), id, "2027-03-11")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), id, nil), "holiday_changes_open_uq")
	requireViolation(t, run(t, kit, `UPDATE holiday_changes SET status = 'accepted'`), "holiday_changes_decision_ck")
	requireViolation(t, run(t, kit, `UPDATE holiday_changes SET decided_by = $1, decided_at = now()`, account), "holiday_changes_decision_ck")
	requireViolation(t, run(t, kit, `UPDATE holiday_changes SET status = 'x'`), "holiday_changes_status_ck")
	must(t, kit, `UPDATE holiday_changes SET status = 'accepted', decided_by = $1, decided_at = now()`, account)
	must(t, kit, insert, uuid.NewV7(), id, nil)
	requireViolation(t, run(t, kit, `DELETE FROM holidays`), "holiday_changes_holiday_id_fk")
}

func TestASourceHasOneRunningSync(t *testing.T) {
	kit := testkit.NewDB(t)
	const insert = `INSERT INTO holiday_syncs (id, source) VALUES ($1, $2)`
	must(t, kit, insert, uuid.NewV7(), "nager_date")
	must(t, kit, insert, uuid.NewV7(), "public_calendar")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "nager_date"), "holiday_syncs_running_uq")
	requireViolation(t, run(t, kit, insert, uuid.NewV7(), "manual"), "holiday_syncs_source_ck")
	requireViolation(t, run(t, kit, `UPDATE holiday_syncs SET outcome = 'succeeded'`), "holiday_syncs_end_ck")
	requireViolation(t, run(t, kit, `UPDATE holiday_syncs SET outcome = 'x', ended_at = now()`), "holiday_syncs_outcome_ck")
	requireViolation(t, run(t, kit, `UPDATE holiday_syncs SET added_count = -1`), "holiday_syncs_counts_ck")
	must(t, kit, `UPDATE holiday_syncs SET outcome = 'failed', ended_at = now(), failure = 'unavailable'`)
	must(t, kit, insert, uuid.NewV7(), "nager_date")
}

// BR26
func TestADecisionOfACompanyFitsItsKind(t *testing.T) {
	kit := testkit.NewDB(t)
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	first, err := addHoliday(t, kit, holiday{"2027-01-05", "national", "manual", nil, nil})
	require.NoError(t, err)
	second, err := addHoliday(t, kit, holiday{"2027-02-05", "joint_leave", "manual", nil, nil})
	require.NoError(t, err)
	add := func(company uuid.UUID, decision string, holiday, date, name any) error {
		return run(t, kit, `INSERT INTO company_holidays (id, company_id, holiday_id, decision, holiday_date, name)
			VALUES ($1, $2, $3, $4, $5::text::date, $6)`, uuid.NewV7(), company, holiday, decision, date, name)
	}
	const date = "2027-01-04"
	for _, wrong := range []struct {
		decision            string
		holiday, date, name any
	}{
		{"moved", first, nil, nil}, {"moved", nil, date, nil}, {"moved", first, date, "X"}, {"off", first, date, nil}, {"off", nil, nil, nil},
		{"working", first, date, nil}, {"working", nil, nil, nil}, {"working", first, nil, "X"}, {"own", first, date, "X"}, {"own", nil, nil, "X"},
		{"own", nil, date, nil}, {"other", first, nil, nil},
	} {
		requireViolation(t, add(ptA, wrong.decision, wrong.holiday, wrong.date, wrong.name), "company_holidays_decision_ck")
	}
	requireViolation(t, add(ptA, "own", nil, date, ""), "company_holidays_name_ck")
	require.NoError(t, add(ptA, "moved", first, date, nil))
	requireViolation(t, add(ptA, "off", first, nil, nil), "company_holidays_holiday_uq")
	requireViolation(t, add(ptA, "own", nil, date, "Contoh"), "company_holidays_date_uq")
	require.NoError(t, add(ptA, "working", second, nil, nil))
	require.NoError(t, add(ptB, "off", first, nil, nil), "another Company decides for itself")
	require.NoError(t, add(ptB, "own", nil, date, "Contoh"))
	requireViolation(t, run(t, kit, `DELETE FROM holidays WHERE id = $1`, first), "company_holidays_holiday_id_fk")
}
