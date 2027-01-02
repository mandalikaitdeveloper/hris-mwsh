-- +goose Up
-- Who holds a Jabatan of a Company, now or later: the Jabatan for access of an Account, and the dated one of an
-- Employee (ADR 0031). Every question about rights and holders reads this view, so the rule about the instants stands
-- once. account_id is null for an Employee without an Account. holds_now is false before the first day.
-- security_invoker: the policies of the reader hold (D16). statement_timestamp: a statement after a lock sees the time
-- after the wait.
CREATE VIEW held_company_roles WITH (security_invoker = true) AS
SELECT h.company_id, h.role_id, h.account_id, NULL::uuid AS employee_id, true AS holds_now, h.created_at
FROM account_company_roles h
UNION ALL
SELECT e.company_id, e.role_id, b.account_id, e.employee_id, e.starts_at <= statement_timestamp(), e.created_at
FROM employee_roles e
LEFT JOIN account_employees b ON b.company_id = e.company_id AND b.employee_id = e.employee_id
WHERE e.ends_at IS NULL OR e.ends_at > statement_timestamp();
GRANT SELECT ON held_company_roles TO hris_app;

-- +goose Down
DROP VIEW held_company_roles;
