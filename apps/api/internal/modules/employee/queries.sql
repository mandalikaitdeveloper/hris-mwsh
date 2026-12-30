-- name: GetEmployee :one
SELECT id, name, status FROM employees WHERE company_id = @company_id AND id = @id;

-- name: GetEmployeePhone :one
SELECT phone FROM employees WHERE company_id = @company_id AND id = @id;
