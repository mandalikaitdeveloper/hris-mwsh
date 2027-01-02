// Package location holds the places where the Employees of a Company work (docs/modules/location).
// Owns: locations. It reads the fixed table provinces. Depends on: company.
package location

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/geozone"
)

// Deps is what internal/app gives to the module.
type Deps struct {
	Pool *pgxpool.Pool
	// Companies answers whether a Company of the Group mode exists and is active.
	Companies *company.Service
	// Zones refuses a point outside Indonesia (BR9). It never chooses the zone of a Location (BR8).
	Zones *geozone.Finder
}

// Service holds the rules of the module.
type Service struct {
	pool      *pgxpool.Pool
	companies *company.Service
	zones     *geozone.Finder
}

// New makes the service.
func New(deps Deps) *Service {
	return &Service{pool: deps.Pool, companies: deps.Companies, zones: deps.Zones}
}
