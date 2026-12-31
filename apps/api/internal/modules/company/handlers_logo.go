package company

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

func (h *handlers) startLogo(ctx context.Context, in *startLogoInput) (*logoUploadOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	return started(h.svc.StartLogo(ctx, act, httpserver.ClientAddr(ctx), in.ID, in.Body))
}

func (h *handlers) completeLogo(ctx context.Context, in *completeLogoInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.CompleteLogo(ctx, act, httpserver.ClientAddr(ctx), in.ID, in.UploadID))
}

func (h *handlers) removeLogo(ctx context.Context, in *companyIDInput) (*struct{}, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanySetupWrite); err != nil {
		return nil, err
	}
	return removed(h.svc.RemoveLogo(ctx, act, in.ID))
}

// The Company mode has no Company in its input (S09).

func (h *handlers) startOwnLogo(ctx context.Context, in *startOwnLogoInput) (*logoUploadOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanyWrite); err != nil {
		return nil, err
	}
	return started(h.svc.StartLogo(ctx, act, httpserver.ClientAddr(ctx), act.CompanyID, in.Body))
}

func (h *handlers) completeOwnLogo(ctx context.Context, in *completeOwnLogoInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanyWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.CompleteLogo(ctx, act, httpserver.ClientAddr(ctx), act.CompanyID, in.UploadID))
}

func (h *handlers) removeOwnLogo(ctx context.Context, _ *struct{}) (*struct{}, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanyWrite); err != nil {
		return nil, err
	}
	return removed(h.svc.RemoveLogo(ctx, act, act.CompanyID))
}

func started(upload CompanyLogoUploadDTO, err error) (*logoUploadOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &logoUploadOutput{Body: upload}, nil
}

func removed(err error) (*struct{}, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil // 204 has no body
}
