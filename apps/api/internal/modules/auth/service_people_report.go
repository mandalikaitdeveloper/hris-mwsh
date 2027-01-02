package auth

import (
	"context"
	"net/netip"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/report"
)

// reportAction names the audit entry of a report of people.
type reportAction string

const (
	actionPeopleExported reportAction = "auth.people_exported"
	actionPeoplePrinted  reportAction = "auth.people_printed"
)

// The labels equal the ones of the list in hr-web.
var accessLabels = map[string]string{stateNoPassword: "Belum Aktif", stateActive: "Aktif", stateClosed: "Ditutup"} //nolint:gosec // labels of a state, not a password

// reportedPerson is a row of a report. The role is empty for a person without one.
type reportedPerson struct {
	personRow
	role string
}

// peopleColumns is every column of a report. The email is in none of them.
func peopleColumns(roleLabel string) []report.Column[reportedPerson] {
	return []report.Column[reportedPerson]{
		// The app shows a username in capitals.
		{Key: "username", Label: "Nama Pengguna", Cell: func(row reportedPerson) string { return strings.ToUpper(row.Username) }},
		{Key: "name", Label: "Nama", Cell: func(row reportedPerson) string { return row.DisplayName }},
		{Key: "role", Label: roleLabel, Cell: func(row reportedPerson) string { return row.role }},
		{Key: "access", Label: "Status Akses", Cell: func(row reportedPerson) string {
			return accessLabels[stateOf(row.Active, row.HasPassword)]
		}},
	}
}

// reportAccounts returns the people with a Jabatan in the Company of the caller (S09). Errors: the ones of report.Maker
// and report.Read.
func (s *Service) reportAccounts(
	ctx context.Context, caller actor.Actor, client netip.Addr, action reportAction, in AccountReport,
) (report.Table, error) {
	return s.reports.Make(ctx, peopleRun(caller, client, action, in, nil), func(ctx context.Context) (report.Table, error) {
		var people []reportedPerson
		err := db.ListRead(ctx, s.pool, caller.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
			scope, err := s.companyScope(ctx, tx, caller.CompanyID)
			if err != nil {
				return err
			}
			rows, err := readPeople(ctx, tx, scope, in)
			if err != nil {
				return err
			}
			roles, err := s.rights.CompanyRolesOf(ctx, tx, caller.CompanyID, idsOf(rows))
			people = withRoles(rows, func(id uuid.UUID) string { return roles[id].Name })
			return err
		})
		if err != nil {
			return report.Table{}, err
		}
		return report.Fill(peopleColumns("Jabatan"), in.Columns, people)
	})
}

// reportGroupAccounts returns the people of every Company, or of one active Company (ADR 0028). Errors: the ones of
// reportAccounts, organization.ErrCompanyNotFound.
func (s *Service) reportGroupAccounts(
	ctx context.Context, caller actor.Actor, client netip.Addr, action reportAction, in GroupAccountReport,
) (report.Table, error) {
	run := peopleRun(caller, client, action, in.AccountReport, in.CompanyID)
	return s.reports.Make(ctx, run, func(ctx context.Context) (report.Table, error) {
		var people []reportedPerson
		err := db.ListRead(ctx, s.pool, shownCompany(in.CompanyID), func(ctx context.Context, tx pgx.Tx) error {
			scope, err := s.groupScope(ctx, tx, in.CompanyID)
			if err != nil {
				return err
			}
			rows, err := readPeople(ctx, tx, scope, in.AccountReport)
			if err != nil {
				return err
			}
			roles, err := s.rights.GroupRolesOf(ctx, tx, idsOf(rows))
			people = withRoles(rows, func(id uuid.UUID) string { return roles[id].Name })
			return err
		})
		if err != nil {
			return report.Table{}, err
		}
		return report.Fill(peopleColumns("Role Grup"), in.Columns, people)
	})
}

func readPeople(ctx context.Context, tx pgx.Tx, scope peopleScope, in AccountReport) ([]personRow, error) {
	query, err := peopleQuery(scope, in.AccountFilter)
	if err != nil {
		return nil, err
	}
	query.IDs = in.IDs
	return report.Read[personRow](ctx, tx, query)
}

func withRoles(rows []personRow, roleOf func(uuid.UUID) string) []reportedPerson {
	people := make([]reportedPerson, len(rows))
	for i, row := range rows {
		people[i] = reportedPerson{personRow: row, role: roleOf(row.ID)}
	}
	return people
}

// peopleRun names the filters in use. A search text can hold a name, so no value goes into the audit entry (S28).
func peopleRun(caller actor.Actor, client netip.Addr, action reportAction, in AccountReport, companyID *uuid.UUID) report.Run {
	run := report.Run{Actor: caller, Client: client, Action: string(action), Selected: len(in.IDs) > 0}
	if in.Q != "" {
		run.Filters = append(run.Filters, "q")
	}
	if in.Access != "" {
		run.Filters = append(run.Filters, "access")
	}
	if companyID != nil {
		run.Filters = append(run.Filters, "company_id")
	}
	return run
}
