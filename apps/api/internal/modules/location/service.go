package location

import (
	"context"
	"errors"
	"math"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

// Each method serves both modes. In the Company mode companyID is the checked Company of the caller. In the Group mode it
// comes from the path, and the method checks it (ADR 0008).

type work = func(ctx context.Context, tx pgx.Tx) error

// inPlace runs fn after the check of the Company. An actor of a Company is bound to it (S09).
func (s *Service) inPlace(caller actor.Actor, companyID uuid.UUID, fn work) work {
	return func(ctx context.Context, tx pgx.Tx) error {
		if caller.CompanyID != uuid.Nil() {
			if caller.CompanyID != companyID {
				return ErrCompanyNotFound
			}
			return fn(ctx, tx) // the Authenticator checked it for this request
		}
		found, err := s.companies.Get(ctx, tx, companyID)
		if errors.Is(err, company.ErrNotFound) || err == nil && !found.Active {
			return ErrCompanyNotFound
		}
		if err != nil {
			return err
		}
		return fn(ctx, tx)
	}
}

func (s *Service) inTx(ctx context.Context, caller actor.Actor, companyID uuid.UUID, fn work) error {
	return db.InCompany(ctx, s.pool, companyID, s.inPlace(caller, companyID, fn))
}

// List returns one page of the Locations of a Company, also the inactive ones, by name.
// Errors: ErrCompanyNotFound, and validation_failed for a bad sort or cursor.
func (s *Service) List(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, in ListInput,
) (pagination.CursorPage[LocationDTO], error) {
	var none pagination.CursorPage[LocationDTO]
	sort, err := pagination.ParseSort(in.Sort, []pagination.Column{byName}, pagination.Sort{Column: byName})
	if err != nil {
		return none, err
	}
	seek, err := pagination.ParseCursor(in.Cursor, sort)
	if err != nil {
		return none, err
	}
	var rows []store.GetLocationRow
	err = db.ListRead(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		rows, err = list(ctx, tx, companyID, in, sort, seek)
		return err
	}))
	if err != nil {
		return none, err
	}
	position := func(row store.GetLocationRow) (any, uuid.UUID) { return row.Name, row.ID }
	return pagination.Page(rows, in.Limit, sort, position, toDTO)
}

// CountActive counts the active Locations of a Company in the transaction of the caller, which is bound to that Company.
// The setup summary of the Group asks it (BR15).
func (s *Service) CountActive(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	return countActive(ctx, tx, companyID)
}

// Get returns one Location, also an inactive one. Errors: ErrCompanyNotFound, ErrNotFound.
func (s *Service) Get(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) (LocationDTO, error) {
	var out LocationDTO
	err := s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := find(ctx, tx, companyID, id)
		out = toDTO(row)
		return err
	})
	return out, err
}

// Add makes an active Location.
// Errors: ErrCompanyNotFound, ErrOutsideIndonesia, ErrUnknownDistrict, ErrUnknownVillage,
// ErrLimitReached, ErrCodeTaken, ErrNameTaken.
func (s *Service) Add(ctx context.Context, caller actor.Actor, companyID uuid.UUID, in LocationInput) (LocationDTO, error) {
	var out LocationDTO
	point, err := s.checkPoint(in.Point) // in memory, before the transaction (D03)
	if err != nil {
		return out, err
	}
	err = s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		zone, postalCode, err := regionOf(ctx, tx, in)
		if err != nil {
			return err
		}
		if err := checkRoom(ctx, tx, companyID); err != nil {
			return err
		}
		id := uuid.NewV7()
		latitude, longitude, radius := point.columns()
		if err := insert(ctx, tx, store.InsertLocationParams{
			ID: id, CompanyID: companyID, Code: in.Code, Name: in.Name, Kind: in.Kind, Address: in.Address,
			DistrictCode: in.DistrictCode, VillageCode: in.VillageCode, PostalCode: postalCode, Phone: in.Phone,
			Latitude: latitude, Longitude: longitude, RadiusM: radius, TimeZone: zone,
		}); err != nil {
			return err
		}
		out, err = record(ctx, tx, caller, companyID, id, audit.Entry{Action: "location.added"})
		return err
	})
	return out, err
}

// Change replaces every field of an active Location. Without a difference it writes nothing.
// Errors: ErrCompanyNotFound, ErrNotFound, ErrInactive, ErrStaleVersion, ErrOutsideIndonesia, ErrUnknownDistrict,
// ErrUnknownVillage, ErrCodeTaken, ErrNameTaken.
func (s *Service) Change(
	ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, in LocationChange,
) (LocationDTO, error) {
	var out LocationDTO
	point, err := s.checkPoint(in.Point)
	if err != nil {
		return out, err
	}
	err = s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		row, err := lock(ctx, tx, companyID, id)
		switch {
		case err != nil:
			return err
		case row.Status != statusActive:
			return ErrInactive
		case row.Version != in.Version:
			return ErrStaleVersion
		}
		zone, postalCode, err := regionOf(ctx, tx, in.LocationInput)
		if err != nil {
			return err
		}
		before := toDTO(row)
		changed := changedFields(before, in.LocationInput, point, zone, postalCode)
		if len(changed) == 0 {
			out = before
			return nil
		}
		latitude, longitude, radius := point.columns()
		if err := update(ctx, tx, store.UpdateActiveLocationParams{
			CompanyID: companyID, ID: id, Version: in.Version, Code: in.Code, Name: in.Name, Kind: in.Kind,
			Address: in.Address, DistrictCode: in.DistrictCode, VillageCode: in.VillageCode, PostalCode: postalCode,
			Phone:    in.Phone,
			Latitude: latitude, Longitude: longitude, RadiusM: radius, TimeZone: zone,
		}); err != nil {
			return err
		}
		out, err = record(ctx, tx, caller, companyID, id, audit.Entry{Action: "location.changed", Changed: changed})
		return err
	})
	return out, err
}

