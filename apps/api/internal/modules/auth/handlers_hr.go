package auth

import (
	"context"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

type hrSessionOutput struct {
	Body HRSessionDTO
}

// hrSession reaches the own Account only, so it checks no key (ADR 0022).
func (h *handlers) hrSession(ctx context.Context, _ *struct{}) (*hrSessionOutput, error) {
	session, err := h.svc.HRSession(ctx, actor.From(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &hrSessionOutput{Body: session}, nil
}

// The operations below act on another Account. The Company routes and the Group routes differ in the key only,
// and each handler names its key, so the contract and the check stay side by side (H08).

type accountInput struct {
	ID uuid.UUID `path:"id"`
}

type accessStateOutput struct {
	Body AccessStateDTO
}

type accessLinkOutput struct {
	Body AccessLinkDTO
}

func (h *handlers) getAccountAccess(ctx context.Context, in *accountInput) (*accessStateOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountAccess); err != nil {
		return nil, err
	}
	return h.accessState(ctx, caller, in.ID)
}

func (h *handlers) getGroupAccountAccess(ctx context.Context, in *accountInput) (*accessStateOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupAccess); err != nil {
		return nil, err
	}
	return h.accessState(ctx, caller, in.ID)
}

func (h *handlers) issueAccountLink(ctx context.Context, in *accountInput) (*accessLinkOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountAccess); err != nil {
		return nil, err
	}
	return h.issueLink(ctx, caller, in.ID)
}

func (h *handlers) issueGroupAccountLink(ctx context.Context, in *accountInput) (*accessLinkOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupAccess); err != nil {
		return nil, err
	}
	return h.issueLink(ctx, caller, in.ID)
}

func (h *handlers) voidAccountLink(ctx context.Context, in *accountInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountAccess); err != nil {
		return nil, err
	}
	return h.voidLink(ctx, caller, in.ID)
}

func (h *handlers) voidGroupAccountLink(ctx context.Context, in *accountInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupAccess); err != nil {
		return nil, err
	}
	return h.voidLink(ctx, caller, in.ID)
}

func (h *handlers) endSessionsOfAccount(ctx context.Context, in *accountInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountAccess); err != nil {
		return nil, err
	}
	return h.endSessions(ctx, caller, in.ID)
}

func (h *handlers) endSessionsOfGroupAccount(ctx context.Context, in *accountInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupAccess); err != nil {
		return nil, err
	}
	return h.endSessions(ctx, caller, in.ID)
}

func (h *handlers) resetSecondFactor(ctx context.Context, in *accountInput) (*struct{}, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.AccountSetupResetFactor); err != nil {
		return nil, err
	}
	if err := h.svc.ResetSecondFactor(ctx, caller, in.ID); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) accessState(ctx context.Context, caller actor.Actor, id uuid.UUID) (*accessStateOutput, error) {
	state, err := h.svc.AccessState(ctx, caller, id)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &accessStateOutput{Body: state}, nil
}

func (h *handlers) issueLink(ctx context.Context, caller actor.Actor, id uuid.UUID) (*accessLinkOutput, error) {
	link, err := h.svc.IssueAccessLink(ctx, caller, id)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &accessLinkOutput{Body: link}, nil
}

func (h *handlers) voidLink(ctx context.Context, caller actor.Actor, id uuid.UUID) (*struct{}, error) {
	if err := h.svc.VoidAccessLink(ctx, caller, id); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) endSessions(ctx context.Context, caller actor.Actor, id uuid.UUID) (*struct{}, error) {
	if err := h.svc.EndAccountSessions(ctx, caller, id); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

type newRecoveryCodesInput struct {
	Body NewRecoveryCodesInput
}

type recoveryCodesOutput struct {
	Body RecoveryCodesDTO
}

// replaceRecoveryCodes reaches the own Account only, so it checks no key (ADR 0022).
func (h *handlers) replaceRecoveryCodes(ctx context.Context, in *newRecoveryCodesInput) (*recoveryCodesOutput, error) {
	codes, err := h.svc.ReplaceRecoveryCodes(ctx, actor.From(ctx), string(in.Body.Code), httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &recoveryCodesOutput{Body: codes}, nil
}

type trustedDevicesOutput struct {
	Body TrustedDeviceList
}

// trustedDevices reaches the own Account only, so it checks no key (ADR 0022).
func (h *handlers) trustedDevices(ctx context.Context, _ *struct{}) (*trustedDevicesOutput, error) {
	devices, err := h.svc.TrustedDevices(ctx, actor.From(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &trustedDevicesOutput{Body: devices}, nil
}

type deviceIDInput struct {
	ID uuid.UUID `path:"id"`
}

// removeTrustedDevice reaches the own Account only, so it checks no key (ADR 0022).
func (h *handlers) removeTrustedDevice(ctx context.Context, in *deviceIDInput) (*struct{}, error) {
	if err := h.svc.RemoveTrustedDevice(ctx, actor.From(ctx), in.ID); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}
