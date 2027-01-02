-- name: GetEmployeeFacts :one
-- The instants decide, so no request looks for a zone (ADR 0031).
SELECT e.name, e.phone, EXISTS (
    SELECT 1 FROM employee_periods p
    WHERE p.company_id = e.company_id AND p.employee_id = e.id
        AND p.starts_at <= statement_timestamp() AND (p.ends_at IS NULL OR p.ends_at > statement_timestamp())
) AS works_now
FROM employees e
WHERE e.company_id = @company_id AND e.id = @id;
