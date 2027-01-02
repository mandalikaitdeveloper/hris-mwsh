package location

import (
	"context"
	"uuid"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/pagination"
)

// Each operation has two addresses with one shared part. The handler of a mode names its key and its Company, so the
// contract and the check stay side by side (H08).

type handlers struct {
	svc *Service
}

// The inputs repeat their path fields: Huma skips an embedded type that is not exported.

type listInput struct {
	ListInput
}

type groupListInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ListInput
}

type idInput struct {
	ID uuid.UUID `path:"location_id"`
}

type groupIDInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"location_id"`
}

type newInput struct {
	Body LocationInput
}

type newGroupInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	Body      LocationInput
}

type changeInput struct {
	ID   uuid.UUID `path:"location_id"`
	Body LocationChange
}

type groupChangeInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"location_id"`
	Body      LocationChange
}

type statusInput struct {
	ID   uuid.UUID `path:"location_id"`
	Body LocationVersionInput
}

type groupStatusInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"location_id"`
	Body      LocationVersionInput
}

type deleteInput struct {
	ID      uuid.UUID `path:"location_id"`
	Version int32     `query:"version" required:"true" minimum:"1" doc:"The version that the page read"`
}

type groupDeleteInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	ID        uuid.UUID `path:"location_id"`
	Version   int32     `query:"version" required:"true" minimum:"1" doc:"The version that the page read"`
}

type locationOutput struct {
	Body LocationDTO
}

type listOutput struct {
	Body pagination.CursorPage[LocationDTO]
}

func (h *handlers) listIn(ctx context.Context, caller actor.Actor, companyID uuid.UUID, in ListInput) (*listOutput, error) {
	page, err := h.svc.List(ctx, caller, companyID, in)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &listOutput{Body: page}, nil
}

func answer(found LocationDTO, err error) (*locationOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &locationOutput{Body: found}, nil
}

func (h *handlers) deleteIn(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, version int32) (*struct{}, error) {
	if err := h.svc.Delete(ctx, caller, companyID, id, version); err != nil {
		return nil, toAPIError(err)
	}
	return nil, nil
}
