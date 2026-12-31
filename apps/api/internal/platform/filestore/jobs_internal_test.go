package filestore

import (
	"errors"
	"testing"
	"uuid"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"
)

// The arguments are not trusted: a key outside the Company cancels the job, and nothing is deleted (J04, S09).
func TestTheDeleteJobRefusesAKeyOutsideItsCompany(t *testing.T) {
	company := uuid.New()
	own := company.String() + "/1"
	for name, foreign := range map[string]string{
		"another company": uuid.New().String() + "/1",
		"no separator":    company.String() + "1",
		"no prefix":       "1",
	} {
		t.Run(name, func(t *testing.T) {
			fake := NewFake()
			require.NoError(t, fake.Put(t.Context(), own, "image/png", []byte("1")))
			require.NoError(t, fake.Put(t.Context(), foreign, "image/png", []byte("1")))
			worker := &deleteObjectsWorker{files: New(Deps{Storage: fake})}

			err := worker.Work(t.Context(), &river.Job[DeleteObjectsArgs]{
				Args: DeleteObjectsArgs{CompanyID: company, Keys: []string{own, foreign}},
			})

			_, cancelled := errors.AsType[*rivertype.JobCancelError](err)
			require.True(t, cancelled, "got %v", err)
			require.ElementsMatch(t, []string{own, foreign}, fake.Keys())
		})
	}
}
