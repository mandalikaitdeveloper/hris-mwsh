// Package audit writes the append-only history of changes (S02, S17, S28).
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
)

// Entry describes one change. It names fields and never holds a value of personal data (S28).
type Entry struct {
	Actor    actor.Actor // actor.System for a job and for cmd/bootstrap
	Action   string      // "<module>.<verb>"
	EntityID uuid.UUID
	Changed  []string       // names of the changed fields
	Details  map[string]any // ids, status names, and outcomes only
}

// Record writes the entry in the transaction of the change. Without the entry the change must fail.
func Record(ctx context.Context, tx pgx.Tx, e Entry) error {
	return RecordMany(ctx, tx, e, []uuid.UUID{e.EntityID})
}

// RecordMany writes one entry per record of a bulk action with one statement. It ignores e.EntityID.
func RecordMany(ctx context.Context, tx pgx.Tx, e Entry, entityIDs []uuid.UUID) error {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	payload, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("encode audit details: %w", err)
	}
	changed := e.Changed
	if changed == nil {
		changed = []string{}
	}
	ids := make([]uuid.UUID, len(entityIDs))
	for i := range ids {
		ids[i] = uuid.NewV7()
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (id, company_id, account_id, session_id, action, entity_id, changed, details, request_id)
		SELECT unnest($1::uuid[]), $2, $3, $4, $5, unnest($6::uuid[]), $7, $8, $9`,
		ids, nullable(e.Actor.CompanyID), nullable(e.Actor.AccountID), nullable(e.Actor.SessionID),
		e.Action, entityIDs, changed, payload, apierror.RequestID(ctx))
	if err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}
	return nil
}

func nullable(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}
