package holidayfeed

import (
	"slices"
	"strings"
	"time"
)

const (
	// The calendar also lists celebrations. This first line of the description marks a public holiday. A date that can
	// still move has a second line.
	publicMark   = "Hari libur nasional"
	calendarDate = "20060102"
)

// readCalendar returns the public holidays of the year. It reads only the part of iCal (RFC 5545) that the source uses,
// and refuses a public holiday in another form, because a day that is left out silently would look like a removed one.
func readCalendar(body []byte, year int) ([]PublicDay, error) {
	// A long line goes on in the next one, after a space or a tab.
	text := strings.NewReplacer("\r\n ", "", "\r\n\t", "", "\n ", "", "\n\t", "").Replace(string(body))
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")), "\n")
	// The last line proves that the answer is whole.
	if lines[0] != "BEGIN:VCALENDAR" || lines[len(lines)-1] != "END:VCALENDAR" {
		return nil, errNotReadable
	}
	var days []PublicDay
	entry := map[string]string{}
	for _, line := range lines {
		switch line {
		case "BEGIN:VEVENT":
			clear(entry)
		case "END:VEVENT":
			if mark, _, _ := strings.Cut(entry["DESCRIPTION"], "\n"); mark != publicMark {
				continue
			}
			day, err := publicDay(entry)
			if err != nil {
				return nil, err
			}
			days = append(days, day)
		default:
			name, value, _ := strings.Cut(line, ":")
			name, _, _ = strings.Cut(name, ";") // the parameters, for example VALUE=DATE
			entry[name] = unescape(value)
		}
	}
	days = slices.DeleteFunc(days, func(day PublicDay) bool { return day.Date.Year() != year })
	return checked(days, year)
}

func publicDay(entry map[string]string) (PublicDay, error) {
	start, err := time.Parse(calendarDate, entry["DTSTART"])
	if err != nil {
		return PublicDay{}, errNotReadable
	}
	// DTEND is the first day after the entry. An entry without it has one day.
	if end, ok := entry["DTEND"]; ok && end != start.AddDate(0, 0, 1).Format(calendarDate) {
		return PublicDay{}, reason("entry of several days")
	}
	return PublicDay{Date: start, Name: entry["SUMMARY"]}, nil
}

func unescape(value string) string {
	return strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\N`, "\n", `\,`, ",", `\;`, ";").Replace(value)
}
