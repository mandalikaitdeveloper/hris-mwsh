package app

import (
	"time"

	"github.com/riverqueue/river"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/location"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/jobs"
)

// Jobs returns the workers of every module and their schedules, for cmd/worker (J01, J09).
func (a *App) Jobs() ([]jobs.Registration, []*river.PeriodicJob) {
	registrations := []jobs.Registration{
		func(workers *river.Workers) { auth.AddWorkers(workers, a.auths) },
		func(workers *river.Workers) { filestore.AddWorkers(workers, a.files) },
		func(workers *river.Workers) { location.AddWorkers(workers, a.locations) },
		func(workers *river.Workers) { imports.AddWorkers(workers, a.imports) },
	}
	// River elects one leader among the workers, and only the leader inserts.
	schedules := []*river.PeriodicJob{
		river.NewPeriodicJob(dailyAt{Hour: 19, Minute: 30}, // UTC; 02:30 in Jakarta
			func() (river.JobArgs, *river.InsertOpts) { return auth.CleanupArgs{}, nil },
			&river.PeriodicJobOpts{ID: "auth_cleanup"}),
		river.NewPeriodicJob(dailyAt{Hour: 19, Minute: 45},
			func() (river.JobArgs, *river.InsertOpts) { return filestore.CleanupArgs{}, nil },
			&river.PeriodicJobOpts{ID: "filestore_cleanup"}),
		river.NewPeriodicJob(every5Minutes(),
			func() (river.JobArgs, *river.InsertOpts) { return imports.EndStaleArgs{}, nil },
			&river.PeriodicJobOpts{ID: "imports_end_stale"}),
		river.NewPeriodicJob(importsCleanupAt(),
			func() (river.JobArgs, *river.InsertOpts) { return imports.CleanupArgs{}, nil },
			&river.PeriodicJobOpts{ID: "imports_cleanup"}),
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

// every5Minutes ends the dead runs of the imports soon after their 15 minutes (J11). An interval that short does not
// move a job out of its day.
func every5Minutes() river.PeriodicSchedule { return river.PeriodicInterval(5 * time.Minute) }

// importsCleanupAt keeps a preview for 1 day and at most one hour more (BR28).
func importsCleanupAt() river.PeriodicSchedule { return everyFullHour{} }

// everyFullHour runs at each full hour. Like dailyAt it does not count from the start of the process.
type everyFullHour struct{}

// Next returns the first full hour after now.
func (everyFullHour) Next(now time.Time) time.Time { return now.Truncate(time.Hour).Add(time.Hour) }
