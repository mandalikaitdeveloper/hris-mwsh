package auth

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

const peopleFile = "pengguna"

type accountReportInput struct {
	Body AccountReport
}

type groupAccountReportInput struct {
	Body GroupAccountReport
}

type printOutput struct {
	Body report.Print
}

func (h *handlers) exportAccounts(ctx context.Context, in *accountReportInput) (*report.File, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountExport); err != nil {
		return nil, err
	}
	return peopleCSV(h.svc.reportAccounts(ctx, caller, httpserver.ClientAddr(ctx), actionPeopleExported, in.Body))
}

func (h *handlers) printAccounts(ctx context.Context, in *accountReportInput) (*printOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountExport); err != nil {
		return nil, err
	}
	return peoplePrint(h.svc.reportAccounts(ctx, caller, httpserver.ClientAddr(ctx), actionPeoplePrinted, in.Body))
}

func (h *handlers) exportGroupAccounts(ctx context.Context, in *groupAccountReportInput) (*report.File, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupExport); err != nil {
		return nil, err
	}
	return peopleCSV(h.svc.reportGroupAccounts(ctx, caller, httpserver.ClientAddr(ctx), actionPeopleExported, in.Body))
}

func (h *handlers) printGroupAccounts(ctx context.Context, in *groupAccountReportInput) (*printOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupExport); err != nil {
		return nil, err
	}
	return peoplePrint(h.svc.reportGroupAccounts(ctx, caller, httpserver.ClientAddr(ctx), actionPeoplePrinted, in.Body))
}

func peopleCSV(table report.Table, err error) (*report.File, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return report.NewFile(peopleFile, table)
}

func peoplePrint(table report.Table, err error) (*printOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &printOutput{Body: report.NewPrint(table)}, nil
}
