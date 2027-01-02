package location

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

const (
	statusActive   = "active"
	statusInactive = "inactive"

	// maxLocations counts the inactive ones too (data.md → Limits).
	maxLocations = 500
	// defaultRadius is the radius of a new point without one (BR6).
	defaultRadius = 100
)

// byName is the only sort column of the list. locations_company_id_name_id_idx serves it.
var byName = pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}

// The names of the region come from one statement, so a page never runs a query per row (D09). The names of the
// subqueries are their own, so name and id stay the columns of locations.
const listColumns = `SELECT id, code, name, kind, address, district_code, district_name, regency_name, province_name,
	province_time_zone, village_code, village_name, postal_code, phone, latitude, longitude, radius_m, time_zone,
	status, version
	FROM locations
	CROSS JOIN LATERAL (
		SELECT d.name AS district_name, r.name AS regency_name, p.name AS province_name, p.time_zone AS province_time_zone
		FROM districts d
			JOIN regencies r ON r.code = d.regency_code
			JOIN provinces p ON p.code = r.province_code
		WHERE d.code = locations.district_code
	) AS region
	LEFT JOIN LATERAL (
		SELECT v.name AS village_name FROM villages v WHERE v.code = locations.village_code
	) AS village ON true
	WHERE company_id = @company_id`

