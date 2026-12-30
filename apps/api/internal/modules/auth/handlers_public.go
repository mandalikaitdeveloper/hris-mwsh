package auth

import (
	"context"
	"strings"

	"hris/api/internal/platform/httpserver"
)

// The operations of this file have no session to check: they make one or end the one of the token (S01).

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
