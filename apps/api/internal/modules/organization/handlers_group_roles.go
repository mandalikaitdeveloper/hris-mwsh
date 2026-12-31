package organization

import (
	"context"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

// The Group roles hold the rights of the setup work. They have Group keys only (BR11).

type newGroupRoleInput struct {
	Body NewGroupRole
}

type groupRoleChangeInput struct {
	ID   uuid.UUID `path:"id"`
	Body GroupRoleChange
}

type groupRoleListOutput struct {
	Body GroupRoleList
}

type groupRoleOutput struct {
	Body GroupRoleDTO
}

type groupRoleRightsOutput struct {
	Body GroupRoleRightsDTO
}

func (h *handlers) listGroupRoles(ctx context.Context, _ *struct{}) (*groupRoleListOutput, error) {
	if err := actor.From(ctx).Require(permission.GroupRoleRead); err != nil {
		return nil, err
	}
	roles, err := h.svc.GroupRoles(ctx)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupRoleListOutput{Body: roles}, nil
}

func (h *handlers) addGroupRole(ctx context.Context, in *newGroupRoleInput) (*groupRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.GroupRoleWrite); err != nil {
		return nil, err
	}
	role, err := h.svc.AddGroupRole(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupRoleOutput{Body: role}, nil
}

func (h *handlers) getGroupRole(ctx context.Context, in *idInput) (*groupRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.GroupRoleRead); err != nil {
		return nil, err
	}
	role, err := h.svc.GroupRole(ctx, caller, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupRoleRightsOutput{Body: role}, nil
}

func (h *handlers) renameGroupRole(ctx context.Context, in *groupRoleChangeInput) (*groupRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.GroupRoleWrite); err != nil {
		return nil, err
	}
	role, err := h.svc.RenameGroupRole(ctx, caller, in.ID, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupRoleOutput{Body: role}, nil
}

func (h *handlers) replaceGroupRoleKeys(ctx context.Context, in *roleKeysInput) (*groupRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.GroupRoleGrant); err != nil {
		return nil, err
	}
	role, err := h.svc.SetGroupRoleKeys(ctx, caller, in.ID, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupRoleRightsOutput{Body: role}, nil
}

func (h *handlers) removeGroupRole(ctx context.Context, in *idInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.GroupRoleDelete); err != nil {
		return nil, err
	}
	if err := h.svc.DeleteGroupRole(ctx, caller, in.ID); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) listGroupRoleOptions(ctx context.Context, in *OptionQuery) (*roleOptionsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.RequireReference(permission.RefGroupRole); err != nil {
		return nil, err
	}
	options, err := h.svc.GroupRoleOptions(ctx, caller, *in, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &roleOptionsOutput{Body: options}, nil
}
