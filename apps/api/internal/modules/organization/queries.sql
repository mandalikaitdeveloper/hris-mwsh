-- Rights of an Account. The caller reads them as the Account, which the policies show in every Company (ADR 0025).

-- name: ListCompanyRoleKeys :many
-- No row means no Jabatan. A Jabatan without keys gives one row with a NULL key.
SELECT k.key
FROM account_company_roles r
LEFT JOIN company_role_keys k ON k.company_id = r.company_id AND k.role_id = r.role_id
WHERE r.company_id = @company_id AND r.account_id = @account_id
ORDER BY k.key;

-- name: ListGroupRoleKeys :many
SELECT ro.is_system, k.key
FROM account_group_roles r
JOIN group_roles ro ON ro.id = r.role_id
LEFT JOIN group_role_keys k ON k.role_id = r.role_id
WHERE r.account_id = @account_id
ORDER BY k.key;

-- name: ListAccountCompanyIDs :many
SELECT company_id FROM account_company_roles WHERE account_id = @account_id;

-- name: ListAccountCompanyIDsWithKey :many
-- A Jabatan that holds none of the known keys opens nothing (BR12).
SELECT r.company_id FROM account_company_roles r
WHERE r.account_id = @account_id AND EXISTS (
    SELECT 1 FROM company_role_keys k
    WHERE k.company_id = r.company_id AND k.role_id = r.role_id AND k.key = ANY(@known_keys::text[]));

-- The system role

-- name: LockSystemRole :one
-- Each change that can give or take away a holder starts here, before the Account row (BR28 of auth). A second
-- bootstrap that waited here sees the time of the first one.
SELECT id, first_held_at FROM group_roles WHERE is_system FOR NO KEY UPDATE;

-- name: ListSystemRoleHolders :many
SELECT r.account_id FROM account_group_roles r JOIN group_roles ro ON ro.id = r.role_id AND ro.is_system;

-- name: SetSystemRoleFirstHeld :execrows
-- cmd/bootstrap runs this and the next one as the owner: hris_app may do neither for the system role.
UPDATE group_roles SET first_held_at = now(), updated_at = now() WHERE id = @id AND first_held_at IS NULL;

-- name: InsertGroupRoleHolder :exec
INSERT INTO account_group_roles (account_id, role_id) VALUES (@account_id, @role_id);
