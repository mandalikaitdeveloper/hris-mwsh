package organization

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/localtime"
)

// The methods of this file follow a change of the employment or of the main Location. The caller holds the same locks as
// for the other changes of the dated Jabatan.

// EmployeeRolesEnd is the end of an employment. EndsAt is the end of the last day in the zone of the main Location, or the
// time of the action for an end that holds at once (BR23).
type EmployeeRolesEnd struct {
	CompanyID, EmployeeID uuid.UUID
	LastDay               localtime.Date
	EndsAt                time.Time
}

// EmployeeRolesReopening takes back the end with this last day.
type EmployeeRolesReopening struct {
	CompanyID, EmployeeID uuid.UUID
	LastDay               localtime.Date
}

// EmployeeRoleZones gives the zone of the main Location of each day.
type EmployeeRoleZones struct {
	CompanyID, EmployeeID uuid.UUID
	On                    func(day localtime.Date) *time.Location
}

// EndEmployeeRoles ends the Jabatan of the last day, and deletes each row that starts later. It asks for no right to take
// the Jabatan: the right to end an employment is its own one, and the caller checks it. Errors: ErrCompanyNotFound, and
// permission_denied for the own record.
func (s *Service) EndEmployeeRoles(ctx context.Context, tx pgx.Tx, caller actor.Actor, in EmployeeRolesEnd) error {
	who := employeeOf{in.CompanyID, in.EmployeeID}
	return s.inPlace(caller, in.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := rowsForChange(ctx, tx, caller, who)
		if err != nil {
			return err
		}
		var plan rolePlan
		var later []uuid.UUID
		for _, row := range rows {
			if row.From.Compare(in.LastDay) > 0 {
				later = append(later, row.ID)
				plan.taken = append(plan.taken, datedRole{row.RoleID, row.From})
			}
		}
		if len(later) > 0 {
			plan.steps = append(plan.steps, deleteRows(who, later))
		}
		if held := holdingOn(rows, in.LastDay); held >= 0 {
			to := in.LastDay.AddDays(1)
			plan.steps = append(plan.steps, endRow(in.CompanyID, rows[held].ID, &to, &in.EndsAt))
			plan.taken = append(plan.taken, datedRole{rows[held].RoleID, to})
		}
		return plan.run(ctx, tx, at(caller, in.CompanyID), who, "")
	})(ctx, tx)
}

// ReopenEmployeeRoles opens the row that ended on the last day. A row that the end deleted stays deleted (flow.md of
// employee). Like the end, it asks for no right to give. Errors: ErrCompanyNotFound, ErrEmployeeRoleNotFound when the last
// row ends on another day, and permission_denied for the own record.
func (s *Service) ReopenEmployeeRoles(ctx context.Context, tx pgx.Tx, caller actor.Actor, in EmployeeRolesReopening) error {
	who := employeeOf{in.CompanyID, in.EmployeeID}
	return s.inPlace(caller, in.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := rowsForChange(ctx, tx, caller, who)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrEmployeeRoleNotFound
		}
		last := rows[len(rows)-1]
		if last.To == nil || *last.To != in.LastDay.AddDays(1) {
			return ErrEmployeeRoleNotFound
		}
		plan := rolePlan{
			given: []datedRole{{last.RoleID, last.From}}, steps: []step{endRow(in.CompanyID, last.ID, nil, nil)},
		}
		return plan.run(ctx, tx, at(caller, in.CompanyID), who, "")
	})(ctx, tx)
}

// MoveEmployeeRoleZones computes each instant that has not passed again, after the main Location changed (data.md of
// employee → Dates and instants). The days stay, so it writes no audit entry: the change of the Location has one.
func (s *Service) MoveEmployeeRoleZones(ctx context.Context, tx pgx.Tx, in EmployeeRoleZones) error {
	found, err := employeeRolesOf(ctx, tx, in.CompanyID, []uuid.UUID{in.EmployeeID})
	if err != nil {
		return err
	}
	rows := found[in.EmployeeID]
	var starts, ends movedInstants
	for i, row := range rows {
		if !row.Started {
			starts.add(row.ID, row.From.Start(in.On(row.From)))
		}
		if row.To == nil || row.Ended {
			continue
		}
		zoneDay := row.To.AddDays(-1) // the last day of an employment has the Location of that day
		if i+1 < len(rows) && followsAnother(rows, i+1) {
			zoneDay = *row.To // the next row starts at this very instant
		}
		ends.add(row.ID, row.To.Start(in.On(zoneDay)))
	}
	return moveEmployeeRoleInstants(ctx, tx, in.CompanyID, starts, ends)
}

// movedInstants holds the new instant of each row, in two lists of one length.
type movedInstants struct {
	ids      []uuid.UUID
	instants []time.Time
}

func (m *movedInstants) add(id uuid.UUID, instant time.Time) {
	m.ids, m.instants = append(m.ids, id), append(m.instants, instant)
}
