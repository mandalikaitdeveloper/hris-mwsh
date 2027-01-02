package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDailyScheduleDoesNotMoveWithTheStartOfTheProcess(t *testing.T) {
	daily := dailyAt{Hour: 19, Minute: 30}
	want := time.Date(2027, 1, 5, 19, 30, 0, 0, time.UTC)

	require.Equal(t, want, daily.Next(time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)))
	require.Equal(t, want, daily.Next(time.Date(2027, 1, 5, 19, 29, 59, 0, time.UTC)))
	require.Equal(t, want.AddDate(0, 0, 1), daily.Next(want))
}

// J09, J11: the dead runs of an import end every 5 minutes, and the clean-up runs each night.
func TestTheSchedulesOfTheImports(t *testing.T) {
	start := time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)

	require.Equal(t, start.Add(5*time.Minute), every5Minutes().Next(start))
	require.Equal(t, time.Date(2027, 1, 5, 20, 0, 0, 0, time.UTC), importsCleanupAt().Next(start))
}
