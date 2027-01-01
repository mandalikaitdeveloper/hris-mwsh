package organization

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// The operations of the Group on the structure of one Company: /hr/group/companies/{company_id}/organization.

func (h *handlers) getGroupOrganization(ctx context.Context, in *inGroup) (*organizationOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupRead); err != nil {
		return nil, err
	}
	return h.structure(ctx, caller, in.CompanyID)
}

func (h *handlers) addGroupDivision(ctx context.Context, in *newGroupDivisionInput) (*divisionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	return h.newDivision(ctx, caller, in.CompanyID, in.Body)
}

func (h *handlers) changeGroupDivision(ctx context.Context, in *groupDivisionChangeInput) (*divisionOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	return h.divisionChange(ctx, caller, in.CompanyID, in.ID, in.Body)
}

func (h *handlers) removeGroupDivision(ctx context.Context, in *groupIDInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupDelete); err != nil {
		return nil, err
	}
	return h.divisionDelete(ctx, caller, in.CompanyID, in.ID)
}

func (h *handlers) addGroupCompanyRole(ctx context.Context, in *newGroupCompanyRoleInput) (*companyRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	return h.newCompanyRole(ctx, caller, in.CompanyID, in.Body)
}

func (h *handlers) removeGroupCompanyRole(ctx context.Context, in *groupIDInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupDelete); err != nil {
		return nil, err
	}
	return h.companyRoleDelete(ctx, caller, in.CompanyID, in.ID)
}

func (h *handlers) getGroupCompanyRole(ctx context.Context, in *groupIDInput) (*companyRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupRead); err != nil {
		return nil, err
	}
	return h.companyRole(ctx, caller, in.CompanyID, in.ID)
}

func (h *handlers) replaceGroupCompanyRoleKeys(ctx context.Context, in *groupCompanyRoleKeysInput) (*companyRoleRightsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupGrant); err != nil {
		return nil, err
	}
	return h.companyRoleKeys(ctx, caller, in.CompanyID, in.ID, in.Body)
}

func (h *handlers) listGroupCompanyRoleOptions(ctx context.Context, in *groupOptionsInput) (*roleOptionsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.RequireReference(permission.RefCompanyRole); err != nil {
		return nil, err
	}
	return h.companyRoleOptions(ctx, caller, in.CompanyID, in.OptionQuery)
}
