package company

import (
	"context"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/ratelimit"
)

// The limits of the options endpoint (S15). A whole office can share one address, so its limit is higher.
const (
	optionsPerAccount = 120
	optionsPerClient  = 600
	optionsWindow     = time.Minute
)

// maxCompanies counts the inactive ones too. The session and the setup summary read every Company (S22).
const maxCompanies = 100

// List returns one page of all Companies, sorted by name. Errors: validation_failed for a bad cursor.
func (s *Service) List(ctx context.Context, in CompanyListInput) (pagination.CursorPage[CompanySummaryDTO], error) {
	var none pagination.CursorPage[CompanySummaryDTO]
	seek, err := pagination.ParseCursor(in.Cursor, byName)
	if err != nil {
		return none, err
	}
	var rows []listRow
	err = db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
		rows, err = list(ctx, tx, in, seek)
		return err
	})
	if err != nil {
		return none, err
	}
	return pagination.Page(rows, in.Limit, byName, position, toSummary)
}

// Options returns at most 20 active Companies for a form of another module.
// Errors: rate_limited, and unavailable without Redis.
func (s *Service) Options(ctx context.Context, a actor.Actor, client netip.Addr, in CompanyOptionsInput) (CompanyOptions, error) {
	account := s.limiter.NewKey("company-options", a.AccountID.String())
	if err := s.limiter.Allow(ctx, account, optionsPerAccount, optionsWindow); err != nil {
		return CompanyOptions{}, err
	}
	address := s.limiter.NewKey("company-options-client", ratelimit.ClientBucket(client))
	if err := s.limiter.Allow(ctx, address, optionsPerClient, optionsWindow); err != nil {
		return CompanyOptions{}, err
	}
	var rows []listRow
	err := db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
		rows, err = listOptions(ctx, tx, in)
		return err
	})
	if err != nil {
		return CompanyOptions{}, err
	}
	out := CompanyOptions{Items: make([]CompanyOption, len(rows))}
	for i, row := range rows {
		out.Items[i] = CompanyOption{ID: row.ID, Label: row.Name, Hint: row.Code}
	}
	return out, nil
}

// Profile returns one Company, also an inactive one. In the Company mode the id is the Company of the actor.
// Errors: ErrNotFound.
func (s *Service) Profile(ctx context.Context, id uuid.UUID) (CompanyDTO, error) {
	var row store.Company
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		row, err = find(ctx, tx, id)
		return err
	})
	return toDTO(row), err
}

// Add makes an active Company. Errors: ErrLimitReached, ErrCodeTaken.
func (s *Service) Add(ctx context.Context, a actor.Actor, in CompanyInput) (CompanyDTO, error) {
	id := uuid.NewV7()
	return s.write(ctx, id, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		if err := checkRoom(ctx, tx); err != nil {
			return store.Company{}, nil, err
		}
		row, err := insert(ctx, tx, store.InsertCompanyParams{
			ID: id, Code: in.Code, Name: in.Name,
			Address: optional(in.Address), Phone: optional(in.Phone), Email: optional(in.Email),
		})
		return row, &audit.Entry{Actor: a, Action: "company.added"}, err
	})
}

// Change writes the fields that were sent, for both modes. Without a new value it returns the present record, which keeps
// its version: another open form does not become stale for nothing.
// Errors: ErrNotFound, ErrInactive, ErrStaleVersion, ErrCodeTaken.
func (s *Service) Change(ctx context.Context, a actor.Actor, id uuid.UUID, in CompanyChangeInput) (CompanyDTO, error) {
	return s.write(ctx, id, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		// The lock keeps the old values true for the list of the changed fields.
		before, err := lock(ctx, tx, id)
		if err != nil {
			return store.Company{}, nil, err
		}
		if err := changeable(before, in.Version); err != nil {
			return store.Company{}, nil, err
		}
		next := merge(before, in)
		changed := changedFields(before, next)
		if len(changed) == 0 {
			return before, nil, nil
		}
		after, err := update(ctx, tx, store.UpdateActiveCompanyParams{
			ID: id, Version: in.Version,
			Code: next.Code, Name: next.Name, Address: next.Address, Phone: next.Phone, Email: next.Email,
		})
		return after, &audit.Entry{Actor: a, Action: "company.changed", Changed: changed}, err
	})
}

