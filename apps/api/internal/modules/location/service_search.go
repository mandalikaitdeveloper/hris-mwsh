package location

import (
	"context"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/ratelimit"
)

// S15: the calls per minute of one operation. The address has more places, because an office shares it.
type callLimit struct {
	operation             string
	perAccount, perClient int64
}

var (
	placesLimit = callLimit{operation: "location-places", perAccount: 20, perClient: 100}
	// The provinces have the limit of an options endpoint.
	provincesLimit = callLimit{operation: "location-provinces", perAccount: 120, perClient: 600}
)

// Places searches an address for the form of a Location (ADR 0029). It writes no audit entry: it changes nothing, and
// the text is kept nowhere (S28).
// Errors: ErrCompanyNotFound, geocode.ErrUnavailable, rate_limited, unavailable.
func (s *Service) Places(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, query string, client netip.Addr,
) (PlaceList, error) {
	if err := s.countCall(ctx, placesLimit, caller, client); err != nil {
		return PlaceList{}, err
	}
	// This transaction only checks the Company. It ends before the call (D03).
	if err := s.inTx(ctx, caller, companyID, func(context.Context, pgx.Tx) error { return nil }); err != nil {
		return PlaceList{}, err
	}
	places, err := s.geocoder.Search(ctx, query)
	if err != nil {
		return PlaceList{}, err
	}
	out := PlaceList{Items: make([]PlaceDTO, len(places))}
	for i, place := range places {
		out.Items[i] = PlaceDTO{Label: place.Label, Latitude: place.Latitude, Longitude: place.Longitude}
	}
	return out, nil
}

// Provinces lists every province with its zone, by name.
// Errors: ErrCompanyNotFound, rate_limited, unavailable.
func (s *Service) Provinces(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, client netip.Addr,
) (ProvinceList, error) {
	if err := s.countCall(ctx, provincesLimit, caller, client); err != nil {
		return ProvinceList{}, err
	}
	var rows []store.Province
	err := s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		rows, err = listProvinces(ctx, tx)
		return err
	})
	if err != nil {
		return ProvinceList{}, err
	}
	out := ProvinceList{Items: make([]ProvinceDTO, len(rows))}
	for i, row := range rows {
		out.Items[i] = ProvinceDTO{Code: row.Code, Name: row.Name, TimeZone: row.TimeZone}
	}
	return out, nil
}

// countCall counts one call of the Account and of its address. Both modes share a counter.
func (s *Service) countCall(ctx context.Context, limit callLimit, caller actor.Actor, client netip.Addr) error {
	account := s.limiter.NewKey(limit.operation+"-account", caller.AccountID.String())
	if err := s.limiter.Allow(ctx, account, limit.perAccount, time.Minute); err != nil {
		return err
	}
	address := s.limiter.NewKey(limit.operation+"-address", ratelimit.ClientBucket(client))
	return s.limiter.Allow(ctx, address, limit.perClient, time.Minute)
}
