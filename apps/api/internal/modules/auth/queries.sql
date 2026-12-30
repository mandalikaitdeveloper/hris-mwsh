-- name: GetLiveSession :one
-- A closed Account matches nothing. The database compares both ends; only an employee session has no fixed one (BR7).
SELECT s.id, s.account_id
FROM sessions s
JOIN accounts a ON a.id = s.account_id AND a.status = 'active'
WHERE s.token_hash = @token_hash
  AND s.audience = @audience
  AND s.revoked_at IS NULL
  AND (s.expires_at IS NULL OR s.expires_at > now())
  AND s.last_seen_at > now() - make_interval(mins => @idle_minutes::int);

-- name: TouchSession :exec
-- At most one write per minute and session (S31).
UPDATE sessions SET last_seen_at = now(), updated_at = now()
WHERE id = @id AND last_seen_at < now() - interval '1 minute';

-- name: InsertSession :exec
-- Without a lifetime the sum is NULL: the session has no fixed end.
INSERT INTO sessions (id, account_id, audience, token_hash, password_at, expires_at)
VALUES (@id, @account_id, @audience, @token_hash, @password_at,
        now() + make_interval(mins => sqlc.narg(lifetime_minutes)::int));

-- name: GetBoundEmployee :one
-- The caller reads this as the Account, before the Company is known (ADR 0015).
SELECT company_id, employee_id FROM account_employees WHERE account_id = @account_id;

-- name: ListCompanyRoleKeys :many
-- No row means no role. A role without keys gives one row with a NULL key.
SELECT k.key
FROM account_company_roles r
LEFT JOIN role_keys k ON k.role_id = r.role_id
WHERE r.company_id = @company_id AND r.account_id = @account_id
ORDER BY k.key;

-- name: ListGroupRoleKeys :many
SELECT ro.is_system, k.key
FROM account_group_roles r
JOIN roles ro ON ro.id = r.role_id
LEFT JOIN role_keys k ON k.role_id = r.role_id
WHERE r.account_id = @account_id
ORDER BY k.key;