// Deactivate closes the Company in both apps. No session ends: each request refuses an inactive Company (BR5).
// Errors: ErrNotFound, ErrInactive, ErrStaleVersion.
func (s *Service) Deactivate(ctx context.Context, a actor.Actor, id uuid.UUID, in CompanyDeactivationInput) (CompanyDTO, error) {
	return s.changeStatus(ctx, a, statusChange{action: "company.deactivated", reason: in.Reason}, store.ChangeCompanyStatusParams{
		ID: id, Version: in.Version, OldStatus: statusActive, NewStatus: statusInactive,
	})
}

// Activate opens the Company again. Errors: ErrNotFound, ErrActive, ErrStaleVersion.
func (s *Service) Activate(ctx context.Context, a actor.Actor, id uuid.UUID, in CompanyActivationInput) (CompanyDTO, error) {
	return s.changeStatus(ctx, a, statusChange{action: "company.activated", reason: in.Reason}, store.ChangeCompanyStatusParams{
		ID: id, Version: in.Version, OldStatus: statusInactive, NewStatus: statusActive,
	})
}

// statusChange is what the audit log says about a change of the status.
type statusChange struct {
	action string
	reason string
}

func (s *Service) changeStatus(ctx context.Context, a actor.Actor, change statusChange, params store.ChangeCompanyStatusParams) (CompanyDTO, error) {
	return s.write(ctx, params.ID, func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error) {
		row, err := changeStatus(ctx, tx, params)
		return row, &audit.Entry{
			Actor: a, Action: change.action, Changed: []string{"status"},
			Details: map[string]any{"before": params.OldStatus, "after": params.NewStatus, "reason": change.reason},
		}, err
	})
}

// write runs one change of a Company and its audit entry in one transaction. The entry belongs to that Company, also when
// a Group actor makes the change, and the policy of the log takes it only with the Company set. No entry means that
// nothing changed.
func (s *Service) write(
	ctx context.Context, id uuid.UUID, change func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error),
) (CompanyDTO, error) {
	var out CompanyDTO
	err := db.InCompany(ctx, s.pool, id, func(ctx context.Context, tx pgx.Tx) error {
		row, entry, err := change(ctx, tx)
		if err != nil {
			return err
		}
		out = toDTO(row)
		if entry == nil {
			return nil
		}
		entry.EntityID, entry.Actor.CompanyID = id, id
		return audit.Record(ctx, tx, *entry)
	})
	return out, err
}

// merge puts the sent fields over the present ones. An empty text removes an optional field.
func merge(before store.Company, in CompanyChangeInput) store.Company {
	next := before
	if in.Code != nil {
		next.Code = *in.Code
	}
	if in.Name != nil {
		next.Name = *in.Name
	}
	if in.Address != nil {
		next.Address = optional(*in.Address)
	}
	if in.Phone != nil {
		next.Phone = optional(*in.Phone)
	}
	if in.Email != nil {
		next.Email = optional(*in.Email)
	}
	return next
}

// changeable checks a locked row, for a change that may write nothing. The order is the one of whyUnchanged.
func changeable(row store.Company, version int32) error {
	switch {
	case row.Status != statusActive:
		return ErrInactive
	case row.Version != version:
		return ErrStaleVersion
	default:
		return nil
	}
}

// changedFields names the fields with another value, never the value (S28).
func changedFields(before, after store.Company) []string {
	var names []string
	for _, field := range []struct {
		name          string
		before, after string
	}{
		{"code", before.Code, after.Code},
		{"name", before.Name, after.Name},
		{"address", text(before.Address), text(after.Address)},
		{"phone", text(before.Phone), text(after.Phone)},
		{"email", text(before.Email), text(after.Email)},
	} {
		if field.before != field.after {
			names = append(names, field.name)
		}
	}
	return names
}

// optional stores an empty text as NULL, and text reads it back.
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
