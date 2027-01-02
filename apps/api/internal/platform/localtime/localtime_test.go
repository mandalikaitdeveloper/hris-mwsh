package localtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/localtime"
	"hris/api/internal/platform/testkit"
)

const (
	wib  = "Asia/Jakarta"
	wita = "Asia/Makassar"
	wit  = "Asia/Jayapura"
)

func date(t *testing.T, text string) localtime.Date {
	t.Helper()
	day, err := localtime.Parse(text)
	require.NoError(t, err)
	return day
}

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loaded, err := localtime.LoadZone(name)
	require.NoError(t, err)
	return loaded
}

func instant(t *testing.T, text string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, text)
	require.NoError(t, err)
	return at
}

func TestADayStartsAtMidnightOfItsZone(t *testing.T) {
	cases := []struct{ zone, day, start string }{
		{wib, "2027-02-01", "2027-01-31T17:00:00Z"},
		{wita, "2027-02-01", "2027-01-31T16:00:00Z"},
		{wit, "2027-02-01", "2027-01-31T15:00:00Z"},
		{wib, "2027-01-31", "2027-01-30T17:00:00Z"},
		{wit, "2028-02-29", "2028-02-28T15:00:00Z"},
		{wita, "2027-01-01", "2026-12-31T16:00:00Z"},
	}
	for _, c := range cases {
		got := date(t, c.day).Start(zone(t, c.zone))
		require.True(t, got.Equal(instant(t, c.start)), "%s in %s: %s", c.day, c.zone, got.UTC())
	}
}

func TestTheDayChangesAtLocalMidnight(t *testing.T) {
	// The end of a month, so a wrong day is also a wrong month.
	midnights := map[string]string{
		wib:  "2027-01-31T17:00:00Z",
		wita: "2027-01-31T16:00:00Z",
		wit:  "2027-01-31T15:00:00Z",
	}
	before, after := date(t, "2027-01-31"), date(t, "2027-02-01")
	for name, text := range midnights {
		midnight, place := instant(t, text), zone(t, name)
		require.Equal(t, before, localtime.DateIn(midnight.Add(-time.Minute), place), "%s, 23:59", name)
		require.Equal(t, before, localtime.DateIn(midnight.Add(-time.Nanosecond), place), "%s, the last moment", name)
		require.Equal(t, after, localtime.DateIn(midnight, place), "%s, 00:00", name)
		require.Equal(t, after, localtime.DateIn(midnight.Add(time.Minute), place), "%s, 00:01", name)
	}
}

func TestOneInstantIsOnTwoDaysInTwoZones(t *testing.T) {
	// The zone of the value itself never counts, only the argument.
	at := instant(t, "2027-01-31T15:30:00Z").In(zone(t, wib))
	require.Equal(t, date(t, "2027-01-31"), localtime.DateIn(at, zone(t, wib)))
	require.Equal(t, date(t, "2027-01-31"), localtime.DateIn(at, zone(t, wita)))
	require.Equal(t, date(t, "2027-02-01"), localtime.DateIn(at, zone(t, wit)))
}

func TestANightShiftStartsOnItsDayAndEndsOnTheNext(t *testing.T) {
	for _, name := range []string{wib, wit} {
		place, day := zone(t, name), date(t, "2027-01-31")
		start := day.Start(place).Add(22 * time.Hour)
		require.Equal(t, day, localtime.DateIn(start, place), name)
		require.Equal(t, day.AddDays(1), localtime.DateIn(start.Add(8*time.Hour), place), name)
	}
}