// Deactivate takes an active Location out of the choices for new work (BR10).
// Errors: ErrCompanyNotFound, ErrNotFound, ErrInactive, ErrStaleVersion.
func (s *Service) Deactivate(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, version int32) (LocationDTO, error) {
	return s.setStatus(ctx, caller, "location.deactivated", store.ChangeLocationStatusParams{
		CompanyID: companyID, ID: id, Version: version, OldStatus: statusActive, NewStatus: statusInactive,
	})
}

// Activate opens an inactive Location again. Errors: ErrCompanyNotFound, ErrNotFound, ErrActive, ErrStaleVersion.
func (s *Service) Activate(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, version int32) (LocationDTO, error) {
	return s.setStatus(ctx, caller, "location.activated", store.ChangeLocationStatusParams{
		CompanyID: companyID, ID: id, Version: version, OldStatus: statusInactive, NewStatus: statusActive,
	})
}

func (s *Service) setStatus(
	ctx context.Context, caller actor.Actor, action string, params store.ChangeLocationStatusParams,
) (LocationDTO, error) {
	var out LocationDTO
	err := s.inTx(ctx, caller, params.CompanyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		if err := changeStatus(ctx, tx, params); err != nil {
			return err
		}
		out, err = record(ctx, tx, caller, params.CompanyID, params.ID, audit.Entry{
			Action: action, Changed: []string{"status"},
			Details: map[string]any{"before": params.OldStatus, "after": params.NewStatus},
		})
		return err
	})
	return out, err
}

// Delete removes a Location that nothing uses (BR11).
// Errors: ErrCompanyNotFound, ErrNotFound, ErrStaleVersion, ErrInUse.
func (s *Service) Delete(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, version int32) error {
	return s.inTx(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := remove(ctx, tx, store.DeleteLocationParams{CompanyID: companyID, ID: id, Version: version}); err != nil {
			return err
		}
		caller.CompanyID = companyID
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: "location.deleted", EntityID: id})
	})
}

// record writes the audit entry of a change and returns the Location after it. The entry belongs to the Company of the
// Location, also when a Group actor makes the change.
func record(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, companyID, id uuid.UUID, entry audit.Entry,
) (LocationDTO, error) {
	caller.CompanyID = companyID
	entry.Actor, entry.EntityID = caller, id
	if err := audit.Record(ctx, tx, entry); err != nil {
		return LocationDTO{}, err
	}
	row, err := find(ctx, tx, companyID, id)
	return toDTO(row), err
}

// checkPoint rounds a coordinate to 6 decimals and refuses a point outside Indonesia (BR9). It returns nil without a
// point.
func (s *Service) checkPoint(sent *LocationPoint) (*LocationPoint, error) {
	if sent == nil {
		return nil, nil
	}
	round := func(value float64) float64 { return math.Round(value*1e6) / 1e6 }
	point := LocationPoint{Latitude: round(sent.Latitude), Longitude: round(sent.Longitude), RadiusM: sent.RadiusM}
	if _, inside := s.zones.Zone(point.Latitude, point.Longitude); !inside {
		return nil, ErrOutsideIndonesia
	}
	return &point, nil
}

// regionOf returns the zone and the postal code to store: a sent value as it is (BR8, BR18), else the zone of the
// province and the code of the village. The point never changes the zone. It reads the region only for a missing zone
// or to check a village; without one, the foreign key checks the district.
func regionOf(ctx context.Context, tx pgx.Tx, in LocationInput) (zone string, postalCode *string, err error) {
	if in.TimeZone != nil && in.VillageCode == nil {
		return *in.TimeZone, in.PostalCode, nil
	}
	found, err := findRegion(ctx, tx, in.DistrictCode, in.VillageCode)
	if err != nil {
		return "", nil, err
	}
	// A village has a postal code, so none means that the district has no such village (BR17).
	if in.VillageCode != nil && found.PostalCode == nil {
		return "", nil, ErrUnknownVillage
	}
	zone, postalCode = found.TimeZone, found.PostalCode
	if in.TimeZone != nil {
		zone = *in.TimeZone
	}
	if in.PostalCode != nil {
		postalCode = in.PostalCode
	}
	return zone, postalCode, nil
}

// changedFields names the fields with another value, never the value (S28).
func changedFields(
	before LocationDTO, next LocationInput, point *LocationPoint, zone string, postalCode *string,
) []string {
	var names []string
	for _, field := range []struct {
		name    string
		changed bool
	}{
		{"code", before.Code != next.Code},
		{"name", before.Name != next.Name},
		{"kind", before.Kind != next.Kind},
		{"address", before.Address != next.Address},
		{"district_code", before.DistrictCode != next.DistrictCode},
		{"village_code", !same(before.VillageCode, next.VillageCode)},
		{"postal_code", !same(before.PostalCode, postalCode)},
		{"phone", !same(before.Phone, next.Phone)},
		{"point", !same(before.Point, point)},
		{"time_zone", before.TimeZone != zone},
	} {
		if field.changed {
			names = append(names, field.name)
		}
	}
	return names
}

func same[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
