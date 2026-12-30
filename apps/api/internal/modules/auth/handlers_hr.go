package auth

import (
	"context"

	"hris/api/internal/platform/actor"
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
