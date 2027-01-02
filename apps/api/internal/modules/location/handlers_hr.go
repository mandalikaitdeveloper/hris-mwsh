package location

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The operations of one Company: /hr/locations. The Company is the checked one of the caller (S09).

func (h *handlers) list(ctx context.Context, in *listInput) (*listOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationRead); err != nil {
		return nil, err
	}
	return h.listIn(ctx, caller, caller.CompanyID, in.ListInput)
}

func (h *handlers) add(ctx context.Context, in *newInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Add(ctx, caller, caller.CompanyID, in.Body))
}

func (h *handlers) get(ctx context.Context, in *idInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationRead); err != nil {
		return nil, err
	}
	return answer(h.svc.Get(ctx, caller, caller.CompanyID, in.ID))
}

func (h *handlers) change(ctx context.Context, in *changeInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Change(ctx, caller, caller.CompanyID, in.ID, in.Body))
}

func (h *handlers) deactivate(ctx context.Context, in *statusInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Deactivate(ctx, caller, caller.CompanyID, in.ID, in.Body.Version))
}

func (h *handlers) activate(ctx context.Context, in *statusInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Activate(ctx, caller, caller.CompanyID, in.ID, in.Body.Version))
}

func (h *handlers) remove(ctx context.Context, in *deleteInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationDelete); err != nil {
		return nil, err
	}
	return h.deleteIn(ctx, caller, caller.CompanyID, in.ID, in.Version)
}
