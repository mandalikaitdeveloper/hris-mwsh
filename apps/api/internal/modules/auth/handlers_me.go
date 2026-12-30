package auth

import (
	"context"

	"hris/api/internal/platform/actor"
)

type mySessionOutput struct {
	Body MySessionDTO
}

func (h *handlers) mySession(ctx context.Context, _ *struct{}) (*mySessionOutput, error) {
	session, err := h.svc.MySession(ctx, actor.From(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &mySessionOutput{Body: session}, nil
}
