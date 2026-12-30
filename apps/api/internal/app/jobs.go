package app

import (
	"github.com/riverqueue/river"

	"hris/api/internal/platform/jobs"
)

// Jobs returns the workers of every module and their schedules, for cmd/worker (J01, J09). No module has a job yet.
func (a *App) Jobs() ([]jobs.Registration, []*river.PeriodicJob) {
	return nil, nil
}
