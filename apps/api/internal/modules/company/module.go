// Package company holds the record of a Company of the Group, and the name of the Group.
// Owns: companies, group_profile. Depends on: nothing.
package company

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/ratelimit"
)

// Deps is what internal/app gives to the module.
type Deps struct {
	Pool *pgxpool.Pool
	// Limiter counts the calls of the options endpoint and the starts and completions of an upload (S15).
	Limiter *ratelimit.Limiter
	// Files holds the logo and its transfers.
	Files *filestore.Files
}

// Service holds the rules of the module and answers other modules about a Company.
type Service struct {
	pool    *pgxpool.Pool
	limiter *ratelimit.Limiter
	files   *filestore.Files
	images  *logoImages
}

// New makes the service.
func New(deps Deps) *Service {
	return &Service{pool: deps.Pool, limiter: deps.Limiter, files: deps.Files, images: newLogoImages(parallelRewrites)}
}
