package location

import (
	"context"
	"net/netip"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/ratelimit"
)

// S15: the calls per minute of one operation. The address has more places, because an office shares it.
type callLimit struct {
	operation             string
	perAccount, perClient int64
}

var (
	placesLimit = callLimit{operation: "location-places", perAccount: 20, perClient: 100}
	// The search of a region has the limit of an options endpoint.
	regionsLimit = callLimit{operation: "location-regions", perAccount: 120, perClient: 600}
)

// A search of a region uses at most this many words (S22).
const maxRegionWords = 6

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

// PlaceAt gives the address and the region at a point, for the form of a Location (BR30). Like Places, it writes no
// audit entry, and neither the point nor the answer is kept.
// Errors: ErrCompanyNotFound, ErrOutsideIndonesia, geocode.ErrUnavailable, rate_limited, unavailable.
func (s *Service) PlaceAt(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, latitude, longitude float64, client netip.Addr,
) (PlaceAtDTO, error) {
	var none PlaceAtDTO
	// A search of a text and of a point are one limit (S15).
	if err := s.countCall(ctx, placesLimit, caller, client); err != nil {
		return none, err
	}
	if err := s.inTx(ctx, caller, companyID, func(context.Context, pgx.Tx) error { return nil }); err != nil {
		return none, err
	}
	if _, inside := s.zones.Zone(latitude, longitude); !inside {
		return none, ErrOutsideIndonesia
	}
	address, err := s.geocoder.Reverse(ctx, latitude, longitude) // no transaction is open (D03)
	if err != nil {
		return none, err
	}
	out := PlaceAtDTO{Address: optional(address.Street)}
	keys := regionKeys(address.Names)
	if len(keys) == 0 {
		return out, nil
	}
	// The regions belong to no Company.
	err = db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := findRegionsByNames(ctx, tx, keys)
		out.Region = chooseRegion(address.Names, rows)
		return err
	})
	return out, err
}

// Regions finds at most 20 districts and villages for the form of a Location (BR19). Without a word it answers an
// empty list and runs no search.
// Errors: ErrCompanyNotFound, rate_limited, unavailable.
func (s *Service) Regions(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, query string, client netip.Addr,
) (RegionList, error) {
	if err := s.countCall(ctx, regionsLimit, caller, client); err != nil {
		return RegionList{}, err
	}
	words := regionWords(query)
	var rows []store.SearchRegionsRow
	err := s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		if len(words) == 0 {
			return nil
		}
		rows, err = searchRegions(ctx, tx, store.SearchRegionsParams{
			Words: strings.Join(words, ":* & ") + ":*", FirstWord: words[0],
		})
		return err
	})
	if err != nil {
		return RegionList{}, err
	}
	out := RegionList{Items: make([]RegionDTO, len(rows))}
	for i, row := range rows {
		out.Items[i] = RegionDTO(row)
	}
	return out, nil
}

// regionWords splits the text at each character that is no letter and no digit. So no operator of tsquery and no sign
// of a pattern is part of a word.
func regionWords(query string) []string {
	words := strings.FieldsFunc(query, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return words[:min(len(words), maxRegionWords)]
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
