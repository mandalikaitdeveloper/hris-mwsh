-- The list is in repository.go: sqlc cannot check a query with optional filters.

-- name: GetLocation :one
SELECT l.id, l.code, l.name, l.kind, l.address, l.district_code, d.name AS district_name, r.name AS regency_name,
    p.name AS province_name, p.time_zone AS province_time_zone, l.village_code, v.name AS village_name, l.postal_code, l.phone,
    l.latitude, l.longitude, l.radius_m, l.time_zone, l.status, l.version
FROM locations l
    JOIN districts d ON d.code = l.district_code
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
    LEFT JOIN villages v ON v.code = l.village_code
WHERE l.company_id = @company_id AND l.id = @id;

-- name: LockLocation :one
-- The lock takes the row alone. With a join, PostgreSQL gives no row after a committed change of the district. The
-- caller reads the row and its names with GetLocation, a statement of its own with a new snapshot (D14).
SELECT id FROM locations WHERE company_id = @company_id AND id = @id FOR UPDATE;

-- name: GetRegion :one
-- The zone of the province of a district, and the postal code of the village. The code of the village is set only for
-- a village of this district (location BR17).
SELECT p.time_zone, v.postal_code
FROM districts d
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
    LEFT JOIN villages v ON v.district_code = d.code AND v.code = sqlc.narg(village_code)
WHERE d.code = @district_code;

-- name: SearchRegions :many
-- words is a tsquery of letters and digits only. The own name that starts with first_word comes first, then a district
-- before a village, then name and code (location BR19).
SELECT p.code AS province_code, p.name AS province_name, r.code AS regency_code, r.name AS regency_name,
    d.code AS district_code, d.name AS district_name, v.code AS village_code, v.name AS village_name, v.postal_code,
    p.time_zone
FROM (
    SELECT matched.district_code, matched.village_code, matched.own_name, matched.level, matched.code
    FROM (
        SELECT code AS district_code, NULL::text AS village_code, name AS own_name, 0 AS level, code
        FROM districts WHERE districts.search @@ to_tsquery('simple', @words::text)
        UNION ALL
        SELECT district_code, code, name, 1, code
        FROM villages WHERE villages.search @@ to_tsquery('simple', @words::text)
    ) AS matched
    ORDER BY lower(matched.own_name) ^@ lower(@first_word::text) DESC, matched.level, matched.own_name, matched.code
    LIMIT 20
) AS found
    JOIN districts d ON d.code = found.district_code
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
    LEFT JOIN villages v ON v.code = found.village_code
ORDER BY lower(found.own_name) ^@ lower(@first_word::text) DESC, found.level, found.own_name, found.code;

-- name: FindRegionsByNames :many
-- The districts that one of the keys names, in a regency that one of them names, with each village of the district that
-- a key names. A key is a name without capitals and signs, with and without each leading word. So this finds more than
-- the names, and chooseRegion compares them exactly (location BR30). The names of the villages are compared in one scan
-- of the table: sqlc cannot type a join that reads them by district.
SELECT p.code AS province_code, p.name AS province_name, r.code AS regency_code, r.name AS regency_name,
    d.code AS district_code, d.name AS district_name, v.code AS village_code, v.name AS village_name, v.postal_code,
    p.time_zone
FROM regencies r
    JOIN provinces p ON p.code = r.province_code
    JOIN districts d ON d.regency_code = r.code
    LEFT JOIN villages v ON v.district_code = d.code
        AND regexp_replace(lower(v.name), '[^[:alnum:]]', '', 'g') = ANY (@keys::text[])
WHERE regexp_replace(lower(r.name), '[^[:alnum:]]', '', 'g') = ANY (@keys::text[])
    AND regexp_replace(lower(d.name), '[^[:alnum:]]', '', 'g') = ANY (@keys::text[])
ORDER BY d.code, v.code;

-- name: CountActiveLocations :one
SELECT count(*) FROM locations WHERE company_id = @company_id AND status = 'active';

-- name: LockLocationCount :exec
-- One insert per Company at a time, so the limit holds (D14).
SELECT pg_advisory_xact_lock(hashtextextended('location.count:' || @company_id::uuid::text, 0));

-- name: CountLocations :one
SELECT count(*) FROM locations WHERE company_id = @company_id;

-- name: InsertLocation :exec
INSERT INTO locations (id, company_id, code, name, kind, address, district_code, village_code, postal_code, phone,
    latitude, longitude, radius_m, time_zone)
VALUES (@id, @company_id, @code, @name, @kind, @address, @district_code, sqlc.narg(village_code), sqlc.narg(postal_code),
    sqlc.narg(phone), sqlc.narg(latitude), sqlc.narg(longitude), sqlc.narg(radius_m), @time_zone);

-- name: UpdateActiveLocation :execrows
UPDATE locations SET code = @code, name = @name, kind = @kind, address = @address, district_code = @district_code,
    village_code = sqlc.narg(village_code), postal_code = sqlc.narg(postal_code),
    phone = sqlc.narg(phone), latitude = sqlc.narg(latitude), longitude = sqlc.narg(longitude), radius_m = sqlc.narg(radius_m),
    time_zone = @time_zone, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version AND status = 'active';

-- name: ChangeLocationStatus :execrows
UPDATE locations SET status = @new_status, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND status = @old_status AND version = @version;

-- name: DeleteLocation :execrows
DELETE FROM locations WHERE company_id = @company_id AND id = @id AND version = @version;

-- name: RegionsByPostalCodes :many
-- Each village of each district that has one of the postal codes, so a file names its region by postal code and district
-- name in one read (location BR22).
SELECT p.time_zone, d.code AS district_code, d.name AS district_name, v.code AS village_code, v.name AS village_name,
    v.postal_code
FROM villages v
    JOIN districts d ON d.code = v.district_code
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
WHERE v.district_code IN (SELECT found.district_code FROM villages found WHERE found.postal_code = ANY (@codes::text[]))
ORDER BY d.code, v.code;

-- name: GetLocationsByIDs :many
SELECT l.id, l.code, l.name, l.kind, l.address, l.district_code, d.name AS district_name, r.name AS regency_name,
    p.name AS province_name, p.time_zone AS province_time_zone, l.village_code, v.name AS village_name, l.postal_code, l.phone,
    l.latitude, l.longitude, l.radius_m, l.time_zone, l.status, l.version
FROM locations l
    JOIN districts d ON d.code = l.district_code
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
    LEFT JOIN villages v ON v.code = l.village_code
WHERE l.company_id = @company_id AND l.id = ANY (@ids::uuid[]);

-- name: LockLocationsByCodes :many
-- The stored Locations that the rows of an import can change, locked in the order of the id. The lock takes no join
-- (see LockLocation).
SELECT id FROM locations
WHERE company_id = @company_id AND upper(code) IN (SELECT upper(sent.code) FROM unnest(@codes::text[]) AS sent(code))
ORDER BY id FOR UPDATE;