func TestAPeriodHoldsItsFirstAndItsLastDay(t *testing.T) {
	for _, name := range []string{wib, wit} {
		place := zone(t, name)
		first, last := date(t, "2027-01-01"), date(t, "2027-01-31")
		starts, ends := first.Start(place), last.AddDays(1).Start(place)
		require.Equal(t, first.AddDays(-1), localtime.DateIn(starts.Add(-time.Minute), place), name)
		require.Equal(t, first, localtime.DateIn(starts.Add(time.Minute), place), name)
		require.Equal(t, last, localtime.DateIn(ends.Add(-time.Minute), place), name)
		require.Equal(t, last.AddDays(1), localtime.DateIn(ends.Add(time.Minute), place), name)
	}
}

func TestAddDaysCrossesMonthsAndYears(t *testing.T) {
	cases := []struct {
		day  string
		n    int
		want string
	}{
		{"2027-01-15", 1, "2027-01-16"},
		{"2027-01-31", 1, "2027-02-01"},
		{"2027-02-28", 1, "2027-03-01"},
		{"2028-02-28", 1, "2028-02-29"},
		{"2027-12-31", 1, "2028-01-01"},
		{"2027-03-01", -1, "2027-02-28"},
		{"2027-01-01", -1, "2026-12-31"},
		{"2027-01-15", 0, "2027-01-15"},
	}
	for _, c := range cases {
		require.Equal(t, date(t, c.want), date(t, c.day).AddDays(c.n), "%s %+d", c.day, c.n)
	}
}

func TestDaysAreOrderedByTheCalendar(t *testing.T) {
	// Each neighbor differs in another part, and the smaller parts point the other way.
	ordered := []localtime.Date{
		date(t, "2026-12-31"), date(t, "2027-01-30"), date(t, "2027-01-31"), date(t, "2027-02-01"), date(t, "2028-01-01"),
	}
	for i, a := range ordered {
		for j, b := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			require.Equal(t, want, a.Compare(b), "%s and %s", a, b)
		}
	}
	shuffled := []localtime.Date{ordered[3], ordered[0], ordered[4], ordered[2], ordered[1]}
	slices.SortFunc(shuffled, localtime.Date.Compare)
	require.Equal(t, ordered, shuffled)
}

func TestAMissingOrUnknownZoneIsRefused(t *testing.T) {
	// Go reads "" as UTC and "Local" as the zone of the server. Both would hide a missing value.
	for _, name := range []string{"", "Local", "WIB", "Asia/Nowhere"} {
		_, err := localtime.LoadZone(name)
		require.Error(t, err, "%q", name)
	}
}

func TestAWrongDateIsRefusedWithoutItsText(t *testing.T) {
	for _, text := range []string{
		"", "2027-02-29", "2027-13-01", "2027-1-5", "31-01-2027", "2027-01-31T00:00:00Z", " 2027-01-31",
	} {
		_, err := localtime.Parse(text)
		require.EqualError(t, err, "date is not valid", "%q", text)
	}
}

func TestADateIsPlainTextInJSON(t *testing.T) {
	type body struct {
		Day  localtime.Date  `json:"day"`
		Last *localtime.Date `json:"last"`
	}
	in := body{Day: date(t, "2027-01-05")}
	text, err := json.Marshal(in)
	require.NoError(t, err)
	require.JSONEq(t, `{"day":"2027-01-05","last":null}`, string(text))

	var out body
	require.NoError(t, json.Unmarshal([]byte(`{"day":"2027-01-05","last":"2027-01-31"}`), &out))
	last := date(t, "2027-01-31")
	require.Equal(t, body{Day: in.Day, Last: &last}, out)
}

func TestAnUnsetDateIsNeverWritten(t *testing.T) {
	// The zero value would become a day of the year -1 without a word.
	_, err := json.Marshal(localtime.Date{})
	require.ErrorContains(t, err, "date is not set")
	_, err = localtime.Date{}.DateValue()
	require.EqualError(t, err, "date is not set")
}

type dayBody struct {
	Day  localtime.Date  `json:"day"`
	Last *localtime.Date `json:"last" nullable:"true"`
}

type dayInput struct {
	On   localtime.Date `query:"on"`
	Body dayBody
}

