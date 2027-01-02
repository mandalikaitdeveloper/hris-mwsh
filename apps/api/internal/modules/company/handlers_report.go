package company

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

type reportInput struct {
	Body CompanyReport
}

type printOutput struct {
	Body report.Print
}

func (h *handlers) export(ctx context.Context, in *reportInput) (*report.File, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupExport); err != nil {
		return nil, err
	}
	table, err := h.svc.report(ctx, act, httpserver.ClientAddr(ctx), actionListExported, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return report.NewFile("perusahaan", table)
}

func (h *handlers) print(ctx context.Context, in *reportInput) (*printOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupExport); err != nil {
		return nil, err
	}
	table, err := h.svc.report(ctx, act, httpserver.ClientAddr(ctx), actionListPrinted, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &printOutput{Body: report.NewPrint(table)}, nil
}
