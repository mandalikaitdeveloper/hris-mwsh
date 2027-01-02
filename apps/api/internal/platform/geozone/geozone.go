// Package geozone finds the time zone of a point without a network (ADR 0014, ADR 0029).
package geozone

import (
	"fmt"

	tzf "github.com/ringsaturn/tzf/v2"
)

// Zone is one of the three zones of Indonesia (ADR 0014).
type Zone string

// The closed list of ADR 0014. These names are a rule of the product and not the zone of a record.
const (
	WIB  Zone = "Asia/Jakarta"
	WITA Zone = "Asia/Makassar"
	WIT  Zone = "Asia/Jayapura"
)

// zones maps each name of the border data to the stored zone. Pontianak has the clock of Jakarta.
var zones = map[string]Zone{
	string(WIB):      WIB,
	"Asia/Pontianak": WIB,
	string(WITA):     WITA,
	string(WIT):      WIT,
}

// Finder holds the border data, about 13 MiB, so the process makes one. It is safe for concurrent use.
type Finder struct{ borders tzf.F }

// NewFinder loads the border data.
func NewFinder() (*Finder, error) {
	borders, err := tzf.NewDefaultFinder()
	if err != nil {
		return nil, fmt.Errorf("load the zone borders: %w", err)
	}
	return &Finder{borders: borders}, nil
}

// Zone returns the zone of a point. It returns false for a point outside the three zones, also for a
// coordinate outside its range or without a number. A border is right to about 111 m.
func (f *Finder) Zone(latitude, longitude float64) (Zone, bool) {
	zone, ok := zones[f.borders.GetTimezoneName(longitude, latitude)]
	return zone, ok
}
