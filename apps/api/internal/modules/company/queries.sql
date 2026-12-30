-- name: GetCompany :one
SELECT id, name, status FROM companies WHERE id = @id;

-- name: ListActiveCompanies :many
SELECT id, name FROM companies WHERE status = 'active' ORDER BY name, id;

-- name: ListActiveCompaniesByIDs :many
SELECT id, name FROM companies WHERE status = 'active' AND id = ANY(@ids::uuid[]) ORDER BY name, id;
