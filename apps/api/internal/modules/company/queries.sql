-- name: GetCompany :one
SELECT * FROM companies WHERE id = @id;

-- name: LockCompany :one
-- NO KEY: nobody changes the id, so a record that names the Company need not wait.
SELECT * FROM companies WHERE id = @id FOR NO KEY UPDATE;

-- name: ListActiveCompanies :many
SELECT id, name, logo_key FROM companies WHERE status = 'active' ORDER BY name, id;

-- name: ListActiveCompaniesByIDs :many
SELECT id, name, logo_key FROM companies WHERE status = 'active' AND id = ANY(@ids::uuid[]) ORDER BY name, id;

-- name: LockCompanyCount :exec
-- Two new Companies wait for each other, so the count stays true until the commit.
SELECT pg_advisory_xact_lock(hashtextextended('companies.count', 0));

-- name: CountCompanies :one
SELECT count(*) FROM companies;

-- name: InsertCompany :one
INSERT INTO companies (id, code, name, address, phone, email)
VALUES (@id, @code, @name, @address, @phone, @email)
RETURNING *;

-- name: UpdateActiveCompany :one
UPDATE companies
SET code = @code, name = @name, address = @address, phone = @phone, email = @email,
    version = version + 1, updated_at = now()
WHERE id = @id AND version = @version AND status = 'active'
RETURNING *;

-- name: ChangeCompanyStatus :one
UPDATE companies
SET status = @new_status, version = version + 1, updated_at = now()
WHERE id = @id AND version = @version AND status = @old_status
RETURNING *;

-- name: SetActiveCompanyLogo :one
-- The version stays: the logo is no field of the form, so an open form must not become stale.
UPDATE companies SET logo_key = sqlc.narg(logo_key), updated_at = now()
WHERE id = @id AND status = 'active'
RETURNING *;

-- name: GetGroupProfile :one
SELECT name, version FROM group_profile;

-- name: InsertGroupProfile :one
INSERT INTO group_profile (name) VALUES (@name)
ON CONFLICT (id) DO NOTHING
RETURNING name, version;

-- name: UpdateGroupProfile :one
UPDATE group_profile SET name = @name, version = version + 1, updated_at = now()
WHERE version = @version
RETURNING name, version;
