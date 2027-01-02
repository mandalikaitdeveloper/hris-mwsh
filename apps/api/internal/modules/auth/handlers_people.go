package auth

import (
	"context"
	"uuid"

	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/permission"
)

// The people of the HR app. Each operation has one handler per mode, which names its key (H08).

type searchInput struct {
	Body AccountSearch
}

type accountPageOutput struct {
	Body pagination.NumberedPage[AccountRowDTO]
}

func (h *handlers) searchAccounts(ctx context.Context, in *searchInput) (*accountPageOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountRead); err != nil {
		return nil, err
	}
	page, err := h.svc.SearchAccounts(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &accountPageOutput{Body: page}, nil
}

type groupSearchInput struct {
	Body GroupAccountSearch
}

type groupAccountPageOutput struct {
	Body pagination.NumberedPage[GroupAccountRowDTO]
}

func (h *handlers) searchGroupAccounts(ctx context.Context, in *groupSearchInput) (*groupAccountPageOutput, error) {
	if err := actor.From(ctx).Require(permission.AccountSetupRead); err != nil {
		return nil, err
	}
	page, err := h.svc.SearchGroupAccounts(ctx, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupAccountPageOutput{Body: page}, nil
}

type addAccountInput struct {
	Body NewAccount
}

type newAccountOutput struct {
	Body NewAccountDTO
}

func (h *handlers) addAccount(ctx context.Context, in *addAccountInput) (*newAccountOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountWrite); err != nil {
		return nil, err
	}
	return h.newAccount(ctx, caller, newPerson{
		name: in.Body.Name, email: optional(in.Body.Email),
		roles: []NewAccountRole{{CompanyID: caller.CompanyID, RoleID: in.Body.RoleID}},
	})
}

type addGroupAccountInput struct {
	Body NewGroupAccount
}

func (h *handlers) addGroupAccount(ctx context.Context, in *addGroupAccountInput) (*newAccountOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return h.newAccount(ctx, caller, newPerson{
		name: in.Body.Name, email: optional(in.Body.Email),
		roles: in.Body.Roles, groupRoleID: in.Body.GroupRoleID, reason: in.Body.Reason,
	})
}

func (h *handlers) newAccount(ctx context.Context, caller actor.Actor, person newPerson) (*newAccountOutput, error) {
	added, err := h.svc.AddAccount(ctx, caller, person)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &newAccountOutput{Body: added}, nil
}

type accountOutput struct {
	Body AccountDTO
}

func (h *handlers) getAccount(ctx context.Context, in *accountInput) (*accountOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountRead); err != nil {
		return nil, err
	}
	found, err := h.svc.Account(ctx, caller, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &accountOutput{Body: found}, nil
}

type groupAccountOutput struct {
	Body GroupAccountDTO
}

func (h *handlers) getGroupAccount(ctx context.Context, in *accountInput) (*groupAccountOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupRead); err != nil {
		return nil, err
	}
	found, err := h.svc.GroupAccount(ctx, caller, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupAccountOutput{Body: found}, nil
}

type accountChangeInput struct {
	ID   uuid.UUID `path:"id"`
	Body AccountChange
}

type accountProfileOutput struct {
	Body AccountProfile
}

func (h *handlers) changeAccount(ctx context.Context, in *accountChangeInput) (*accountProfileOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountWrite); err != nil {
		return nil, err
	}
	return h.accountChange(ctx, caller, in)
}

func (h *handlers) changeGroupAccount(ctx context.Context, in *accountChangeInput) (*accountProfileOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return h.accountChange(ctx, caller, in)
}

func (h *handlers) accountChange(ctx context.Context, caller actor.Actor, in *accountChangeInput) (*accountProfileOutput, error) {
	changed, err := h.svc.ChangeAccount(ctx, caller, in.ID, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &accountProfileOutput{Body: changed}, nil
}

type giveRoleInput struct {
	ID   uuid.UUID `path:"id"`
	Body AccountRoleInput
}

type changedRoleOutput struct {
	Body ChangedRoleDTO
}

func (h *handlers) giveAccountRole(ctx context.Context, in *giveRoleInput) (*changedRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountWrite); err != nil {
		return nil, err
	}
	return changedRole(h.svc.GiveAccountRole(ctx, caller, organization.CompanyRoleGrant{
		CompanyID: caller.CompanyID, AccountID: in.ID, RoleID: in.Body.RoleID,
	}, in.Body.Version))
}

