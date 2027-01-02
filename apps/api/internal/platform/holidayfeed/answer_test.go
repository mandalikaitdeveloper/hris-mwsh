package holidayfeed_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/holidayfeed"
)

// saved returns an answer of a source, read on 2027-01-02. The calendar holds the entries of 2026 and 2027 only.
func saved(t testing.TB, name string) string {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	return string(body)
}

func askNational(t *testing.T, year int, body string) (holidayfeed.National, error) {
	t.Helper()
	return client(t, serve(t, answer(body)).url).National(t.Context(), year)
}

func askPublic(t *testing.T, year int, body string) (holidayfeed.Public, error) {
	t.Helper()
	return client(t, serve(t, answer(body)).url).Public(t.Context(), year)
}

func date(t *testing.T, text string) time.Time {
	t.Helper()
	day, err := time.Parse(time.DateOnly, text)
	require.NoError(t, err)
	return day
}

// savedYear gives both lists of a year from the saved answers.
func savedYear(t *testing.T, year int) (holidayfeed.National, holidayfeed.Public, []holidayfeed.Day) {
	t.Helper()
	national, err := askNational(t, year, saved(t, fmt.Sprintf("national-%d.json", year)))
	require.NoError(t, err)
	public, err := askPublic(t, year, saved(t, "calendar.ics"))
	require.NoError(t, err)
	joint, err := holidayfeed.JointLeave(national, public)
	require.NoError(t, err)
	return national, public, joint
}

func dates(days []holidayfeed.Day) []string {
	list := make([]string, len(days))
	for i, day := range days {
		list[i] = day.Date.Format("01-02")
	}
	return list
}

// BR24, AC23: the joint decree for 2027 has 18 holidays and 8 days of cuti bersama (README, Codebase findings).
func TestTheYear2027Has18HolidaysAnd8JointLeaveDays(t *testing.T) {
	national, public, joint := savedYear(t, 2027)

	require.Equal(t, 2027, national.Year)
	require.Equal(t, []string{
		"01-01", "01-05", "02-06", "03-08", "03-10", "03-11", "03-26", "03-28", "05-01", "05-06", "05-17", "05-20", "06-01",
		"06-06", "08-15", "08-17", "12-25", "12-26",
	}, dates(national.Days))
	require.Len(t, public.Days, 24)
	// Two of the eight names do not say "Cuti Bersama", so the name is no rule.
	require.Equal(t, []holidayfeed.Day{
		{date(t, "2027-02-05"), "Cuti Bersama Tahun Baru Imlek", "joint_leave/2027/cuti-bersama-tahun-baru-imlek"},
		{date(t, "2027-03-09"), "Cuti Bersama Idul Fitri", "joint_leave/2027/cuti-bersama-idul-fitri"},
		{date(t, "2027-03-12"), "Cuti Bersama Idul Fitri", "joint_leave/2027/cuti-bersama-idul-fitri/2"},
		{date(t, "2027-03-15"), "Cuti Bersama Idul Fitri", "joint_leave/2027/cuti-bersama-idul-fitri/3"},
		{date(t, "2027-03-25"), "Joint Holiday for Good Friday", "joint_leave/2027/joint-holiday-for-good-friday"},
		{date(t, "2027-05-18"), "Idul Adha (Lebaran Haji)", "joint_leave/2027/idul-adha-lebaran-haji"},
		{date(t, "2027-05-19"), "Cuti Bersama Waisak", "joint_leave/2027/cuti-bersama-waisak"},
		{date(t, "2027-12-24"), "Cuti Bersama Natal (Malam Natal)", "joint_leave/2027/cuti-bersama-natal-malam-natal"},
	}, joint)
}

func TestTheYear2026Has17HolidaysAnd8JointLeaveDays(t *testing.T) {
	national, _, joint := savedYear(t, 2026)

	require.Len(t, national.Days, 17)
	require.Equal(t, []string{"02-16", "03-18", "03-20", "03-23", "03-24", "05-15", "05-28", "12-24"}, dates(joint))
}

