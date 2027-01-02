// Package holidayfeed reads the holidays of Indonesia from two outside sources (BR24): the national holidays from
// Nager.Date, and the public holidays from a public calendar. The cuti bersama are the difference of both. An answer
// that breaks one rule is refused as a whole (S23). The host of each setting is the whole allowlist of its call (S21).
package holidayfeed

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	callTimeout = 10 * time.Second // C04
	maxBody     = 512 << 10        // S23
	maxHeader   = 16 << 10         // S23
	maxDays     = 40
	maxName     = 200 // characters
)

var (
	// ErrOff says that the setting of this source is empty.
	ErrOff = errors.New("holidayfeed: source is off")
	// ErrUnavailable says that the source gave no answer. A later try can help.
	ErrUnavailable = errors.New("holidayfeed: source unavailable")
	// ErrRefused says that the source gave an answer that we do not accept. Its text names the rule, never the answer.
	ErrRefused = errors.New("holidayfeed: answer refused")
)

// Config holds the address of each source: https, or http of this machine. An empty one switches that source off.
type Config struct {
	NationalURL string // HOLIDAY_NATIONAL_URL: the base address of the API of Nager.Date
	CalendarURL string // HOLIDAY_CALENDAR_URL: the whole address of the public calendar (iCal)
}

// Day is a national holiday or a cuti bersama. Date is midnight UTC of the calendar day. Key names the day again in a
// later answer, also when its date moved: kind, year, normalized name, and a number from the second day of that name on.
type Day struct {
	Date time.Time
	Name string
	Key  string
}

// PublicDay is a day of the public calendar. It has no key, because it can be of either kind.
type PublicDay struct {
	Date time.Time
	Name string
}

// National holds the national holidays of one year, sorted by date.
type National struct {
	Year int
	Days []Day
}

// Public holds the public holidays of one year, sorted by date: the national ones and the cuti bersama.
type Public struct {
	Year int
	Days []PublicDay
}

// Client asks both sources. It is safe for concurrent use.
type Client struct {
	national, calendar *source
}

// New checks the settings and makes the client. It opens no connection. Its error starts a line with the name of each
// wrong variable, and never holds a value (S04).
func New(config Config) (*Client, error) {
	national, nationalErr := newSource("HOLIDAY_NATIONAL_URL", config.NationalURL)
	calendar, calendarErr := newSource("HOLIDAY_CALENDAR_URL", config.CalendarURL)
	if err := errors.Join(nationalErr, calendarErr); err != nil {
		return nil, err
	}
	return &Client{national: national, calendar: calendar}, nil
}

// National asks Nager.Date for the national holidays of a year. Its errors are ErrOff, ErrUnavailable, ErrRefused, and
// the error of ctx.
func (c *Client) National(ctx context.Context, year int) (National, error) {
	body, err := c.national.fetch(ctx, "PublicHolidays", strconv.Itoa(year), "ID")
	if err != nil {
		return National{}, err
	}
	days, err := readNational(body, year)
	if err != nil {
		return National{}, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	return National{Year: year, Days: withKeys("national", year, days)}, nil
}

// Public asks the public calendar for the public holidays of a year. Its errors are those of National.
func (c *Client) Public(ctx context.Context, year int) (Public, error) {
	body, err := c.calendar.fetch(ctx)
	if err != nil {
		return Public{}, err
	}
	days, err := readCalendar(body, year)
	if err != nil {
		return Public{}, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	return Public{Year: year, Days: days}, nil
}

// JointLeave returns the cuti bersama of a year: each public holiday on a date without a national holiday. The name is
// no rule, because some cuti bersama have another name. It returns ErrRefused without the national holidays of the same
// year: every public holiday would then look like cuti bersama.
func JointLeave(national National, public Public) ([]Day, error) {
	if national.Year != public.Year || len(national.Days) == 0 {
		return nil, fmt.Errorf("%w: no national holidays of the same year", ErrRefused)
	}
	left := slices.DeleteFunc(slices.Clone(public.Days), func(day PublicDay) bool {
		return slices.ContainsFunc(national.Days, func(n Day) bool { return n.Date.Equal(day.Date) })
	})
	return withKeys("joint_leave", public.Year, left), nil
}

func readNational(body []byte, year int) ([]PublicDay, error) {
	var entries []struct {
		Date      string   `json:"date"`
		LocalName string   `json:"localName"`
		Global    bool     `json:"global"`
		Types     []string `json:"types"`
	}
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, errNotReadable
	}
	var days []PublicDay
	for _, entry := range entries {
		// A day of one province, or of banks and schools only, is no national holiday.
		if !entry.Global || !slices.Contains(entry.Types, "Public") {
			continue
		}
		date, err := time.Parse(time.DateOnly, entry.Date)
		if err != nil {
			return nil, errNotReadable
		}
		days = append(days, PublicDay{Date: date, Name: entry.LocalName})
	}
	return checked(days, year)
}

// checked sorts the days of an answer and refuses all of them when one is wrong (S23).
func checked(days []PublicDay, year int) ([]PublicDay, error) {
	if len(days) == 0 {
		return nil, reason("no day of the year")
	}
	if len(days) > maxDays {
		return nil, reason("more than 40 days")
	}
	type identity struct {
		date time.Time
		name string
	}
	seen := make(map[identity]bool, len(days))
	for _, day := range days {
		if day.Date.Year() != year {
			return nil, reason("day of another year")
		}
		if !usableName(day.Name) {
			return nil, reason("name not usable")
		}
		// A number tells two days of one name apart. It cannot do that for one date.
		id := identity{day.Date, normalize(day.Name)}
		if seen[id] {
			return nil, reason("one day twice")
		}
		seen[id] = true
	}
	slices.SortFunc(days, func(a, b PublicDay) int {
		return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.Name, b.Name))
	})
	return days, nil
}

func usableName(name string) bool {
	return normalize(name) != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= maxName &&
		!strings.ContainsFunc(name, unicode.IsControl)
}

// normalize keeps the letters and digits of a name, so a change of capitals or signs gives the same key. The calendar
// drops "(belum pasti)" when a date becomes sure, and that is still the same day.
func normalize(name string) string {
	name = strings.ReplaceAll(strings.ToLower(name), "(belum pasti)", "")
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Join(words, "-")
}

// withKeys gives each day its key. The days are sorted, so the number follows the date.
func withKeys(kind string, year int, days []PublicDay) []Day {
	count := make(map[string]int, len(days))
	keyed := make([]Day, len(days))
	for i, day := range days {
		// A normalized name holds no "/", so the number never looks like a part of it.
		key := kind + "/" + strconv.Itoa(year) + "/" + normalize(day.Name)
		count[key]++
		if n := count[key]; n > 1 {
			key += "/" + strconv.Itoa(n)
		}
		keyed[i] = Day{Date: day.Date, Name: day.Name, Key: key}
	}
	return keyed
}
