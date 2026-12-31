-- Rights of an Account. The caller reads them as the Account, which the policies show in every Company (ADR 0025).

-- name: ListCompanyRoleKeys :many
-- No row means no Jabatan. A Jabatan without keys gives one row with a NULL key.
SELECT r.role_id, k.key
FROM account_company_roles r
LEFT JOIN company_role_keys k ON k.company_id = r.company_id AND k.role_id = r.role_id
WHERE r.company_id = @company_id AND r.account_id = @account_id
ORDER BY k.key;

-- name: ListGroupRoleKeys :many
SELECT ro.id AS role_id, ro.is_system, k.key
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

-- name: ListAccountCompanyKeys :many
-- A Jabatan without keys gives no row.
SELECT r.company_id, k.key FROM account_company_roles r
JOIN company_role_keys k ON k.company_id = r.company_id AND k.role_id = r.role_id
WHERE r.account_id = @account_id
ORDER BY r.company_id, k.key;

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

-- The structure of a Company. Every change takes LockStructure first, before its rows (flow.md → Locks).

-- name: LockStructure :exec
SELECT pg_advisory_xact_lock(hashtextextended('organization.structure:' || @company_id::uuid::text, 0));

-- name: ListDivisions :many
SELECT id, parent_id, name, version FROM divisions WHERE company_id = @company_id ORDER BY lower(name), id;

-- name: InsertDivision :one
INSERT INTO divisions (id, company_id, parent_id, name) VALUES (@id, @company_id, sqlc.narg(parent_id), @name)
RETURNING id, parent_id, name, version;

-- name: UpdateDivision :one
UPDATE divisions SET parent_id = sqlc.narg(parent_id), name = @name, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version
RETURNING id, parent_id, name, version;

-- name: DeleteDivision :execrows
DELETE FROM divisions WHERE company_id = @company_id AND id = @id;

-- name: ListCompanyRoles :many
SELECT r.id, r.division_id, r.position_id, p.name AS position_name, r.version,
    (SELECT count(*) FROM account_company_roles h
     WHERE h.company_id = r.company_id AND h.role_id = r.id)::int AS people_count,
    ARRAY(SELECT k.key FROM company_role_keys k
          WHERE k.company_id = r.company_id AND k.role_id = r.id)::text[] AS keys
FROM company_roles r
JOIN positions p ON p.id = r.position_id
WHERE r.company_id = @company_id
ORDER BY p.rank, r.id;

-- name: CountCompanyRoles :one
SELECT count(*) FROM company_roles WHERE company_id = @company_id;

-- name: InsertCompanyRole :one
WITH added AS (
    INSERT INTO company_roles (id, company_id, division_id, position_id)
    VALUES (@id, @company_id, @division_id, @position_id)
    RETURNING id, division_id, position_id, version
)
SELECT a.id, a.division_id, a.position_id, a.version, coalesce(p.name, '')::text AS position_name
FROM added a LEFT JOIN positions p ON p.id = a.position_id;

-- name: LockCompanyRole :one
-- Each change of the rights of a Jabatan, and its delete. Whoever gives the Jabatan holds the row FOR SHARE.
SELECT id, division_id, position_id, version FROM company_roles
WHERE company_id = @company_id AND id = @id FOR UPDATE;

-- name: ListKeysOfCompanyRole :many
SELECT key FROM company_role_keys WHERE company_id = @company_id AND role_id = @role_id ORDER BY key;

-- name: InsertKeysOfCompanyRole :exec
INSERT INTO company_role_keys (company_id, role_id, key) SELECT @company_id, @role_id, unnest(@keys::text[]);

-- name: RaiseCompanyRoleVersion :exec
UPDATE company_roles SET version = version + 1, updated_at = now() WHERE company_id = @company_id AND id = @id;

-- name: GetCompanyRole :one
SELECT r.id, r.division_id, d.name AS division_name, r.position_id, p.name AS position_name, r.version,
    (SELECT count(*) FROM account_company_roles h
     WHERE h.company_id = r.company_id AND h.role_id = r.id)::int AS people_count
FROM company_roles r
JOIN divisions d ON d.company_id = r.company_id AND d.id = r.division_id
JOIN positions p ON p.id = r.position_id
WHERE r.company_id = @company_id AND r.id = @id;

-- name: ListCompanyRoleHolders :many
SELECT account_id FROM account_company_roles
WHERE company_id = @company_id AND role_id = @role_id
ORDER BY created_at, account_id LIMIT @max_rows;

-- name: DeleteKeysOfCompanyRole :exec
DELETE FROM company_role_keys WHERE company_id = @company_id AND role_id = @role_id AND key = ANY(@keys::text[]);

-- name: DeleteCompanyRole :execrows
DELETE FROM company_roles WHERE company_id = @company_id AND id = @id;