// A holiday can come twice in one year, and each one needs its own key.
func TestTheSecondDayOfANameHasANumberInItsKey(t *testing.T) {
	national, _, _ := savedYear(t, 2027)

	keys := map[string]string{}
	for _, day := range national.Days {
		keys[day.Key] = day.Date.Format(time.DateOnly)
	}
	require.Len(t, keys, 18)
	require.Equal(t, "2027-01-05", keys["national/2027/isra-mikraj-nabi-muhammad-saw"])
	require.Equal(t, "2027-12-26", keys["national/2027/isra-mikraj-nabi-muhammad-saw/2"])
}

// holiday is one entry of the national source.
type holiday struct {
	Date      string   `json:"date"`
	LocalName string   `json:"localName"`
	Global    bool     `json:"global"`
	Types     []string `json:"types"`
}

func entry(date, name string) holiday { return holiday{date, name, true, []string{"Public"}} }

func nationalBody(t *testing.T, entries ...holiday) string {
	t.Helper()
	body, err := json.Marshal(entries)
	require.NoError(t, err)
	return string(body)
}

const publicText = "Hari libur nasional"

// event is one entry of the calendar. end is the first day after it.
func event(start, end, name, description string) string {
	return "BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:" + start + "\r\nDTEND;VALUE=DATE:" + end +
		"\r\nDESCRIPTION:" + description + "\r\nSUMMARY:" + name + "\r\nEND:VEVENT\r\n"
}

func calendarBody(events ...string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" + strings.Join(events, "") + "END:VCALENDAR\r\n"
}

// many returns n days of 2027, one after the other.
func many(t *testing.T, n int) (national []holiday, events []string) {
	t.Helper()
	for i := range n {
		day := date(t, "2027-01-01").AddDate(0, 0, i)
		name := fmt.Sprintf("Libur %d", i)
		national = append(national, entry(day.Format(time.DateOnly), name))
		events = append(events, event(day.Format("20060102"), day.AddDate(0, 0, 1).Format("20060102"), name, publicText))
	}
	return national, events
}

// AB6, S23: one wrong day refuses the whole answer, so no part of it reaches the list.
func TestAFalseAnswerIsRefusedAsAWhole(t *testing.T) {
	good := entry("2027-01-01", "Tahun Baru")
	goodEvent := event("20270101", "20270102", "Tahun Baru", publicText)
	tooMany, tooManyEvents := many(t, 41)
	long := strings.Repeat("a", 201)

	for name, test := range map[string]struct{ body, cause string }{
		"41 days":              {nationalBody(t, tooMany...), "more than 40 days"},
		"another year":         {nationalBody(t, good, entry("2028-01-01", "Tahun Baru")), "day of another year"},
		"one day twice":        {nationalBody(t, good, entry("2027-01-01", "TAHUN  baru")), "one day twice"},
		"a huge body":          {nationalBody(t, good) + strings.Repeat(" ", 512<<10), "answer too large"},
		"no day":               {"[]", "no day of the year"},
		"no list":              {"null", "no day of the year"},
		"no JSON":              {"<html></html>", "answer not readable"},
		"no date":              {nationalBody(t, good, entry("besok", "Libur")), "answer not readable"},
		"a date that is none":  {nationalBody(t, good, entry("2027-02-30", "Libur")), "answer not readable"},
		"no name":              {nationalBody(t, good, entry("2027-02-01", " ")), "name not usable"},
		"a long name":          {nationalBody(t, good, entry("2027-02-01", long)), "name not usable"},
		"a line break in name": {nationalBody(t, good, entry("2027-02-01", "Libur\nlain")), "name not usable"},
	} {
		t.Run("national, "+name, func(t *testing.T) {
			found, err := askNational(t, 2027, test.body)
			require.ErrorIs(t, err, holidayfeed.ErrRefused)
			require.ErrorContains(t, err, test.cause)
			require.Zero(t, found)
		})
	}
	for name, test := range map[string]struct{ body, cause string }{
		"41 days":             {calendarBody(tooManyEvents...), "more than 40 days"},
		"one day twice":       {calendarBody(goodEvent, goodEvent), "one day twice"},
		"a huge body":         {calendarBody(goodEvent) + strings.Repeat("\r\n", 256<<10), "answer too large"},
		"no day":              {calendarBody(event("20270102", "20270103", "Perayaan", "Perayaan")), "no day of the year"},
		"no calendar":         {"<html></html>", "answer not readable"},
		"a cut answer":        {strings.TrimSuffix(calendarBody(goodEvent), "END:VCALENDAR\r\n"), "answer not readable"},
		"no date":             {calendarBody(goodEvent, event("besok", "20270203", "Libur", publicText)), "answer not readable"},
		"several days in one": {calendarBody(goodEvent, event("20270201", "20270204", "Libur", publicText)), "entry of several days"},
		"no name":             {calendarBody(goodEvent, event("20270201", "20270202", "", publicText)), "name not usable"},
		"a broken letter":     {calendarBody(goodEvent, event("20270201", "20270202", "Libur \xff", publicText)), "name not usable"},
	} {
		t.Run("calendar, "+name, func(t *testing.T) {
			found, err := askPublic(t, 2027, test.body)
			require.ErrorIs(t, err, holidayfeed.ErrRefused)
			require.ErrorContains(t, err, test.cause)
			require.Zero(t, found)
		})
	}
}

