package location

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The operations of the Group on the Locations of one Company: /hr/group/companies/{company_id}/locations.

func (h *handlers) listGroup(ctx context.Context, in *groupListInput) (*listOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupRead); err != nil {
		return nil, err
	}
	return h.listIn(ctx, caller, in.CompanyID, in.ListInput)
}

func (h *handlers) addGroup(ctx context.Context, in *newGroupInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Add(ctx, caller, in.CompanyID, in.Body))
}

func (h *handlers) getGroup(ctx context.Context, in *groupIDInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupRead); err != nil {
		return nil, err
	}
	return answer(h.svc.Get(ctx, caller, in.CompanyID, in.ID))
}

func (h *handlers) changeGroup(ctx context.Context, in *groupChangeInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Change(ctx, caller, in.CompanyID, in.ID, in.Body))
}

func (h *handlers) deactivateGroup(ctx context.Context, in *groupStatusInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Deactivate(ctx, caller, in.CompanyID, in.ID, in.Body.Version))
}

func (h *handlers) activateGroup(ctx context.Context, in *groupStatusInput) (*locationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return answer(h.svc.Activate(ctx, caller, in.CompanyID, in.ID, in.Body.Version))
}

func (h *handlers) removeGroup(ctx context.Context, in *groupDeleteInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupDelete); err != nil {
		return nil, err
	}
	return h.deleteIn(ctx, caller, in.CompanyID, in.ID, in.Version)
}
