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

// callLimit bounds the calls of one operation per minute (S15). A whole office can share one address, so that limit is
// higher.
type callLimit struct {
	operation             string
	perAccount, perClient int64
}

var optionsLimit = callLimit{operation: "company-options", perAccount: 120, perClient: 600}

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
	keys := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		keys[row.ID] = text(row.LogoKey)
	}
	logos := s.signLogos(ctx, keys)
	return pagination.Page(rows, in.Limit, byName, position, func(row listRow) CompanySummaryDTO {
		return toSummary(row, optional(logos[row.ID]))
	})
}

// Options returns at most 20 active Companies for a form of another module.
// Errors: rate_limited, and unavailable without Redis.
func (s *Service) Options(ctx context.Context, a actor.Actor, client netip.Addr, in CompanyOptionsInput) (CompanyOptions, error) {
	if err := s.countCall(ctx, a, client, optionsLimit); err != nil {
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

// countCall counts one call of the Account and of its address. Errors: rate_limited, and unavailable without Redis.
func (s *Service) countCall(ctx context.Context, a actor.Actor, client netip.Addr, limit callLimit) error {
	account := s.limiter.NewKey(limit.operation, a.AccountID.String())
	if err := s.limiter.Allow(ctx, account, limit.perAccount, time.Minute); err != nil {
		return err
	}
	address := s.limiter.NewKey(limit.operation+"-client", ratelimit.ClientBucket(client))
	return s.limiter.Allow(ctx, address, limit.perClient, time.Minute)
}

// Profile returns one Company, also an inactive one. In the Company mode the id is the Company of the actor.
// Errors: ErrNotFound.
func (s *Service) Profile(ctx context.Context, id uuid.UUID) (CompanyDTO, error) {
	var row store.Company
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		row, err = find(ctx, tx, id)
		return err
	})
	if err != nil {
		return CompanyDTO{}, err
	}
	return s.show(ctx, row), nil
}

// show signs the address of the logo, so it runs after the transaction (D03).
func (s *Service) show(ctx context.Context, row store.Company) CompanyDTO {
	logos := s.signLogos(ctx, map[uuid.UUID]string{row.ID: text(row.LogoKey)})
	return toDTO(row, optional(logos[row.ID]))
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

// companyChange is one step on a Company. No entry means that nothing changed.
type companyChange func(ctx context.Context, tx pgx.Tx) (store.Company, *audit.Entry, error)

// write runs a change and returns the Company after it.
func (s *Service) write(ctx context.Context, id uuid.UUID, change companyChange) (CompanyDTO, error) {
	row, err := s.commit(ctx, id, change)
	if err != nil {
		return CompanyDTO{}, err
	}
	return s.show(ctx, row), nil
}

// commit runs one change of a Company and its audit entry in one transaction. The entry belongs to that Company, also when
// a Group actor makes the change, and the policy of the log takes it only with the Company set.
func (s *Service) commit(ctx context.Context, id uuid.UUID, change companyChange) (store.Company, error) {
	var out store.Company
	err := db.InCompany(ctx, s.pool, id, func(ctx context.Context, tx pgx.Tx) error {
		row, entry, err := change(ctx, tx)
		if err != nil {
			return err
		}
		out = row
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
