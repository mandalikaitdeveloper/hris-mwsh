package location

import (
	"context"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/httpserver"
	"hris/api/internal/platform/permission"
)

// The helpers of the form of a Location, in both modes. Each needs the write key of its mode.

const minPlaceQuery = 3

// PlaceQuery holds the query of the address search. It is exported, because Huma skips an embedded type that is not.
type PlaceQuery struct {
	Q string `query:"q" required:"true" minLength:"3" maxLength:"200" doc:"Address to search"`
}

// Resolve trims the text and checks what is left. The tags already reported a missing or a short one.
func (in *PlaceQuery) Resolve(_ huma.Context, _ *huma.PathBuffer) []error {
	sent := in.Q
	in.Q = strings.TrimSpace(sent)
	if utf8.RuneCountInString(sent) >= minPlaceQuery && utf8.RuneCountInString(in.Q) < minPlaceQuery {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "expected length >= 3"}}
	}
	return apierror.CheckText("query.q", in.Q)
}

type placesInput struct {
	PlaceQuery
}

type groupPlacesInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	PlaceQuery
}

// PointQuery holds the point of which the form asks the address. It is exported, as PlaceQuery is.
type PointQuery struct {
	Latitude  float64 `query:"latitude" required:"true" minimum:"-90" maximum:"90"`
	Longitude float64 `query:"longitude" required:"true" minimum:"-180" maximum:"180"`
}

type placeAtInput struct {
	PointQuery
}

type groupPlaceAtInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	PointQuery
}

// RegionQuery holds the query of the region search. It is exported, as PlaceQuery is.
type RegionQuery struct {
	Q string `query:"q" required:"true" minLength:"3" maxLength:"64" doc:"Start of names or of a postal code"`
}

// Resolve checks the text. The search drops each sign that is no letter and no digit, so no trim is needed.
func (in *RegionQuery) Resolve(huma.Context) []error {
	return apierror.CheckText("query.q", in.Q)
}

type regionsInput struct {
	RegionQuery
}

type groupRegionsInput struct {
	CompanyID uuid.UUID `path:"company_id"`
	RegionQuery
}

type placesOutput struct {
	Body PlaceList
}

type placeAtOutput struct {
	Body PlaceAtDTO
}

type regionsOutput struct {
	Body RegionList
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

func (h *handlers) placeAt(ctx context.Context, in *placeAtInput) (*placeAtOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return h.placeAtIn(ctx, caller, caller.CompanyID, in.PointQuery)
}

func (h *handlers) placeAtGroup(ctx context.Context, in *groupPlaceAtInput) (*placeAtOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return h.placeAtIn(ctx, caller, in.CompanyID, in.PointQuery)
}

func (h *handlers) placeAtIn(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, point PointQuery,
) (*placeAtOutput, error) {
	found, err := h.svc.PlaceAt(ctx, caller, companyID, point.Latitude, point.Longitude, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &placeAtOutput{Body: found}, nil
}

func (h *handlers) regions(ctx context.Context, in *regionsInput) (*regionsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationWrite); err != nil {
		return nil, err
	}
	return h.regionsIn(ctx, caller, caller.CompanyID, in.Q)
}

func (h *handlers) regionsGroup(ctx context.Context, in *groupRegionsInput) (*regionsOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupWrite); err != nil {
		return nil, err
	}
	return h.regionsIn(ctx, caller, in.CompanyID, in.Q)
}

func (h *handlers) regionsIn(ctx context.Context, caller actor.Actor, companyID uuid.UUID, query string) (*regionsOutput, error) {
	found, err := h.svc.Regions(ctx, caller, companyID, query, httpserver.ClientAddr(ctx))
	if err != nil {
		return nil, toAPIError(err)
	}
	return &regionsOutput{Body: found}, nil
}
