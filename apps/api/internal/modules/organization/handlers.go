package organization

import (
	"context"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
)

// Each structure operation has two addresses with one shared part (docs/modules/organization/api.md). The handler of a
// mode names its key and its Company, so the contract and the check stay side by side (H08).

type handlers struct {
	svc *Service
}

// The inputs repeat their path fields: Huma skips an embedded type that is not exported.

// inGroup is the address of a Company in the Group mode. The service checks that the Company is active.
type inGroup struct {
	CompanyID uuid.UUID `path:"company_id"`
}

type idInput struct {
	ID uuid.UUID `path:"id"`
}

type groupIDInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"id"`
}

type newDivisionInput struct {
	Body NewDivision
}

type newGroupDivisionInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	Body      NewDivision
}

type divisionChangeInput struct {
	ID   uuid.UUID `path:"id"`
	Body DivisionChange
}

type groupDivisionChangeInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"id"`
	Body      DivisionChange
}

type newCompanyRoleInput struct {
	Body NewCompanyRole
}

type newGroupCompanyRoleInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	Body      NewCompanyRole
}

type roleKeysInput struct {
	ID   uuid.UUID `path:"id"`
	Body RoleKeysInput
}

type groupCompanyRoleKeysInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"id"`
	Body      RoleKeysInput
}

type groupOptionsInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	OptionQuery
}

type companyRoleRightsOutput struct {
	Body CompanyRoleRightsDTO
}

type roleOptionsOutput struct {
	Body RoleOptionList
}

type organizationOutput struct {
	Body OrganizationDTO
}

type divisionOutput struct {
	Body DivisionDTO
}

type companyRoleOutput struct {
	Body CompanyRoleDTO
}

func (h *handlers) structure(ctx context.Context, caller actor.Actor, companyID uuid.UUID) (*organizationOutput, error) {
	structure, err := h.svc.Structure(ctx, caller, companyID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &organizationOutput{Body: structure}, nil
}

func (h *handlers) newDivision(ctx context.Context, caller actor.Actor, companyID uuid.UUID, in NewDivision) (*divisionOutput, error) {
	division, err := h.svc.AddDivision(ctx, caller, companyID, in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &divisionOutput{Body: division}, nil
}

func (h *handlers) divisionChange(
	ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, in DivisionChange,
) (*divisionOutput, error) {
	division, err := h.svc.ChangeDivision(ctx, caller, companyID, id, in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &divisionOutput{Body: division}, nil
}

func (h *handlers) divisionDelete(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) (*struct{}, error) {
	if err := h.svc.DeleteDivision(ctx, caller, companyID, id); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) newCompanyRole(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, in NewCompanyRole,
) (*companyRoleOutput, error) {
	role, err := h.svc.AddCompanyRole(ctx, caller, companyID, in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &companyRoleOutput{Body: role}, nil
}

func (h *handlers) companyRoleDelete(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) (*struct{}, error) {
	if err := h.svc.DeleteCompanyRole(ctx, caller, companyID, id); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) companyRole(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) (*companyRoleRightsOutput, error) {
	role, err := h.svc.CompanyRole(ctx, caller, companyID, id)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &companyRoleRightsOutput{Body: role}, nil
}

func (h *handlers) companyRoleKeys(
	ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, in RoleKeysInput,
) (*companyRoleRightsOutput, error) {
	role, err := h.svc.SetCompanyRoleKeys(ctx, caller, companyID, id, in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &companyRoleRightsOutput{Body: role}, nil
}

func (h *handlers) companyRoleOptions(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, query OptionQuery,
) (*roleOptionsOutput, error) {
	options, err := h.svc.CompanyRoleOptions(ctx, caller, companyID, query, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &roleOptionsOutput{Body: options}, nil
}
