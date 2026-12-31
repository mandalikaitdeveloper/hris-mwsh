package organization

import (
	"context"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

type copyPreviewInput struct {
	Body CopyCompanies
}

type copyInput struct {
	Body CopyInput
}

type copyPreviewOutput struct {
	Body CopyPreviewDTO
}

type copyOutput struct {
	Body CopyResultDTO
}

func (h *handlers) previewCopy(ctx context.Context, in *copyPreviewInput) (*copyPreviewOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	preview, err := h.svc.PreviewCopy(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &copyPreviewOutput{Body: preview}, nil
}

// copyStructure needs the right to give Company rights too when the rights go along. The service checks it.
func (h *handlers) copyStructure(ctx context.Context, in *copyInput) (*copyOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.OrganizationSetupWrite); err != nil {
		return nil, err
	}
	result, err := h.svc.CopyStructure(ctx, caller, in.Body)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &copyOutput{Body: result}, nil
}
