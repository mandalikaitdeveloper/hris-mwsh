package auth

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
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
