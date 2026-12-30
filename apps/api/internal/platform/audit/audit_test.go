package audit_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

type row struct {
	CompanyID, AccountID, SessionID *uuid.UUID
	Action, RequestID               string
	Changed                         []string
	Details                         map[string]any
}

func read(t *testing.T, kit *testkit.DB, entityID uuid.UUID) row {
	t.Helper()
	var r row
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `
		SELECT company_id, account_id, session_id, action, request_id, changed, details
		FROM audit_logs WHERE entity_id = $1`, entityID).
		Scan(&r.CompanyID, &r.AccountID, &r.SessionID, &r.Action, &r.RequestID, &r.Changed, &r.Details))
	return r
}

func TestRecordKeepsWhoDidWhat(t *testing.T) {
	kit := testkit.NewDB(t)
	a := actor.Actor{AccountID: uuid.NewV7(), SessionID: uuid.NewV7(), CompanyID: uuid.NewV7()}
	entity := uuid.NewV7()
	ctx := apierror.WithRequestID(t.Context(), "req-1")
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO companies (id, code, name) VALUES ($1, 'PTA', 'PT A')`, a.CompanyID)
	require.NoError(t, err)

	require.NoError(t, db.InCompany(ctx, kit.App, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{
			Actor: a, Action: "auth.link_issued", EntityID: entity,
			Changed: []string{"voided_at"}, Details: map[string]any{"outcome": "issued"},
		})
	}))

	require.Equal(t, row{
		CompanyID: &a.CompanyID, AccountID: &a.AccountID, SessionID: &a.SessionID,
		Action: "auth.link_issued", RequestID: "req-1",
		Changed: []string{"voided_at"}, Details: map[string]any{"outcome": "issued"},
	}, read(t, kit, entity))
}

func TestRecordOfTheSystemHasNoAccountAndNoCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	entity := uuid.NewV7()

	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{
			Actor: actor.System(uuid.Nil()), Action: "auth.system_role_given", EntityID: entity,
		})
	}))

	require.Equal(t, row{Action: "auth.system_role_given", Changed: []string{}, Details: map[string]any{}}, read(t, kit, entity))
}

func TestRecordManyWritesOneEntryPerRecordInOneStatement(t *testing.T) {
	kit := testkit.NewDB(t)
	entities := []uuid.UUID{uuid.NewV7(), uuid.NewV7(), uuid.NewV7()}

	var statements int64
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		statements = testkit.CountStatements(ctx, func(ctx context.Context) {
			err = audit.RecordMany(ctx, tx, audit.Entry{Actor: actor.System(uuid.Nil()), Action: "auth.device_removed"}, entities)
		})
		return err
	}))

	require.Equal(t, int64(1), statements)
	require.Equal(t, 3, kit.Count(t, `SELECT count(*) FROM audit_logs WHERE entity_id = ANY($1)`, entities))
}

func TestEntryEndsWithTheTransactionOfTheChange(t *testing.T) {
	kit := testkit.NewDB(t)
	entity := uuid.NewV7()
	refused := errors.New("the change failed")

	err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		if err := audit.Record(ctx, tx, audit.Entry{Actor: actor.System(uuid.Nil()), Action: "auth.sign_out", EntityID: entity}); err != nil {
			return err
		}
		return refused
	})

	require.ErrorIs(t, err, refused)
	require.Empty(t, kit.AuditActions(t, entity))
}

func TestAnEntryThatCannotBeWrittenFailsTheChange(t *testing.T) {
	kit := testkit.NewDB(t)
	entity := uuid.NewV7()

	// The actor names another Company than the transaction, so the policy refuses the row.
	err := db.InCompany(t.Context(), kit.App, uuid.NewV7(), func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{Actor: actor.System(uuid.NewV7()), Action: "auth.sign_out", EntityID: entity})
	})

	require.ErrorContains(t, err, "write audit entry")
	require.Empty(t, kit.AuditActions(t, entity))
}

func TestTheProgramCannotChangeOrDeleteAnEntry(t *testing.T) {
	kit := testkit.NewDB(t)

	for _, statement := range []string{`UPDATE audit_logs SET action = 'a.b'`, `DELETE FROM audit_logs`} {
		err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, statement)
			return err
		})
		require.ErrorContains(t, err, "permission denied", statement)
	}
}
