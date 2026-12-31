package organization

import (
	"context"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The Positions belong to the Group, so they have one address and Group keys only (BR3).

type newPositionInput struct {
	Body NewPosition
}

type positionChangeInput struct {
	ID   uuid.UUID `path:"id"`
	Body PositionChange
}

type positionOrderInput struct {
	Body PositionOrder
}

type positionOutput struct {
	Body PositionDTO
}

type positionListOutput struct {
	Body PositionList
}

func (h *handlers) listPositions(ctx context.Context, _ *struct{}) (*positionListOutput, error) {
	if err := actor.From(ctx).Require(permission.OrganizationSetupRead); err != nil {
		return nil, err
	}
	positions, err := h.svc.Positions(ctx)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &positionListOutput{Body: positions}, nil
}

func (h *handlers) addPosition(ctx context.Context, in *newPositionInput) (*positionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	position, err := h.svc.AddPosition(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &positionOutput{Body: position}, nil
}

func (h *handlers) renamePosition(ctx context.Context, in *positionChangeInput) (*positionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	position, err := h.svc.RenamePosition(ctx, caller, in.ID, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &positionOutput{Body: position}, nil
}

func (h *handlers) orderPositions(ctx context.Context, in *positionOrderInput) (*positionListOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	positions, err := h.svc.OrderPositions(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &positionListOutput{Body: positions}, nil
}

func (h *handlers) removePosition(ctx context.Context, in *idInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupDelete); err != nil {
		return nil, err
	}
	if err := h.svc.DeletePosition(ctx, caller, in.ID); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}