-- The rows of a copy, with one statement per table (D09).

-- name: InsertDivisions :exec
-- The nil UUID stands for "at the top", because the array holds no NULL. A parent may be a row of the same statement.
INSERT INTO divisions (id, company_id, parent_id, name)
SELECT unnest(@ids::uuid[]), @company_id,
    nullif(unnest(@parent_ids::uuid[]), '00000000-0000-0000-0000-000000000000'::uuid), unnest(@names::text[]);

-- name: InsertCompanyRoles :exec
INSERT INTO company_roles (id, company_id, division_id, position_id)
SELECT unnest(@ids::uuid[]), @company_id, unnest(@division_ids::uuid[]), unnest(@position_ids::uuid[]);

-- name: InsertKeysOfCompanyRoles :exec
INSERT INTO company_role_keys (company_id, role_id, key)
SELECT @company_id, unnest(@role_ids::uuid[]), unnest(@keys::text[]);

-- Who holds a Jabatan. The caller of a give or a take holds the row of the Account.

-- name: GetHeldCompanyRole :one
SELECT role_id FROM account_company_roles WHERE company_id = @company_id AND account_id = @account_id;

-- name: ShareCompanyRoles :many
-- The rights of a Jabatan stay as they are, and it is not deleted, while somebody receives or loses it (D14).
SELECT id FROM company_roles WHERE company_id = @company_id AND id = ANY(@ids::uuid[]) ORDER BY id FOR SHARE;

-- name: ListKeysOfCompanyRoles :many
SELECT DISTINCT key FROM company_role_keys WHERE company_id = @company_id AND role_id = ANY(@role_ids::uuid[]) ORDER BY key;

-- name: SetCompanyRoleHolder :exec
INSERT INTO account_company_roles (company_id, account_id, role_id) VALUES (@company_id, @account_id, @role_id)
ON CONFLICT (company_id, account_id) DO UPDATE SET role_id = excluded.role_id, updated_at = now();

-- name: DeleteCompanyRoleHolder :exec
DELETE FROM account_company_roles WHERE company_id = @company_id AND account_id = @account_id;

-- name: ListCompanyRoleOptions :many
-- beyond are the keys that the caller may not give. A Jabatan with one of them is no choice.
SELECT r.id, (d.name || ' · ' || p.name)::text AS label
FROM company_roles r
JOIN divisions d ON d.company_id = r.company_id AND d.id = r.division_id
JOIN positions p ON p.id = r.position_id
WHERE r.company_id = @company_id
    AND (cardinality(@ids::uuid[]) = 0 OR r.id = ANY(@ids::uuid[]))
    AND strpos(lower(d.name || ' · ' || p.name), lower(@search::text)) > 0
    AND NOT EXISTS (SELECT 1 FROM company_role_keys k
                    WHERE k.company_id = r.company_id AND k.role_id = r.id AND k.key = ANY(@beyond::text[]))
ORDER BY lower(d.name), p.rank, r.id
LIMIT @max_rows;

-- The roles of a page of Accounts, for the lists of auth. An Account without a role gives no row.

-- name: ListCompanyRolesOfAccounts :many
SELECT h.account_id, h.role_id, (d.name || ' · ' || p.name)::text AS name
FROM account_company_roles h
JOIN company_roles r ON r.company_id = h.company_id AND r.id = h.role_id
JOIN divisions d ON d.company_id = r.company_id AND d.id = r.division_id
JOIN positions p ON p.id = r.position_id
WHERE h.company_id = @company_id AND h.account_id = ANY(@account_ids::uuid[]);

-- name: ListGroupRolesOfAccounts :many
SELECT h.account_id, h.role_id, r.name, r.is_system
FROM account_group_roles h
JOIN group_roles r ON r.id = h.role_id
WHERE h.account_id = ANY(@account_ids::uuid[]);

-- name: ListAccountsWithCompanyRole :many
-- No limit: the form of the username bounds the Accounts of the Group (AccountsWithRole).
SELECT account_id FROM account_company_roles WHERE company_id = @company_id;

-- name: HasCompanyRole :one
SELECT EXISTS (SELECT 1 FROM company_roles WHERE company_id = @company_id);

-- name: ListAccountsWithCompanyRight :many
-- The bound is the one of ListAccountsWithCompanyRole. A key that the registry does not know is no right (BR12).
SELECT h.account_id FROM account_company_roles h
WHERE h.company_id = @company_id AND EXISTS (
    SELECT 1 FROM company_role_keys k
    WHERE k.company_id = h.company_id AND k.role_id = h.role_id AND k.key = ANY(@known_keys::text[]));

-- The Group roles

-- name: LockGroupRoleList :exec
-- An add takes it, because the limit is a rule over all rows.
SELECT pg_advisory_xact_lock(hashtextextended('organization.group_roles', 0));

