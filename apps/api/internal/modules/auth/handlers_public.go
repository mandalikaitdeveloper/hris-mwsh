package auth

import (
	"context"
	"strings"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
)

// The operations of this file have no session to check: they make one or end the one of the token (S01). The one
// exception is the key of the change between the apps, which both session groups share.

type handlers struct {
	svc *Service
}

type employeeSignInInput struct {
	Body SignInInput
}

type sessionTokenOutput struct {
	Body SessionToken
}

func (h *handlers) signInEmployee(ctx context.Context, in *employeeSignInInput) (*sessionTokenOutput, error) {
	session, err := h.svc.SignInEmployee(ctx, in.Body, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &sessionTokenOutput{Body: session}, nil
}

// signOutInput reads the header itself and puts no limit on it: a value that is no token gets 204, never 422. The
// size of all headers is bounded by the server. The document shows the header as the bearer security of the
// operation.
type signOutInput struct {
	Authorization string `header:"Authorization" hidden:"true"`
}

func (h *handlers) signOut(ctx context.Context, in *signOutInput) (*struct{}, error) {
	token, found := strings.CutPrefix(in.Authorization, "Bearer ")
	if !found {
		return nil, nil
	}
	if err := h.svc.SignOut(ctx, token); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

type redeemLinkInput struct {
	Body RedeemLinkInput
}

func (h *handlers) redeemAccessLink(ctx context.Context, in *redeemLinkInput) (*struct{}, error) {
	if err := h.svc.RedeemAccessLink(ctx, in.Body, httpserver.ClientAddr(ctx)); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}

type hrSignInInput struct {
	Body HRSignInInput
}

type hrSignInOutput struct {
	Body HRSignInStep
}

func (h *handlers) signInHR(ctx context.Context, in *hrSignInInput) (*hrSignInOutput, error) {
	step, err := h.svc.SignInHR(ctx, in.Body, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &hrSignInOutput{Body: step}, nil
}

type hrCodeInput struct {
	Body HRCodeInput
}

type hrCodeOutput struct {
	Body HRCodeDone
}

func (h *handlers) finishWithCode(ctx context.Context, in *hrCodeInput) (*hrCodeOutput, error) {
	done, err := h.svc.FinishWithCode(ctx, in.Body, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &hrCodeOutput{Body: done}, nil
}

type challengeCodeInput struct {
	Body ChallengeCodeInput
}

type challengeInput struct {
	Body ChallengeInput
}

type factorSetupOutput struct {
	Body FactorSetupDTO
}

func (h *handlers) setUpFactor(ctx context.Context, in *challengeInput) (*factorSetupOutput, error) {
	setup, err := h.svc.SetUpFactor(ctx, string(in.Body.Challenge), httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &factorSetupOutput{Body: setup}, nil
}

type setupDoneOutput struct {
	Body HRSetupDone
}

func (h *handlers) confirmFactor(ctx context.Context, in *challengeCodeInput) (*setupDoneOutput, error) {
	done, err := h.svc.ConfirmFactor(ctx, in.Body, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &setupDoneOutput{Body: done}, nil
}

type handoffInput struct {
	Body HandoffInput
}

func (h *handlers) enterEmployeeApp(ctx context.Context, in *handoffInput) (*sessionTokenOutput, error) {
	session, err := h.svc.EnterEmployeeApp(ctx, string(in.Body.Key), httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &sessionTokenOutput{Body: session}, nil
}

type hrHandoffOutput struct {
	Body HRHandoffStep
}

func (h *handlers) enterHRApp(ctx context.Context, in *handoffInput) (*hrHandoffOutput, error) {
	step, err := h.svc.EnterHRApp(ctx, string(in.Body.Key), httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &hrHandoffOutput{Body: step}, nil
}

type handoffKeyOutput struct {
	Body HandoffKeyDTO
}

// makeHandoffKey serves both apps: the audience of the session decides the target. It reaches the own Account only,
// so it checks no key (ADR 0022).
func (h *handlers) makeHandoffKey(ctx context.Context, _ *struct{}) (*handoffKeyOutput, error) {
	key, err := h.svc.MakeHandoffKey(ctx, actor.From(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &handoffKeyOutput{Body: key}, nil
}
