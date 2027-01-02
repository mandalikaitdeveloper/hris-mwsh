package company

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/permission"
)

type handlers struct {
	svc *Service
}

type listOutput struct {
	Body pagination.NumberedPage[CompanySummaryDTO]
}

func (h *handlers) groupProfile(ctx context.Context, _ *struct{}) (*groupProfileOutput, error) {
	if err := actor.From(ctx).Require(permission.CompanySetupRead); err != nil {
		return nil, err
	}
	profile, err := h.svc.GroupProfile(ctx)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupProfileOutput{Body: profile}, nil
}

func (h *handlers) renameGroup(ctx context.Context, in *renameGroupInput) (*groupProfileOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	profile, err := h.svc.RenameGroup(ctx, act, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupProfileOutput{Body: profile}, nil
}

func (h *handlers) list(ctx context.Context, in *CompanyListInput) (*listOutput, error) {
	if err := actor.From(ctx).Require(permission.CompanySetupRead); err != nil {
		return nil, err
	}
	page, err := h.svc.List(ctx, *in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &listOutput{Body: page}, nil
}

func (h *handlers) options(ctx context.Context, in *CompanyOptionsInput) (*optionsOutput, error) {
	act := actor.From(ctx)
	if err := act.RequireReference(permission.RefCompany); err != nil {
		return nil, err
	}
	found, err := h.svc.Options(ctx, act, httpserver.ClientAddr(ctx), *in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &optionsOutput{Body: found}, nil
}

func (h *handlers) add(ctx context.Context, in *addInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Add(ctx, act, in.Body))
}

func (h *handlers) get(ctx context.Context, in *companyIDInput) (*companyOutput, error) {
	if err := actor.From(ctx).Require(permission.CompanySetupRead); err != nil {
		return nil, err
	}
	return answer(h.svc.Profile(ctx, in.ID))
}

func (h *handlers) change(ctx context.Context, in *changeInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Change(ctx, act, in.ID, in.Body))
}

func (h *handlers) deactivate(ctx context.Context, in *deactivateInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupChangeStatus); err != nil {
		return nil, err
	}
	return answer(h.svc.Deactivate(ctx, act, in.ID, in.Body))
}

func (h *handlers) activate(ctx context.Context, in *activateInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupChangeStatus); err != nil {
		return nil, err
	}
	return answer(h.svc.Activate(ctx, act, in.ID, in.Body))
}

func answer(found CompanyDTO, err error) (*companyOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &companyOutput{Body: found}, nil
}
