package app

import (
	"time"

	"github.com/riverqueue/river"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/jobs"
)

// Jobs returns the workers of every module and their schedules, for cmd/worker (J01, J09).
func (a *App) Jobs() ([]jobs.Registration, []*river.PeriodicJob) {
	registrations := []jobs.Registration{
		func(workers *river.Workers) { auth.AddWorkers(workers, a.auths) },
		func(workers *river.Workers) { filestore.AddWorkers(workers, a.files) },
		func(workers *river.Workers) { location.AddWorkers(workers, a.locations) },
	}
	// River elects one leader among the workers, and only the leader inserts.
	schedules := []*river.PeriodicJob{
		river.NewPeriodicJob(dailyAt{Hour: 19, Minute: 30}, // UTC; 02:30 in Jakarta
			func() (river.JobArgs, *river.InsertOpts) { return auth.CleanupArgs{}, nil },
			&river.PeriodicJobOpts{ID: "auth_cleanup"}),
		river.NewPeriodicJob(dailyAt{Hour: 19, Minute: 45},
			func() (river.JobArgs, *river.InsertOpts) { return filestore.CleanupArgs{}, nil },
			&river.PeriodicJobOpts{ID: "filestore_cleanup"}),
	}
	return registrations, schedules
}

// dailyAt runs once a day at a fixed UTC time, also after a restart. River's PeriodicInterval starts to count at
// the start of the process, so a daily deploy would move it again and again.
type dailyAt struct{ Hour, Minute int }

// Next returns the first such time after now.
func (d dailyAt) Next(now time.Time) time.Time {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day(), d.Hour, d.Minute, 0, 0, time.UTC)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
