package location

import (
	"context"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

// The two helpers of the form of a Location, in both modes. Each needs the write key of its mode.

const minPlaceQuery = 3

// PlaceQuery holds the query of the address search. It is exported, because Huma skips an embedded type that is not.
type PlaceQuery struct {
	Q string `query:"q" required:"true" minLength:"3" maxLength:"200" doc:"Address to search"`
}

// Resolve trims the text. The tags already reported a missing or a short one.
func (in *PlaceQuery) Resolve(_ huma.Context, _ *huma.PathBuffer) []error {
	sent := in.Q
	in.Q = strings.TrimSpace(sent)
	if utf8.RuneCountInString(sent) >= minPlaceQuery && utf8.RuneCountInString(in.Q) < minPlaceQuery {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "expected length >= 3"}}
	}
	return nil
}

type placesInput struct {
	PlaceQuery
}

type groupPlacesInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	PlaceQuery
}

type groupCompanyInput struct {
	CompanyID uuid.UUID `path:"company_id"`
}

type placesOutput struct {
	Body PlaceList
}

type provincesOutput struct {
	Body ProvinceList
}

func (h *handlers) places(ctx context.Context, in *placesInput) (*placesOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return h.placesIn(ctx, caller, caller.CompanyID, in.Q)
}

func (h *handlers) placesGroup(ctx context.Context, in *groupPlacesInput) (*placesOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return h.placesIn(ctx, caller, in.CompanyID, in.Q)
}

func (h *handlers) placesIn(ctx context.Context, caller actor.Actor, companyID uuid.UUID, query string) (*placesOutput, error) {
	found, err := h.svc.Places(ctx, caller, companyID, query, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &placesOutput{Body: found}, nil
}

func (h *handlers) provinces(ctx context.Context, _ *struct{}) (*provincesOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return h.provincesIn(ctx, caller, caller.CompanyID)
}

func (h *handlers) provincesGroup(ctx context.Context, in *groupCompanyInput) (*provincesOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return h.provincesIn(ctx, caller, in.CompanyID)
}

func (h *handlers) provincesIn(ctx context.Context, caller actor.Actor, companyID uuid.UUID) (*provincesOutput, error) {
	found, err := h.svc.Provinces(ctx, caller, companyID, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &provincesOutput{Body: found}, nil
}