type dayOutput struct {
	Body struct {
		On   localtime.Date  `json:"on"`
		Day  localtime.Date  `json:"day"`
		Last *localtime.Date `json:"last" nullable:"true"`
	}
}

// dayAPI answers with the days that it read.
func dayAPI(t *testing.T) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	huma.Register(api, huma.Operation{OperationID: "echo-days", Method: http.MethodPost, Path: "/days"},
		func(_ context.Context, in *dayInput) (*dayOutput, error) {
			out := &dayOutput{}
			out.Body.On, out.Body.Day, out.Body.Last = in.On, in.Body.Day, in.Body.Last
			return out, nil
		})
	return api
}

func TestHumaReadsAndWritesADate(t *testing.T) {
	api := dayAPI(t)
	for _, last := range []string{`null`, `"2027-01-31"`} {
		res := api.Post("/days?on=2027-02-01", json.RawMessage(`{"day":"2027-01-05","last":`+last+`}`))
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		var got map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &got))
		require.JSONEq(t, `"2027-02-01"`, string(got["on"]))
		require.JSONEq(t, `"2027-01-05"`, string(got["day"]))
		require.JSONEq(t, last, string(got["last"]))
	}
}

func TestHumaRefusesAWrongDate(t *testing.T) {
	api := dayAPI(t)
	cases := map[string]struct{ query, body string }{
		"no such day": {"2027-02-01", `{"day":"2027-02-29","last":null}`},
		"null":        {"2027-02-01", `{"day":null,"last":null}`},
		"instant":     {"2027-02-01", `{"day":"2027-01-05T00:00:00Z","last":null}`},
		"number":      {"2027-02-01", `{"day":20270105,"last":null}`},
		"query":       {"2027-02-29", `{"day":"2027-01-05","last":null}`},
	}
	for name, c := range cases {
		res := api.Post("/days?on="+c.query, json.RawMessage(c.body))
		require.Equal(t, http.StatusUnprocessableEntity, res.Code, "%s: %s", name, res.Body.String())
	}
}

func TestTheContractNamesTheFormatOfADate(t *testing.T) {
	schemas := dayAPI(t).OpenAPI().Components.Schemas.Map()
	body := schemas["DayBody"]
	require.NotNil(t, body)
	text, err := json.Marshal(body.Properties)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"day":  {"type": "string", "format": "date"},
		"last": {"type": ["string", "null"], "format": "date"}
	}`, string(text))
}

func TestADateColumnKeepsItsDayInEachSessionZone(t *testing.T) {
	kit := testkit.NewDB(t)
	conn, err := kit.App.Acquire(t.Context())
	require.NoError(t, err)
	defer conn.Release()

	day := date(t, "2027-01-31")
	for _, name := range []string{"America/Los_Angeles", "UTC", wit} {
		_, err := conn.Exec(t.Context(), `SELECT set_config('TimeZone', $1, false)`, name)
		require.NoError(t, err)
		var text string
		var read localtime.Date
		require.NoError(t, conn.QueryRow(t.Context(), `SELECT ($1::date)::text, $1::date`, day).Scan(&text, &read))
		require.Equal(t, "2027-01-31", text, name)
		require.Equal(t, day, read, name)
	}
}

func TestANullDateNeedsAPointer(t *testing.T) {
	kit := testkit.NewDB(t)
	day := date(t, "2027-01-31")
	for _, want := range []*localtime.Date{nil, &day} {
		var read *localtime.Date
		require.NoError(t, kit.App.QueryRow(t.Context(), `SELECT $1::date`, want).Scan(&read))
		require.Equal(t, want, read)
	}
	for _, sql := range []string{`SELECT NULL::date`, `SELECT 'infinity'::date`, `SELECT '-infinity'::date`} {
		var read localtime.Date
		require.ErrorContains(t, kit.App.QueryRow(t.Context(), sql).Scan(&read), "no calendar day", sql)
	}
}
