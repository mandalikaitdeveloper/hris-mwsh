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

type changePasswordInput struct {
	Body ChangePasswordInput
}

// The two operations below serve both apps and reach the own Account only, so they check no key.

func (h *handlers) changePassword(ctx context.Context, in *changePasswordInput) (*struct{}, error) {
	err := h.svc.ChangePassword(ctx, actor.From(ctx), string(in.Body.CurrentPassword), string(in.Body.Password))
	if err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

func (h *handlers) endOtherSessions(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.svc.EndOtherSessions(ctx, actor.From(ctx)); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}
