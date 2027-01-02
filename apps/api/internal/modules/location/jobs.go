package location

import (
	"uuid"

	"github.com/riverqueue/river"
)

// ImportArgs starts the worker of one run of the CSV import. It holds two ids only (J04).
type ImportArgs struct {
	CompanyID uuid.UUID `json:"company_id"`
	RunID     uuid.UUID `json:"run_id"`
}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (ImportArgs) Kind() string { return "location.import" }

// importAttempts bounds the tries of a run. The waits between them are far below the 15 minutes after which a run
// without progress ends.
const importAttempts = 5

// InsertOpts puts an import into the queue of the slow jobs (J08).
func (ImportArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: "heavy", MaxAttempts: importAttempts}
}