func TestAnAnswerAtItsLimitsIsAccepted(t *testing.T) {
	entries, events := many(t, 40)
	entries[0].LocalName = strings.Repeat("é", 200)
	body := nationalBody(t, entries...)
	national, err := askNational(t, 2027, body+strings.Repeat(" ", 512<<10-len(body)))
	require.NoError(t, err)
	require.Len(t, national.Days, 40)

	public, err := askPublic(t, 2027, calendarBody(events...))
	require.NoError(t, err)
	require.Len(t, public.Days, 40)
}

// A day of one province, or a day that only banks or schools take, is no national holiday.
func TestOnlyPublicDaysOfTheWholeCountryAreNational(t *testing.T) {
	national, err := askNational(t, 2027, nationalBody(t,
		entry("2027-01-01", "Tahun Baru"),
		holiday{"2027-02-01", "Libur Daerah", false, []string{"Public"}},
		holiday{"2027-02-02", "Peringatan", true, []string{"Observance"}},
	))

	require.NoError(t, err)
	require.Equal(t, []string{"01-01"}, dates(national.Days))
}

// flow.md: entries of other years are left out before the checks, and a celebration is no public holiday.
func TestTheCalendarKeepsThePublicHolidaysOfTheYear(t *testing.T) {
	_, others := many(t, 40)
	for i := range others {
		others[i] = strings.ReplaceAll(others[i], ":2027", ":2026")
	}
	public, err := askPublic(t, 2027, calendarBody(append(others,
		event("20271224", "20271225", "Cuti Bersama\\, Na\r\n tal", publicText),
		event("20270105", "20270106", "Isra Mikraj (belum pasti)", publicText+"\\nTanggal bersifat tent\r\n atif"),
		event("20270209", "20270210", "1 Ramadan", "Perayaan\\nHari libur nasional"),
	)...))

	require.NoError(t, err)
	require.Equal(t, holidayfeed.Public{Year: 2027, Days: []holidayfeed.PublicDay{
		{Date: date(t, "2027-01-05"), Name: "Isra Mikraj (belum pasti)"},
		{Date: date(t, "2027-12-24"), Name: "Cuti Bersama, Natal"},
	}}, public)
}

// The calendar drops "(belum pasti)" once a date is sure. The day must stay the same one.
func TestAKeyStaysWhenADateBecomesSure(t *testing.T) {
	national := holidayfeed.National{Year: 2027, Days: []holidayfeed.Day{{Date: date(t, "2027-01-01")}}}
	key := func(name string) string {
		joint, err := holidayfeed.JointLeave(national, holidayfeed.Public{
			Year: 2027, Days: []holidayfeed.PublicDay{{Date: date(t, "2027-03-09"), Name: name}},
		})
		require.NoError(t, err)
		require.Len(t, joint, 1)
		return joint[0].Key
	}

	require.Equal(t, key("Cuti Bersama Idul Fitri"), key("Cuti Bersama Idul Fitri (belum pasti)"))
}

// Without the national holidays of the same year, each public holiday would look like cuti bersama.
func TestJointLeaveNeedsTheNationalHolidaysOfTheYear(t *testing.T) {
	national, public, _ := savedYear(t, 2027)
	national.Year = 2026
	for _, wrong := range []holidayfeed.National{{}, {Year: 2027}, national} {
		joint, err := holidayfeed.JointLeave(wrong, public)
		require.ErrorIs(t, err, holidayfeed.ErrRefused)
		require.Empty(t, joint)
	}
}
