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
-- A change compares the fields under this lock, so the names of its audit entry are true (D14).
SELECT l.id, l.code, l.name, l.kind, l.address, l.district_code, d.name AS district_name, r.name AS regency_name,
    p.name AS province_name, p.time_zone AS province_time_zone, l.village_code, v.name AS village_name, l.postal_code, l.phone,
    l.latitude, l.longitude, l.radius_m, l.time_zone, l.status, l.version
FROM locations l
    JOIN districts d ON d.code = l.district_code
    JOIN regencies r ON r.code = d.regency_code
    JOIN provinces p ON p.code = r.province_code
    LEFT JOIN villages v ON v.code = l.village_code
WHERE l.company_id = @company_id AND l.id = @id
FOR UPDATE OF l;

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