// list uses pgx directly: sqlc cannot check a query with optional filters.
func list(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, in ListInput, sort pagination.Sort, seek pagination.Seek,
) ([]store.GetLocationRow, error) {
	sql, args := listColumns, pgx.NamedArgs{"company_id": companyID}
	if in.Kind != "" {
		sql += ` AND kind = @kind`
		args["kind"] = in.Kind
	}
	if in.Status != "" {
		sql += ` AND status = @status`
		args["status"] = in.Status
	}
	if in.Q != "" {
		sql += ` AND (lower(name) ^@ lower(@q) OR lower(code) ^@ lower(@q))`
		args["q"] = in.Q
	}
	rows, err := tx.Query(ctx, pagination.Finish(sql, args, sort, seek, in.Limit), args)
	if err != nil {
		return nil, fmt.Errorf("list locations: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[store.GetLocationRow])
	if err != nil {
		return nil, fmt.Errorf("list locations: %w", err)
	}
	return found, nil
}

func find(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.GetLocationRow, error) {
	row, err := store.New(tx).GetLocation(ctx, store.GetLocationParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetLocationRow{}, ErrNotFound
	}
	if err != nil {
		return store.GetLocationRow{}, fmt.Errorf("get location: %w", err)
	}
	return row, nil
}

// lock holds the row until the end of the transaction. It then reads the row, so a change compares the values that are
// true under the lock (D14).
func lock(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.GetLocationRow, error) {
	_, err := store.New(tx).LockLocation(ctx, store.LockLocationParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetLocationRow{}, ErrNotFound
	}
	if err != nil {
		return store.GetLocationRow{}, fmt.Errorf("lock location: %w", err)
	}
	return find(ctx, tx, companyID, id)
}

func findRegion(ctx context.Context, tx pgx.Tx, districtCode string, villageCode *string) (store.GetRegionRow, error) {
	row, err := store.New(tx).GetRegion(ctx, store.GetRegionParams{DistrictCode: districtCode, VillageCode: villageCode})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetRegionRow{}, ErrUnknownDistrict
	}
	if err != nil {
		return store.GetRegionRow{}, fmt.Errorf("get region: %w", err)
	}
	return row, nil
}

func countActive(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	count, err := store.New(tx).CountActiveLocations(ctx, companyID)
	if err != nil {
		return 0, fmt.Errorf("count active locations: %w", err)
	}
	return count, nil
}

func searchRegions(ctx context.Context, tx pgx.Tx, params store.SearchRegionsParams) ([]store.SearchRegionsRow, error) {
	rows, err := store.New(tx).SearchRegions(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("search regions: %w", err)
	}
	return rows, nil
}

func findRegionsByNames(ctx context.Context, tx pgx.Tx, keys []string) ([]store.FindRegionsByNamesRow, error) {
	rows, err := store.New(tx).FindRegionsByNames(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("find regions by names: %w", err)
	}
	return rows, nil
}

// checkRoom holds the lock of the count until the end of the transaction. The count is a statement of its own, so it sees
// the commit that the lock waited for (D14).
func checkRoom(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	queries := store.New(tx)
	if err := queries.LockLocationCount(ctx, companyID); err != nil {
		return fmt.Errorf("lock location count: %w", err)
	}
	count, err := queries.CountLocations(ctx, companyID)
	if err != nil {
		return fmt.Errorf("count locations: %w", err)
	}
	if count >= maxLocations {
		return ErrLimitReached
	}
	return nil
}

func insert(ctx context.Context, tx pgx.Tx, params store.InsertLocationParams) error {
	if err := store.New(tx).InsertLocation(ctx, params); err != nil {
		return fmt.Errorf("insert location: %w", writeError(err))
	}
	return nil
}

// update writes the row that the caller locked and checked. The conditions of the statement stay as a guard (D12).
func update(ctx context.Context, tx pgx.Tx, params store.UpdateActiveLocationParams) error {
	count, err := store.New(tx).UpdateActiveLocation(ctx, params)
	if err != nil {
		return fmt.Errorf("update location: %w", writeError(err))
	}
	if count == 0 {
		return ErrStaleVersion
	}
	return nil
}

// changeStatus is one statement, so of two parallel calls one finds no row in the old status (D12).
func changeStatus(ctx context.Context, tx pgx.Tx, params store.ChangeLocationStatusParams) error {
	count, err := store.New(tx).ChangeLocationStatus(ctx, params)
	if err != nil {
		return fmt.Errorf("change location status: %w", err)
	}
	if count > 0 {
		return nil
	}
	// The status comes first: a reload does not help when the step is not possible.
	row, err := find(ctx, tx, params.CompanyID, params.ID)
	switch {
	case err != nil:
		return err
	case row.Status == params.OldStatus:
		return ErrStaleVersion
	case row.Status == statusActive:
		return ErrActive
	default:
		return ErrInactive
	}
}

func remove(ctx context.Context, tx pgx.Tx, params store.DeleteLocationParams) error {
	count, err := store.New(tx).DeleteLocation(ctx, params)
	if isReferenced(err) {
		return ErrInUse
	}
	if err != nil {
		return fmt.Errorf("delete location: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err := find(ctx, tx, params.CompanyID, params.ID); err != nil {
		return err
	}
	return ErrStaleVersion
}

// isReferenced reports that a foreign key of another table holds the row. The tables of later modules have their own
// constraint names, so the code of the error decides. PostgreSQL 18 reports ON DELETE RESTRICT as restrict_violation.
func isReferenced(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (pgErr.Code == "23001" || pgErr.Code == "23503")
}

// writeError turns a violated constraint into a business error (E03).
func writeError(err error) error {
	switch {
	case db.IsConstraint(err, "locations_company_id_code_uq"):
		return ErrCodeTaken
	case db.IsConstraint(err, "locations_company_id_name_uq"):
		return ErrNameTaken
	case db.IsConstraint(err, "locations_district_code_fk"):
		return ErrUnknownDistrict
	// The district is checked before a write with a village, so this key means the village.
	case db.IsConstraint(err, "locations_district_code_village_code_fk"):
		return ErrUnknownVillage
	}
	return err
}

func regionsByPostalCodes(ctx context.Context, tx pgx.Tx, codes []string) ([]store.RegionsByPostalCodesRow, error) {
	rows, err := store.New(tx).RegionsByPostalCodes(ctx, codes)
	if err != nil {
		return nil, fmt.Errorf("list regions of postal codes: %w", err)
	}
	return rows, nil
}

// matchKeys returns, for each row in its order, the code and the name as the unique indexes compare them, and the
// Location that has each one. sqlc cannot type unnest of two arrays with their order.
func matchKeys(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, codes, names []string) ([]importKey, error) {
	rows, err := tx.Query(ctx, `
		SELECT upper(sent.code), lower(sent.name), by_code.id, by_name.id
		FROM unnest(@codes::text[], @names::text[]) WITH ORDINALITY AS sent(code, name, ord)
			LEFT JOIN locations by_code ON by_code.company_id = @company_id AND upper(by_code.code) = upper(sent.code)
			LEFT JOIN locations by_name ON by_name.company_id = @company_id AND lower(by_name.name) = lower(sent.name)
		ORDER BY sent.ord`, pgx.NamedArgs{"company_id": companyID, "codes": codes, "names": names})
	if err != nil {
		return nil, fmt.Errorf("match import rows: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[importKey])
	if err != nil {
		return nil, fmt.Errorf("match import rows: %w", err)
	}
	return found, nil
}

// locationsByIDs reads the Locations that have the code of a row.
func locationsByIDs(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, keys []importKey,
) (map[uuid.UUID]store.GetLocationRow, error) {
	ids := []uuid.UUID{}
	for _, key := range keys {
		if key.CodeID != nil {
			ids = append(ids, *key.CodeID)
		}
	}
	rows, err := store.New(tx).GetLocationsByIDs(ctx, store.GetLocationsByIDsParams{CompanyID: companyID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("get locations of an import: %w", err)
	}
	return byID(rows), nil
}

// countAll counts the Locations of the Company, also the inactive ones (BR27).
func countAll(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	count, err := store.New(tx).CountLocations(ctx, companyID)
	if err != nil {
		return 0, fmt.Errorf("count locations: %w", err)
	}
	return count, nil
}

// lockCount holds the lock of the Location count until the end of the transaction, as an add does (D14).
func lockCount(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	if err := store.New(tx).LockLocationCount(ctx, companyID); err != nil {
		return fmt.Errorf("lock location count: %w", err)
	}
	return nil
}

// lockByCodes locks the Locations that have one of the codes, in the order of their ids.
func lockByCodes(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, codes []string) error {
	_, err := store.New(tx).LockLocationsByCodes(ctx, store.LockLocationsByCodesParams{CompanyID: companyID, Codes: codes})
	if err != nil {
		return fmt.Errorf("lock locations of an import: %w", err)
	}
	return nil
}

// importedColumns are the values of many Locations, one array per column, for one statement.
type importedColumns struct {
	ids                                       []uuid.UUID
	versions                                  []int32
	codes, names, kinds, addresses, districts []string
	zones                                     []string
	villages, postals, phones                 []*string
	latitudes, longitudes                     []*float64
	radii                                     []*int32
}

func (c *importedColumns) add(id uuid.UUID, version int32, in LocationInput) {
	latitude, longitude, radius := in.Point.columns()
	c.ids, c.versions = append(c.ids, id), append(c.versions, version)
	c.codes, c.names, c.kinds = append(c.codes, in.Code), append(c.names, in.Name), append(c.kinds, in.Kind)
	c.addresses, c.districts = append(c.addresses, in.Address), append(c.districts, in.DistrictCode)
	c.villages, c.postals, c.phones = append(c.villages, in.VillageCode), append(c.postals, in.PostalCode), append(c.phones, in.Phone)
	c.latitudes, c.longitudes, c.radii = append(c.latitudes, latitude), append(c.longitudes, longitude), append(c.radii, radius)
	c.zones = append(c.zones, *in.TimeZone) // the check of a row always sets it
}

func (c *importedColumns) args(companyID uuid.UUID) pgx.NamedArgs {
	return pgx.NamedArgs{
		"company_id": companyID, "ids": c.ids, "versions": c.versions, "codes": c.codes, "names": c.names,
		"kinds": c.kinds, "addresses": c.addresses, "districts": c.districts, "villages": c.villages,
		"postals": c.postals, "phones": c.phones, "latitudes": c.latitudes, "longitudes": c.longitudes,
		"radii": c.radii, "zones": c.zones,
	}
}

// importedRows is the unnest of importedColumns. sqlc cannot type an unnest of many arrays.
const importedRows = ` unnest(@ids::uuid[], @versions::int[], @codes::text[], @names::text[], @kinds::text[],
	@addresses::text[], @districts::text[], @villages::text[], @postals::text[], @phones::text[], @latitudes::float8[],
	@longitudes::float8[], @radii::int[], @zones::text[]) AS sent(id, version, code, name, kind, address,
	district_code, village_code, postal_code, phone, latitude, longitude, radius_m, time_zone)`

// insertImported adds the new Locations of an import with one statement.
func insertImported(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, columns *importedColumns) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO locations (id, company_id, code, name, kind, address, district_code, village_code, postal_code,
			phone, latitude, longitude, radius_m, time_zone)
		SELECT sent.id, @company_id, sent.code, sent.name, sent.kind, sent.address, sent.district_code,
			sent.village_code, sent.postal_code, sent.phone, sent.latitude, sent.longitude, sent.radius_m, sent.time_zone
		FROM`+importedRows, columns.args(companyID))
	if err != nil {
		return fmt.Errorf("insert imported locations: %w", writeError(err))
	}
	return nil
}

// updateImported writes the changed Locations of an import with one statement. Each row must still have the version
// that was read (D12); the code stays.
func updateImported(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, columns *importedColumns) error {
	tag, err := tx.Exec(ctx, `
		UPDATE locations SET name = sent.name, kind = sent.kind, address = sent.address,
			district_code = sent.district_code, village_code = sent.village_code, postal_code = sent.postal_code,
			phone = sent.phone, latitude = sent.latitude, longitude = sent.longitude, radius_m = sent.radius_m,
			time_zone = sent.time_zone, version = locations.version + 1, updated_at = now()
		FROM`+importedRows+`
		WHERE locations.company_id = @company_id AND locations.id = sent.id AND locations.version = sent.version
			AND locations.status = 'active'`, columns.args(companyID))
	if err != nil {
		return fmt.Errorf("update imported locations: %w", writeError(err))
	}
	if tag.RowsAffected() != int64(len(columns.ids)) {
		return ErrStaleVersion
	}
	return nil
}
