// Package location holds the places where the Employees of a Company work (docs/modules/location).
// Owns: locations. It reads the fixed tables of the regions. Depends on: company, organization. It searches an address through
// platform/geocode, which also gives the
// address of a point.
package location

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/company"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/ratelimit"
)

// AccountActive reports that an Account exists and is not closed, in the transaction of the caller. Accounts belong to
// auth, which imports this module, so internal/app passes the function (A06).
type AccountActive func(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (bool, error)

// Deps is what internal/app gives to the module.
type Deps struct {
	Pool *pgxpool.Pool
	// Companies answers whether a Company of the Group mode exists and is active.
	Companies *company.Service
	// Zones refuses a point outside Indonesia (BR9). It never chooses the zone of a Location (BR8).
	Zones *geozone.Finder
	// Geocoder searches an address and gives the address of a point. Without its settings it answers that the search is off.
	Geocoder *geocode.Client
	// Limiter counts the calls of the searches and of the address of a point (S15).
	Limiter *ratelimit.Limiter
	// Jobs inserts the job of an import in the transaction of its start (J02).
	Jobs *jobs.Client
	// Organizations and AccountActive say whether the starter of an import may still write, when the job runs.
	Organizations *organization.Service
	AccountActive AccountActive
}

// Service holds the rules of the module.
type Service struct {
	pool      *pgxpool.Pool
	companies *company.Service
	zones     *geozone.Finder
	geocoder  *geocode.Client
	limiter   *ratelimit.Limiter
	jobs      *jobs.Client

	organizations *organization.Service
	accountActive AccountActive
}

// New makes the service.
func New(deps Deps) *Service {
	return &Service{
		pool: deps.Pool, companies: deps.Companies, zones: deps.Zones, geocoder: deps.Geocoder, limiter: deps.Limiter, jobs: deps.Jobs,
		organizations: deps.Organizations, accountActive: deps.AccountActive,
	}
}
