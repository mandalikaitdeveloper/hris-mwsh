// Package imports owns the runs and the batches of the CSV imports and their states (ADR 0030). A module owns the
// columns, the checks, and the writes of its import; it names itself with Module, and this package knows no more.
//
// Each function that takes a transaction runs in the one of the change, so the run, its audit entry, and what the
// module writes commit together (D03, S02). A function of a run needs db.InCompany with the Company of the run. A
// function of a batch needs db.InTx, because a batch holds no data of a Company.
package imports

import (
	"encoding/json"
	"errors"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Status is the state of a run.
type Status string

// The states of a run. Done and Failed are the ends.
const (
	Previewed Status = "previewed"
	Pending   Status = "pending"
	Running   Status = "running"
	Done      Status = "done"
	Failed    Status = "failed"
)

// Existing says what a run does with a row whose record exists already.
type Existing string

// The choices of a start.
const (
	Skip   Existing = "skip"
	Update Existing = "update"
)

// The failure codes that this package sets or reads. A module can end a run with a code of its own.
const (
	// FailureStopped ends a run without progress (J11).
	FailureStopped = "stopped"
	// FailureRowsChanged ends a run when a row became wrong after the preview. The run keeps its rows.
	FailureRowsChanged = "rows_changed"
	// FailureBusy marks a preview whose start met another import of the Company. The run stays a preview.
	FailureBusy = "busy"
)

// The periods of the clean-up and of the schedule that ends a dead run.
const (
	previewKept     = 24 * time.Hour
	changedRowsKept = 7 * 24 * time.Hour
	staleAfter      = 15 * time.Minute
)

// The limits of the ignored columns of a file.
const (
	maxIgnored       = 20
	maxIgnoredLength = 60
)

var (
	// ErrNotFound also answers for a run or a batch of another Company, module, or mode.
	ErrNotFound = errors.New("import not found")
	// ErrHasErrors says that a row of the file is wrong for the chosen Existing.
	ErrHasErrors = errors.New("import has wrong rows")
	// ErrNotPreview says that the run is no longer a preview.
	ErrNotPreview = errors.New("import is not a preview")
	// ErrBusy says that another import of the module runs in the Company.
	ErrBusy = errors.New("another import is running")
	// ErrEnded says that the run is not running. A job that gets it stops without a retry (river.JobCancel).
	ErrEnded = errors.New("import run has ended")
	// ErrRowsGone says that the rows of the run are no longer kept.
	ErrRowsGone = errors.New("rows of the import are gone")
)

// Ref names one run as a person reaches it. BatchID is nil in the Company mode, and the id of the batch in the Group
// mode, so a run of one mode is not found in the other.
type Ref struct {
	Module    string
	CompanyID uuid.UUID
	ID        uuid.UUID
	BatchID   uuid.UUID
}

// Run is one import of one Company. The rows are read apart (Rows, Lock), because they are large.
type Run struct {
	ID             uuid.UUID
	CompanyID      uuid.UUID
	BatchID        *uuid.UUID
	Module         string
	Status         Status
	Existing       Existing
	Wrong          int
	WrongOnUpdate  int
	IgnoredColumns []string
	Counts         map[string]int
	Failure        string
	CreatedBy      uuid.UUID
	StartedBy      *uuid.UUID // the Account that started the run; nil for a preview
	CreatedAt      time.Time
	UpdatedAt      time.Time
	FinishedAt     *time.Time
}

// NewRun is the checked rows of one Company at the upload. Rows are opaque to this package.
type NewRun struct {
	CompanyID     uuid.UUID
	BatchID       *uuid.UUID
	Module        string
	Wrong         int
	WrongOnUpdate int
	// IgnoredColumns are the unknown header names. A run of a batch keeps none: the batch does.
	IgnoredColumns []string
	Counts         map[string]int
	Rows           []byte
}

// Batch is one file of the Group mode. It holds no data of a Company.
type Batch struct {
	ID             uuid.UUID
	Module         string
	CreatedBy      uuid.UUID
	CompanyIDs     []uuid.UUID
	Rejected       json.RawMessage
	Wrong          int
	WrongOnUpdate  int
	IgnoredColumns []string
	CreatedAt      time.Time
}

// NewBatch is the file of the Group mode before its runs exist.
type NewBatch struct {
	Module         string
	CompanyIDs     []uuid.UUID
	Rejected       json.RawMessage // a JSON list of the rows without a known Company; nil means none
	IgnoredColumns []string
}

// blocks reports whether wrong rows refuse a start with this choice.
func blocks(existing Existing, wrong, wrongOnUpdate int) bool {
	return wrong > 0 || (existing == Update && wrongOnUpdate > 0)
}

// Blocks reports whether the wrong rows of the run refuse a start with this choice.
func (r Run) Blocks(existing Existing) bool { return blocks(existing, r.Wrong, r.WrongOnUpdate) }

// Blocks reports whether the wrong rows of the file refuse a start with this choice.
func (b Batch) Blocks(existing Existing) bool { return blocks(existing, b.Wrong, b.WrongOnUpdate) }

// Store runs the maintenance of the imports of every Company: the clean-up and the end of dead runs.
type Store struct{ pool *pgxpool.Pool }

// New makes the store.
func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }
