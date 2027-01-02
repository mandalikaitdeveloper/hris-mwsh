package organization

import (
	"cmp"
	"context"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/localtime"
	"hris/api/internal/platform/permission"
)

// The methods of this file change the dated Jabatan of an Employee in the transaction of the module employee (A02,
// ADR 0031). Before the call, that module holds these locks in this order: the Account of the Employee when it has one
// (auth.LockEmployeeAccount), LockStructure, then the row of the Employee (docs/modules/employee/flow.md → Locks). It also checks that each day lies in an employment period. Each method checks
// the rights of the caller itself and writes its audit entries.
//
// The rows of an Employee follow each other without a gap: a row ends on the first day of the next one, at the same
// instant. Only the end of the employment leaves the last row with an end of its own.

// maxEmployeeRoles is the limit of docs/modules/employee/data.md. The history is read complete.
const maxEmployeeRoles = 200

// EmployeeRoleGrant names a Jabatan that an Employee holds from a day on.
type EmployeeRoleGrant struct {
	CompanyID, EmployeeID, RoleID uuid.UUID
	From                          localtime.Date
	Zone                          *time.Location // of the main Location on that day (D18)
	// Reason is required in the Group mode when rights move (BR18). It is optional otherwise.
	Reason Reason
}

// EmployeeRoleCorrection replaces the Jabatan and the first day of a stored row.
type EmployeeRoleCorrection struct {
	CompanyID, EmployeeID, AssignmentID uuid.UUID
	RoleID                              uuid.UUID
	From                                localtime.Date
	Zone                                *time.Location
	Reason                              Reason
}

// EmployeeRoleRemoval names a row that has not started.
type EmployeeRoleRemoval struct {
	CompanyID, EmployeeID, AssignmentID uuid.UUID
	Reason                              Reason
}

// EmployeeRole is one row of the history. To is the first day on which it no longer holds.
type EmployeeRole struct {
	ID, RoleID, DivisionID uuid.UUID
	Name                   string // "Division · Position"
	From                   localtime.Date
	To                     *localtime.Date
	StartsAt               time.Time
	EndsAt                 *time.Time
	// Started and Ended compare the instants with the time of the database.
	Started, Ended bool
}

// EmployeeRolesOf returns every row of each Employee, the oldest first. The transaction shows that Company. An Employee
// without a row is missing in the answer. It checks no right: the operation of the caller does.
func (s *Service) EmployeeRolesOf(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, employeeIDs []uuid.UUID,
) (map[uuid.UUID][]EmployeeRole, error) {
	return employeeRolesOf(ctx, tx, companyID, employeeIDs)
}

// LockStructure takes the lock of the structure of the Company. A Jabatan is then not deleted until the end of the
// transaction. It comes after the Account and before the Employee.
func (s *Service) LockStructure(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	return lockStructure(ctx, tx, companyID)
}

// GiveEmployeeRole adds a row. It ends the row that holds on that day, and it holds until that one would have ended (BR16).
// The Jabatan that already holds on that day changes nothing. A Jabatan for access of the same person in this Company ends
// now: the dated one replaces it (ADR 0031). Errors: ErrCompanyNotFound, ErrRoleNotFound,
// ErrRoleDayTaken, ErrTooManyEmployeeRoles, ErrReasonRequired, and permission_denied for the own record and for rights
// that the caller may not give or take (BR19).
func (s *Service) GiveEmployeeRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in EmployeeRoleGrant) error {
	who := employeeOf{in.CompanyID, in.EmployeeID}
	return s.changeEmployeeRoles(ctx, tx, caller, who, in.Reason, func(rows []EmployeeRole) (rolePlan, error) {
		startsAt := in.From.Start(in.Zone)
		added := store.InsertEmployeeRoleParams{
			ID: uuid.NewV7(), CompanyID: in.CompanyID, EmployeeID: in.EmployeeID, RoleID: in.RoleID, ValidFrom: in.From, StartsAt: startsAt,
		}
		plan := rolePlan{given: []datedRole{{in.RoleID, in.From}}}
		insert := func(ctx context.Context, tx pgx.Tx) error { return insertEmployeeRole(ctx, tx, added) }

		next := slices.IndexFunc(rows, func(row EmployeeRole) bool { return row.From.Compare(in.From) >= 0 })
		switch {
		case next >= 0 && rows[next].From == in.From:
			return rolePlan{}, ErrRoleDayTaken
		case len(rows) >= maxEmployeeRoles:
			return rolePlan{}, ErrTooManyEmployeeRoles
		case next >= 0:
			added.ValidTo, added.EndsAt = &rows[next].From, &rows[next].StartsAt
		}
		at := holdingOn(rows, in.From)
		if at < 0 {
			plan.steps = []step{insert}
			return plan, nil
		}
		held := rows[at]
		if held.RoleID == in.RoleID {
			return rolePlan{}, nil
		}
		added.ValidTo, added.EndsAt = held.To, held.EndsAt
		plan.taken = []datedRole{{held.RoleID, in.From}}
		plan.steps = []step{endRow(in.CompanyID, held.ID, &in.From, &startsAt), insert}
		return plan, nil
	})
}

// CorrectEmployeeRole changes the Jabatan or the first day of a row. The row before it then ends on the new day. Without a
// difference it writes nothing. Errors: ErrEmployeeRoleNotFound, ErrFirstRole for another first day of the first row of an
// employment, ErrRoleDayTaken for a day that the row before it or the row itself does not leave free, and the errors of
// GiveEmployeeRole.
func (s *Service) CorrectEmployeeRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in EmployeeRoleCorrection) error {
	who := employeeOf{in.CompanyID, in.EmployeeID}
	return s.changeEmployeeRoles(ctx, tx, caller, who, in.Reason, func(rows []EmployeeRole) (rolePlan, error) {
		at := indexOf(rows, in.AssignmentID)
		if at < 0 {
			return rolePlan{}, ErrEmployeeRoleNotFound
		}
		row := rows[at]
		moved := row.From != in.From
		if !moved && row.RoleID == in.RoleID {
			return rolePlan{}, nil
		}
		startsAt := row.StartsAt // it stays as it was at the save, also when the zone changed since
		if moved {
			startsAt = in.From.Start(in.Zone)
		}
		plan := rolePlan{
			taken: []datedRole{{row.RoleID, row.From}}, given: []datedRole{{in.RoleID, in.From}},
			steps: []step{func(ctx context.Context, tx pgx.Tx) error {
				return setEmployeeRoleStart(ctx, tx, store.SetEmployeeRoleStartParams{
					CompanyID: in.CompanyID, ID: row.ID, RoleID: in.RoleID, ValidFrom: in.From, StartsAt: startsAt,
				})
			}},
		}
		if !moved {
			return plan, nil
		}
		if !followsAnother(rows, at) {
			return rolePlan{}, ErrFirstRole
		}
		before := rows[at-1]
		if in.From.Compare(before.From) <= 0 || row.To != nil && in.From.Compare(*row.To) >= 0 {
			return rolePlan{}, ErrRoleDayTaken
		}
		// The constraint checks each statement, so the row that gets shorter comes first.
		border := endRow(in.CompanyID, before.ID, &in.From, &startsAt)
		if in.From.Compare(row.From) < 0 {
			plan.steps = append([]step{border}, plan.steps...)
		} else {
			plan.steps = append(plan.steps, border)
		}
		plan.taken = append(plan.taken, datedRole{before.RoleID, in.From})
		return plan, nil
	})
}

// TakeBackEmployeeRole deletes a row that has not started, and the row before it goes on. Errors: ErrEmployeeRoleNotFound,
// ErrRoleStarted, ErrFirstRole for the first row of an employment, and the errors of GiveEmployeeRole.
func (s *Service) TakeBackEmployeeRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in EmployeeRoleRemoval) error {
	who := employeeOf{in.CompanyID, in.EmployeeID}
	return s.changeEmployeeRoles(ctx, tx, caller, who, in.Reason, func(rows []EmployeeRole) (rolePlan, error) {
		at := indexOf(rows, in.AssignmentID)
		switch {
		case at < 0:
			return rolePlan{}, ErrEmployeeRoleNotFound
		case rows[at].Started:
			return rolePlan{}, ErrRoleStarted
		case !followsAnother(rows, at):
			return rolePlan{}, ErrFirstRole
		}
		row, before := rows[at], rows[at-1]
		return rolePlan{
			taken: []datedRole{{row.RoleID, row.From}}, given: []datedRole{{before.RoleID, before.From}},
			steps: []step{deleteRows(who, []uuid.UUID{row.ID}), endRow(in.CompanyID, before.ID, row.To, row.EndsAt)},
		}, nil
	})
}

// changeEmployeeRoles runs one change of the rows with the checks that each one needs. decide returns an empty plan when
// nothing changes.
func (s *Service) changeEmployeeRoles(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, who employeeOf, reason Reason, decide func(rows []EmployeeRole) (rolePlan, error),
) error {
	return s.inPlace(caller, who.companyID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := rowsForChange(ctx, tx, caller, who)
		if err != nil {
			return err
		}
		plan, err := decide(rows)
		if err != nil || len(plan.steps) == 0 {
			return err
		}
		if err := plan.endAccess(ctx, tx, who); err != nil {
			return err
		}
		keys, err := shareCompanyRoles(ctx, tx, who.companyID, plan.roles())
		if err != nil {
			return err
		}
		by, err := s.currentGiver(ctx, tx, caller, who.companyID)
		if err != nil {
			return err
		}
		if !by.mayMoveCompanyKeys(keys) {
			return apierror.PermissionDenied()
		}
		if by.forGroup && len(ofScope(keys, permission.Company)) > 0 && !reason.Known() {
			return ErrReasonRequired
		}
		return plan.run(ctx, tx, at(caller, who.companyID), who, reason)
	})(ctx, tx)
}

// rowsForChange reads the rows of an Employee. Nobody changes the own Jabatan (BR19). Errors: permission_denied.
func rowsForChange(ctx context.Context, tx pgx.Tx, caller actor.Actor, who employeeOf) ([]EmployeeRole, error) {
	own, err := isEmployeeOfAccount(ctx, tx, who, caller.AccountID)
	if err != nil {
		return nil, err
	}
	if own {
		return nil, apierror.PermissionDenied()
	}
	rows, err := employeeRolesOf(ctx, tx, who.companyID, []uuid.UUID{who.employeeID})
	return rows[who.employeeID], err
}

// employeeOf names an Employee with its Company.
type employeeOf struct {
	companyID, employeeID uuid.UUID
}

type step = func(ctx context.Context, tx pgx.Tx) error

// datedRole is a Jabatan that somebody gets or loses from a day on.
type datedRole struct {
	roleID uuid.UUID
	day    localtime.Date
}

// rolePlan is what one change writes: the steps in an order that the constraint accepts, and the Jabatan whose rights
// move.
type rolePlan struct {
	taken, given []datedRole
	steps        []step
	// accessTaken is the Jabatan for access that ends with the change, or the nil UUID.
	accessTaken uuid.UUID
}

// endAccess adds the end of the Jabatan for access, so its rights count as taken and never add to the dated ones.
func (p *rolePlan) endAccess(ctx context.Context, tx pgx.Tx, who employeeOf) error {
	access, held, err := accessRoleOfEmployee(ctx, tx, who)
	if err != nil || !held {
		return err
	}
	p.accessTaken = access.RoleID
	p.steps = append(p.steps, func(ctx context.Context, tx pgx.Tx) error {
		return deleteCompanyRoleHolder(ctx, tx, who.companyID, access.AccountID)
	})
	return nil
}

// roles returns each Jabatan of the plan once.
func (p rolePlan) roles() []uuid.UUID {
	ids := each(slices.Concat(p.taken, p.given), func(one datedRole) uuid.UUID { return one.roleID })
	if p.accessTaken != uuid.Nil() {
		ids = append(ids, p.accessTaken)
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return cmp.Compare(a.String(), b.String()) })
	return slices.Compact(ids)
}

func (p rolePlan) run(ctx context.Context, tx pgx.Tx, caller actor.Actor, who employeeOf, reason Reason) error {
	for _, write := range p.steps {
		if err := write(ctx, tx); err != nil {
			return err
		}
	}
	if p.accessTaken != uuid.Nil() {
		err := audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: "organization.role_taken", EntityID: p.accessTaken, Details: map[string]any{"employee_id": who.employeeID},
		})
		if err != nil {
			return err
		}
	}
	for _, part := range []struct {
		action string
		roles  []datedRole
	}{{"organization.role_taken", p.taken}, {"organization.role_given", p.given}} {
		for _, one := range part.roles {
			details := map[string]any{"employee_id": who.employeeID, "valid_from": one.day}
			if reason.Known() {
				details["reason"] = reason
			}
			if err := audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: part.action, EntityID: one.roleID, Details: details}); err != nil {
				return err
			}
		}
	}
	return nil
}

func endRow(companyID, id uuid.UUID, to *localtime.Date, endsAt *time.Time) step {
	return func(ctx context.Context, tx pgx.Tx) error {
		return setEmployeeRoleEnd(ctx, tx, store.SetEmployeeRoleEndParams{CompanyID: companyID, ID: id, ValidTo: to, EndsAt: endsAt})
	}
}

func deleteRows(who employeeOf, ids []uuid.UUID) step {
	return func(ctx context.Context, tx pgx.Tx) error { return deleteEmployeeRoles(ctx, tx, who, ids) }
}

func indexOf(rows []EmployeeRole, id uuid.UUID) int {
	return slices.IndexFunc(rows, func(row EmployeeRole) bool { return row.ID == id })
}

// holdingOn returns the row that holds on the day, or -1.
func holdingOn(rows []EmployeeRole, day localtime.Date) int {
	return slices.IndexFunc(rows, func(row EmployeeRole) bool {
		return row.From.Compare(day) <= 0 && (row.To == nil || row.To.Compare(day) > 0)
	})
}

// followsAnother reports whether the row before this one ends on its first day. The first row of each employment follows
// none: another first day would leave a day without a Jabatan (BR16).
func followsAnother(rows []EmployeeRole, at int) bool {
	return at > 0 && rows[at-1].To != nil && *rows[at-1].To == rows[at].From
}