type giveGroupAccountRoleInput struct {
	ID        uuid.UUID `path:"id"`
	CompanyID uuid.UUID `path:"company_id"`
	Body      GroupAccountRoleInput
}

func (h *handlers) giveGroupAccountRole(ctx context.Context, in *giveGroupAccountRoleInput) (*changedRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return changedRole(h.svc.GiveAccountRole(ctx, caller, organization.CompanyRoleGrant{
		CompanyID: in.CompanyID, AccountID: in.ID, RoleID: in.Body.RoleID, Reason: in.Body.Reason,
	}, in.Body.Version))
}

type giveGroupRoleInput struct {
	ID   uuid.UUID `path:"id"`
	Body AccountGroupRoleInput
}

func (h *handlers) giveAccountGroupRole(ctx context.Context, in *giveGroupRoleInput) (*changedRoleOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return changedRole(h.svc.GiveAccountGroupRole(ctx, caller, organization.GroupRoleGrant{
		AccountID: in.ID, RoleID: in.Body.GroupRoleID, Reason: in.Body.Reason,
	}, in.Body.Version))
}

func changedRole(role ChangedRoleDTO, err error) (*changedRoleOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &changedRoleOutput{Body: role}, nil
}

// A DELETE has no body, so the version and the reason are query values. Neither is personal data.

type takeRoleInput struct {
	ID      uuid.UUID `path:"id"`
	Version int32     `query:"version" required:"true" minimum:"1" doc:"The version of the Account that the page read"`
}

func (h *handlers) takeAccountRole(ctx context.Context, in *takeRoleInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountWrite); err != nil {
		return nil, err
	}
	return done(h.svc.TakeAccountRole(ctx, caller, organization.CompanyRoleRemoval{
		CompanyID: caller.CompanyID, AccountID: in.ID,
	}, in.Version))
}

type takeGroupAccountRoleInput struct {
	ID        uuid.UUID `path:"id"`
	CompanyID uuid.UUID `path:"company_id"`
	Version   int32     `query:"version" required:"true" minimum:"1" doc:"The version of the Account that the page read"`
	Reason    string    `query:"reason" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required when a right is taken"`
}

func (h *handlers) takeGroupAccountRole(ctx context.Context, in *takeGroupAccountRoleInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return done(h.svc.TakeAccountRole(ctx, caller, organization.CompanyRoleRemoval{
		CompanyID: in.CompanyID, AccountID: in.ID, Reason: organization.Reason(in.Reason),
	}, in.Version))
}

type takeGroupRoleInput struct {
	ID      uuid.UUID `path:"id"`
	Version int32     `query:"version" required:"true" minimum:"1" doc:"The version of the Account that the page read"`
	Reason  string    `query:"reason" enum:"first_setup,duty_added,duty_removed,wrong_data,other" doc:"Required when a right is taken"`
}

func (h *handlers) takeAccountGroupRole(ctx context.Context, in *takeGroupRoleInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupWrite); err != nil {
		return nil, err
	}
	return done(h.svc.TakeAccountGroupRole(ctx, caller, organization.GroupRoleRemoval{
		AccountID: in.ID, Reason: organization.Reason(in.Reason),
	}, in.Version))
}

func done(err error) (*struct{}, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

type groupSetupOutput struct {
	Body GroupSetupDTO
}

func (h *handlers) getGroupSetup(ctx context.Context, _ *struct{}) (*groupSetupOutput, error) {
	if err := actor.From(ctx).Require(permission.CompanySetupRead); err != nil {
		return nil, err
	}
	summary, err := h.svc.SetupSummary(ctx)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &groupSetupOutput{Body: summary}, nil
}
