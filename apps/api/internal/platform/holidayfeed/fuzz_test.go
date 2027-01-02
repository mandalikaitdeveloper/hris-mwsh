package holidayfeed

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// T13: no text of a source ends the process, and an accepted list keeps its limits.
func FuzzCalendar(f *testing.F) {
	body, err := os.ReadFile("testdata/calendar.ics")
	require.NoError(f, err)
	f.Add(body)
	for _, text := range []string{
		"", ":", ";", "BEGIN:VCALENDAR\nEND:VCALENDAR", " BEGIN:VCALENDAR", "BEGIN:VCALENDAR\nEND:VEVENT\nEND:VCALENDAR",
		"BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:20270101\nDESCRIPTION:Hari libur nasional\\\nSUMMARY:a\\\nEND:VEVENT\nEND:VCALENDAR",
	} {
		f.Add([]byte(text))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		days, err := readCalendar(body, 2027)
		if err != nil {
			require.Empty(t, days)
			return
		}
		require.NotEmpty(t, days)
		require.LessOrEqual(t, len(days), maxDays)
		for _, day := range days {
			require.Equal(t, 2027, day.Date.Year())
			require.NotEmpty(t, normalize(day.Name))
		}
	})
}
