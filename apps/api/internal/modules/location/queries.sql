-- The list is in repository.go: sqlc cannot check a query with optional filters.

-- name: GetLocation :one
SELECT l.id, l.code, l.name, l.kind, l.address, l.province_code, p.name AS province_name, l.phone, l.latitude, l.longitude,
    l.radius_m, l.time_zone, l.status, l.version
FROM locations l JOIN provinces p ON p.code = l.province_code
WHERE l.company_id = @company_id AND l.id = @id;

-- name: LockLocation :one
-- A change compares the fields under this lock, so the names of its audit entry are true (D14).
SELECT l.id, l.code, l.name, l.kind, l.address, l.province_code, p.name AS province_name, l.phone, l.latitude, l.longitude,
    l.radius_m, l.time_zone, l.status, l.version
FROM locations l JOIN provinces p ON p.code = l.province_code
WHERE l.company_id = @company_id AND l.id = @id
FOR UPDATE OF l;

-- name: GetProvinceZone :one
SELECT time_zone FROM provinces WHERE code = @code;

-- name: CountActiveLocations :one
SELECT count(*) FROM locations WHERE company_id = @company_id AND status = 'active';

-- name: ListProvinces :many
SELECT code, name, time_zone FROM provinces ORDER BY name;

-- name: LockLocationCount :exec
-- One insert per Company at a time, so the limit holds (D14).
SELECT pg_advisory_xact_lock(hashtextextended('location.count:' || @company_id::uuid::text, 0));

-- name: CountLocations :one
SELECT count(*) FROM locations WHERE company_id = @company_id;

-- name: InsertLocation :exec
INSERT INTO locations (id, company_id, code, name, kind, address, province_code, phone, latitude, longitude, radius_m, time_zone)
VALUES (@id, @company_id, @code, @name, @kind, @address, @province_code, sqlc.narg(phone), sqlc.narg(latitude),
    sqlc.narg(longitude), sqlc.narg(radius_m), @time_zone);

-- name: UpdateActiveLocation :execrows
UPDATE locations SET code = @code, name = @name, kind = @kind, address = @address, province_code = @province_code,
    phone = sqlc.narg(phone), latitude = sqlc.narg(latitude), longitude = sqlc.narg(longitude), radius_m = sqlc.narg(radius_m),
    time_zone = @time_zone, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version AND status = 'active';

-- name: ChangeLocationStatus :execrows
UPDATE locations SET status = @new_status, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND status = @old_status AND version = @version;

-- name: DeleteLocation :execrows
DELETE FROM locations WHERE company_id = @company_id AND id = @id AND version = @version;