-- name: CountGroupRoles :one
SELECT count(*) FROM group_roles;

-- name: ListGroupRoles :many
SELECT r.id, r.name, r.is_system, r.version,
    (SELECT count(*) FROM account_group_roles h WHERE h.role_id = r.id)::int AS people_count,
    ARRAY(SELECT k.key FROM group_role_keys k WHERE k.role_id = r.id)::text[] AS keys
FROM group_roles r
ORDER BY r.is_system DESC, lower(r.name), r.id;

-- name: GetGroupRole :one
SELECT r.id, r.name, r.is_system, r.version,
    (SELECT count(*) FROM account_group_roles h WHERE h.role_id = r.id)::int AS people_count,
    ARRAY(SELECT k.key FROM group_role_keys k WHERE k.role_id = r.id ORDER BY k.key)::text[] AS keys
FROM group_roles r
WHERE r.id = @id;

-- name: InsertGroupRole :exec
INSERT INTO group_roles (id, name) VALUES (@id, @name);

-- name: LockGroupRole :one
SELECT id, name, is_system, version FROM group_roles WHERE id = @id FOR UPDATE;

-- name: RenameGroupRole :exec
UPDATE group_roles SET name = @name, version = version + 1, updated_at = now() WHERE id = @id;

-- name: RaiseGroupRoleVersion :exec
UPDATE group_roles SET version = version + 1, updated_at = now() WHERE id = @id;

-- name: InsertKeysOfGroupRole :exec
INSERT INTO group_role_keys (role_id, key) SELECT @role_id, unnest(@keys::text[]);

-- name: DeleteKeysOfGroupRole :exec
DELETE FROM group_role_keys WHERE role_id = @role_id AND key = ANY(@keys::text[]);

-- name: DeleteGroupRole :exec
DELETE FROM group_roles WHERE id = @id;

-- name: ListGroupRoleHolders :many
SELECT account_id FROM account_group_roles WHERE role_id = @role_id ORDER BY created_at, account_id LIMIT @max_rows;

-- name: ShareGroupRoles :many
SELECT id, is_system FROM group_roles WHERE id = ANY(@ids::uuid[]) ORDER BY id FOR SHARE;

-- name: ListKeysOfGroupRoles :many
SELECT DISTINCT key FROM group_role_keys WHERE role_id = ANY(@role_ids::uuid[]) ORDER BY key;

-- name: SetGroupRoleHolder :exec
INSERT INTO account_group_roles (account_id, role_id) VALUES (@account_id, @role_id)
ON CONFLICT (account_id) DO UPDATE SET role_id = excluded.role_id, updated_at = now();

-- name: DeleteGroupRoleHolder :exec
DELETE FROM account_group_roles WHERE account_id = @account_id;

-- name: ListGroupRoleOptions :many
SELECT r.id, r.name AS label
FROM group_roles r
WHERE NOT r.is_system
    AND (cardinality(@ids::uuid[]) = 0 OR r.id = ANY(@ids::uuid[]))
    AND strpos(lower(r.name), lower(@search::text)) > 0
    AND NOT EXISTS (SELECT 1 FROM group_role_keys k WHERE k.role_id = r.id AND k.key = ANY(@beyond::text[]))
ORDER BY lower(r.name), r.id
LIMIT @max_rows;

-- The Positions of the Group. An add, a delete, and a new order take LockPositions first.

-- name: LockPositions :exec
SELECT pg_advisory_xact_lock(hashtextextended('organization.positions', 0));

-- name: ListPositions :many
-- A delete leaves a gap in the stored ranks, so the shown rank is counted.
SELECT id, name, version, (row_number() OVER (ORDER BY rank))::int AS shown_rank FROM positions ORDER BY rank;

-- name: ListPositionsForOrder :many
-- NO KEY: a new Jabatan that names a Position does not wait for the order.
SELECT id, version FROM positions ORDER BY rank FOR NO KEY UPDATE;

-- name: InsertPosition :exec
INSERT INTO positions (id, name, rank) SELECT @id, @name, coalesce(max(rank), 0) + 1 FROM positions;

-- name: RenamePosition :execrows
UPDATE positions SET name = @name, version = version + 1, updated_at = now()
WHERE id = @id AND version = @version;

-- name: SetPositionOrder :many
-- The place in the list is the new rank. A Position that keeps its rank keeps its version.
UPDATE positions p SET rank = o.place::int, version = p.version + 1, updated_at = now()
FROM unnest(@ids::uuid[]) WITH ORDINALITY AS o(id, place)
WHERE p.id = o.id AND p.rank <> o.place
RETURNING p.id;

-- name: DeletePosition :execrows
DELETE FROM positions WHERE id = @id;
