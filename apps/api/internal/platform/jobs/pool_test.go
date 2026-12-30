package jobs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// J08: with a pool that is not larger than the running jobs, each job holds a connection and River gets none.
func TestThePoolOfTheWorkerIsLargerThanItsJobWorkers(t *testing.T) {
	running := 0
	for _, queue := range queues() {
		running += queue.MaxWorkers
	}
	require.Equal(t, 10, running)

	for configured, size := range map[int32]int32{1: 14, 9: 14, 10: 14, 11: 15, 40: 44} {
		require.Equal(t, size, PoolSize(configured), "DB_MAX_CONNS=%d", configured)
		require.Greater(t, PoolSize(configured), int32(running))
	}
}
