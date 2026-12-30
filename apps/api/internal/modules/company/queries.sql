-- name: GetCompany :one
SELECT id, name, status FROM companies WHERE id = @id;
