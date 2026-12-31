package company

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The Company mode has no id in its input: the Company is the checked one of the actor (S09).

func (h *handlers) ownProfile(ctx context.Context, _ *struct{}) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanyRead); err != nil {
		return nil, err
	}
	return answer(h.svc.Profile(ctx, act.CompanyID))
}

func (h *handlers) changeOwnProfile(ctx context.Context, in *changeProfileInput) (*companyOutput, error) {
	act := actor.From(ctx)
	if err := act.Require(permission.CompanyWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Change(ctx, act, act.CompanyID, CompanyChangeInput{
		Name: in.Body.Name, Address: in.Body.Address, Phone: in.Body.Phone, Email: in.Body.Email, Version: in.Body.Version,
	}))
}
