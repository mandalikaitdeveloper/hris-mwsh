package organization

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The operations of one Company: /hr/organization. The Company is the checked one of the caller (S09).

func (h *handlers) getOrganization(ctx context.Context, _ *struct{}) (*organizationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationRead); err != nil {
		return nil, err
	}
	return h.structure(ctx, caller, caller.CompanyID)
}

func (h *handlers) addDivision(ctx context.Context, in *newDivisionInput) (*divisionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationWrite); err != nil {
		return nil, err
	}
	return h.newDivision(ctx, caller, caller.CompanyID, in.Body)
}

func (h *handlers) changeDivision(ctx context.Context, in *divisionChangeInput) (*divisionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationWrite); err != nil {
		return nil, err
	}
	return h.divisionChange(ctx, caller, caller.CompanyID, in.ID, in.Body)
}

func (h *handlers) removeDivision(ctx context.Context, in *idInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationDelete); err != nil {
		return nil, err
	}
	return h.divisionDelete(ctx, caller, caller.CompanyID, in.ID)
}

func (h *handlers) addCompanyRole(ctx context.Context, in *newCompanyRoleInput) (*companyRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationWrite); err != nil {
		return nil, err
	}
	return h.newCompanyRole(ctx, caller, caller.CompanyID, in.Body)
}

func (h *handlers) removeCompanyRole(ctx context.Context, in *idInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationDelete); err != nil {
		return nil, err
	}
	return h.companyRoleDelete(ctx, caller, caller.CompanyID, in.ID)
}

func (h *handlers) getCompanyRole(ctx context.Context, in *idInput) (*companyRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationRead); err != nil {
		return nil, err
	}
	return h.companyRole(ctx, caller, caller.CompanyID, in.ID)
}

func (h *handlers) replaceCompanyRoleKeys(ctx context.Context, in *roleKeysInput) (*companyRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationGrant); err != nil {
		return nil, err
	}
	return h.companyRoleKeys(ctx, caller, caller.CompanyID, in.ID, in.Body)
}

func (h *handlers) listCompanyRoleOptions(ctx context.Context, in *OptionQuery) (*roleOptionsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.RequireReference(permission.RefCompanyRole); err != nil {
		return nil, err
	}
	return h.companyRoleOptions(ctx, caller, caller.CompanyID, *in)
}
