// Package localtime holds the calendar day and the only code that turns an instant into a day, or a day into the
// instant at which it starts (D18). The zone is always an argument, because it comes from the data.
package localtime

import (
	"cmp"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // a server without zone files still knows every zone

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

// The errors never quote the input: a birth date is personal data (S03).
var (
	errInvalid = errors.New("date is not valid")
	errUnset   = errors.New("date is not set")
)

// Date is a calendar day without a time and a zone. JSON and SQL read it as 2027-01-31. Two equal days are equal with
// ==. Use *Date for "no date": the zero value is no day, and it is never written.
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
	zone, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("load time zone: %w", err)
	}
	return zone, nil
}

// DateIn returns the day that a calendar in the zone shows at the instant.
func DateIn(instant time.Time, zone *time.Location) Date {
	year, month, day := instant.In(zone).Date()
	return Date{year, month, day}
}

// Parse reads 2027-01-31.
func Parse(text string) (Date, error) {
	t, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return Date{}, errInvalid
	}
	return DateIn(t, time.UTC), nil
}

// Start returns the instant at which the day starts in the zone. A day ends when the next one starts, so a period from
// first to last holds t when first.Start(zone) <= t and t < last.AddDays(1).Start(zone).
func (d Date) Start(zone *time.Location) time.Time {
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, zone)
}

// AddDays moves the day by n days: 1 gives the next day, -1 the day before.
func (d Date) AddDays(n int) Date {
	return DateIn(d.Start(time.UTC).AddDate(0, 0, n), time.UTC)
}

// Compare returns -1 when d is before other, 0 when both are the same day, and +1 when d is after other.
func (d Date) Compare(other Date) int {
	return cmp.Or(cmp.Compare(d.year, other.year), cmp.Compare(d.month, other.month), cmp.Compare(d.day, other.day))
}

func (d Date) String() string { return d.Start(time.UTC).Format(time.DateOnly) }

// MarshalText serves JSON.
func (d Date) MarshalText() ([]byte, error) {
	if d == (Date{}) {
		return nil, errUnset
	}
	return []byte(d.String()), nil
}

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

// ScanDate reads a DATE column; pgx calls it. NULL needs a *Date.
func (d *Date) ScanDate(v pgtype.Date) error {
	if !v.Valid || v.InfinityModifier != pgtype.Finite {
		return errors.New("date column holds no calendar day")
	}
	*d = DateIn(v.Time, time.UTC)
	return nil
}

// DateValue writes a DATE parameter; pgx calls it. A nil *Date writes NULL.
func (d Date) DateValue() (pgtype.Date, error) {
	if d == (Date{}) {
		return pgtype.Date{}, errUnset
	}
	return pgtype.Date{Time: d.Start(time.UTC), Valid: true}, nil
}
