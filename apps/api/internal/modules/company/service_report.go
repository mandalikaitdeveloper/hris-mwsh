package company

import (
	"context"
	"net/netip"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/report"
)

// reportAction names the audit entry of a report of Companies.
type reportAction string

const (
	actionListExported reportAction = "company.list_exported"
	actionListPrinted  reportAction = "company.list_printed"
)

// The labels equal the ones of the list in hr-web.
var statusLabels = map[string]string{"active": "Aktif", "inactive": "Nonaktif"}

var reportColumns = []report.Column[listRow]{
	{Key: "code", Label: "Kode", Cell: func(row listRow) string { return row.Code }},
	{Key: "name", Label: "Nama", Cell: func(row listRow) string { return row.Name }},
	{Key: "status", Label: "Status", Cell: func(row listRow) string { return statusLabels[row.Status] }},
}

// report returns the Companies of the filter, or the selected ones. Errors: the ones of report.Maker and report.Read.
func (s *Service) report(
	ctx context.Context, caller actor.Actor, client netip.Addr, action reportAction, in CompanyReport,
) (report.Table, error) {
	run := report.Run{Actor: caller, Client: client, Action: string(action), Selected: len(in.IDs) > 0}
	if in.Q != "" {
		run.Filters = append(run.Filters, "q")
	}
	if in.Status != "" {
		run.Filters = append(run.Filters, "status")
	}
	return s.reports.Make(ctx, run, func(ctx context.Context) (report.Table, error) {
		query, err := listQuery(in.Q, in.Status, in.Sort)
		if err != nil {
			return report.Table{}, err
		}
		query.IDs = in.IDs
		var rows []listRow
		err = db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
			rows, err = report.Read[listRow](ctx, tx, query)
			return err
		})
		if err != nil {
			return report.Table{}, err
		}
		return report.Fill(reportColumns, in.Columns, rows)
	})
}
