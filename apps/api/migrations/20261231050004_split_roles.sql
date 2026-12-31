-- +goose Up
-- ADR 0025: a Jabatan (company_roles) holds the rights of one Company, a Group role holds setup rights. The Group
-- roles, the system role with first_held_at, their keys, and their holders stay. The Company roles go: they are
-- invented data, and no released data exists.
SET LOCAL lock_timeout = '5s';

-- Delete strategy: hard, only a row without a holder (organization BR15). The name is not stored: it is "Division ·
-- Position" (BR4).
CREATE TABLE company_roles (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    division_id UUID NOT NULL,
    position_id UUID NOT NULL CONSTRAINT company_roles_position_id_fk REFERENCES positions (id),
    version     INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT company_roles_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT company_roles_company_id_division_id_position_id_uq UNIQUE (company_id, division_id, position_id),
    CONSTRAINT company_roles_company_id_division_id_fk
        FOREIGN KEY (company_id, division_id) REFERENCES divisions (company_id, id)
);
CREATE INDEX company_roles_position_id_idx ON company_roles (position_id);
ALTER TABLE company_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE company_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY company_roles_company ON company_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON company_roles TO hris_app;
-- The UPDATE grant also allows the lock of the row.
GRANT UPDATE (version, updated_at) ON company_roles TO hris_app;

-- Delete strategy: hard. The audit log keeps the added and removed keys.
CREATE TABLE company_role_keys (
    company_id UUID NOT NULL,
    role_id    UUID NOT NULL,
    key        TEXT NOT NULL CONSTRAINT company_role_keys_key_ck CHECK (char_length(key) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT company_role_keys_pk PRIMARY KEY (company_id, role_id, key),
    CONSTRAINT company_role_keys_company_id_role_id_fk
        FOREIGN KEY (company_id, role_id) REFERENCES company_roles (company_id, id)
);

DROP TABLE account_company_roles;

-- Delete strategy: hard. The audit log keeps the change. The key says: one Jabatan per Company (BR10).
CREATE TABLE account_company_roles (
    company_id UUID NOT NULL,
    account_id UUID NOT NULL CONSTRAINT account_company_roles_account_id_fk REFERENCES accounts (id),
    role_id    UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT account_company_roles_pk PRIMARY KEY (company_id, account_id),
    CONSTRAINT account_company_roles_company_id_role_id_fk
        FOREIGN KEY (company_id, role_id) REFERENCES company_roles (company_id, id)
);
CREATE INDEX account_company_roles_account_id_idx ON account_company_roles (account_id);
CREATE INDEX account_company_roles_company_id_role_id_idx ON account_company_roles (company_id, role_id);
ALTER TABLE account_company_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_company_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY account_company_roles_company ON account_company_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_company_roles_self ON account_company_roles FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON account_company_roles TO hris_app;
GRANT UPDATE (role_id, updated_at) ON account_company_roles TO hris_app;

ALTER TABLE company_role_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE company_role_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY company_role_keys_company ON company_role_keys
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
-- ADR 0025: the sign-in asks for a right before a Company is set. Reads only, and only of a Jabatan that the set
-- Account holds.
CREATE POLICY company_role_keys_self ON company_role_keys FOR SELECT
    USING ((company_id, role_id) IN (
        SELECT held.company_id, held.role_id FROM account_company_roles held
        WHERE held.account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid)));
GRANT SELECT, INSERT, DELETE ON company_role_keys TO hris_app;

-- Delete strategy: hard, only a row without a holder. No company_id: a Group role works for every Company (BR11).
CREATE TABLE group_roles (
    id            UUID PRIMARY KEY,
    name          TEXT NOT NULL CONSTRAINT group_roles_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    is_system     BOOLEAN NOT NULL DEFAULT false,
    first_held_at TIMESTAMPTZ,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX group_roles_name_uq ON group_roles (lower(name));
CREATE UNIQUE INDEX group_roles_is_system_uq ON group_roles (is_system) WHERE is_system;
-- No right on is_system or first_held_at, neither in an INSERT nor in an UPDATE.
GRANT SELECT, DELETE ON group_roles TO hris_app;
GRANT INSERT (id, name) ON group_roles TO hris_app;
GRANT UPDATE (name, version, updated_at) ON group_roles TO hris_app;

-- Delete strategy: hard. No company_id: the keys of a Group record.
CREATE TABLE group_role_keys (
    role_id    UUID NOT NULL CONSTRAINT group_role_keys_role_id_fk REFERENCES group_roles (id),
    key        TEXT NOT NULL CONSTRAINT group_role_keys_key_ck CHECK (char_length(key) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT group_role_keys_pk PRIMARY KEY (role_id, key)
);
GRANT SELECT, INSERT, DELETE ON group_role_keys TO hris_app;

INSERT INTO group_roles (id, name, is_system, first_held_at, created_at, updated_at)
SELECT id, name, is_system, first_held_at, created_at, updated_at FROM roles WHERE scope = 'group';
INSERT INTO group_role_keys (role_id, key, created_at)
SELECT k.role_id, k.key, k.created_at FROM role_keys k JOIN roles r ON r.id = k.role_id WHERE r.scope = 'group';

-- The holders stay in their table. Dropping scope also drops its foreign key, its check, and its index.
ALTER TABLE account_group_roles DROP CONSTRAINT account_group_roles_role_id_scope_fk;
ALTER TABLE account_group_roles DROP COLUMN scope;
ALTER TABLE account_group_roles
    ADD CONSTRAINT account_group_roles_role_id_fk FOREIGN KEY (role_id) REFERENCES group_roles (id);
CREATE INDEX account_group_roles_role_id_idx ON account_group_roles (role_id);
GRANT INSERT, DELETE ON account_group_roles TO hris_app;
GRANT UPDATE (role_id, updated_at) ON account_group_roles TO hris_app;

DROP TABLE role_keys;
DROP TABLE roles;
DROP FUNCTION role_keys_protect_system();
DROP FUNCTION roles_protect_system();

-- The system role takes every key from the registry, so nobody may change, delete, or give keys to its row (BR26 of
-- auth). first_held_at goes from null to a time once: cmd/bootstrap reads it to run only once (BR29).
-- +goose StatementBegin
CREATE FUNCTION group_roles_protect_system() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP = 'UPDATE'
        AND OLD.first_held_at IS NULL AND NEW.first_held_at IS NOT NULL
        AND to_jsonb(NEW) - '{first_held_at,updated_at}'::text[] = to_jsonb(OLD) - '{first_held_at,updated_at}'::text[]
    THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'the system role cannot be changed or deleted'
        USING ERRCODE = 'restrict_violation', CONSTRAINT = 'group_roles_system_protected';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER group_roles_system_protected BEFORE UPDATE OR DELETE ON group_roles
    FOR EACH ROW WHEN (OLD.is_system) EXECUTE FUNCTION group_roles_protect_system();

-- +goose StatementBegin
CREATE FUNCTION group_role_keys_protect_system() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM group_roles WHERE id = NEW.role_id AND is_system) THEN
        RAISE EXCEPTION 'the system role holds no keys'
            USING ERRCODE = 'restrict_violation', CONSTRAINT = 'group_role_keys_system_protected';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER group_role_keys_system_protected BEFORE INSERT OR UPDATE ON group_role_keys
    FOR EACH ROW EXECUTE FUNCTION group_role_keys_protect_system();

-- hris_app now writes the holders of Group roles. No operation gives or takes the system role (organization AB5, BR30
-- of auth), so only a role with the rights of the table owner may: cmd/bootstrap and cmd/seed.
-- +goose StatementBegin
CREATE FUNCTION account_group_roles_protect_system() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
DECLARE
    named UUID[];
BEGIN
    IF TG_OP = 'INSERT' THEN
        named := ARRAY[NEW.role_id];
    ELSIF TG_OP = 'DELETE' THEN
        named := ARRAY[OLD.role_id];
    ELSE
        named := ARRAY[OLD.role_id, NEW.role_id];
    END IF;
    IF EXISTS (SELECT 1 FROM group_roles WHERE id = ANY (named) AND is_system)
        AND NOT pg_has_role(current_user, (SELECT relowner FROM pg_class WHERE oid = TG_RELID), 'MEMBER')
    THEN
        RAISE EXCEPTION 'only the owner of the tables gives or takes the system role'
            USING ERRCODE = 'restrict_violation', CONSTRAINT = 'account_group_roles_system_protected';
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER account_group_roles_system_protected BEFORE INSERT OR UPDATE OR DELETE ON account_group_roles
    FOR EACH ROW EXECUTE FUNCTION account_group_roles_protect_system();

-- +goose Down
-- The Group roles go back with their keys and holders. Each Jabatan and its holders are lost: the old tables cannot
-- hold them.
SET LOCAL lock_timeout = '5s';
DROP TRIGGER account_group_roles_system_protected ON account_group_roles;
DROP FUNCTION account_group_roles_protect_system();

CREATE TABLE roles (
    id            UUID PRIMARY KEY,
    scope         TEXT NOT NULL CONSTRAINT roles_scope_ck CHECK (scope IN ('company', 'group')),
    name          TEXT NOT NULL CONSTRAINT roles_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    is_system     BOOLEAN NOT NULL DEFAULT false,
    first_held_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT roles_scope_name_uq UNIQUE (scope, name),
    CONSTRAINT roles_id_scope_uq UNIQUE (id, scope),
    CONSTRAINT roles_is_system_scope_ck CHECK (NOT is_system OR scope = 'group')
);
CREATE UNIQUE INDEX roles_is_system_uq ON roles (is_system) WHERE is_system;
GRANT SELECT ON roles TO hris_app;
GRANT UPDATE (updated_at) ON roles TO hris_app;

CREATE TABLE role_keys (
    role_id    UUID NOT NULL CONSTRAINT role_keys_role_id_fk REFERENCES roles (id),
    key        TEXT NOT NULL CONSTRAINT role_keys_key_ck CHECK (char_length(key) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT role_keys_pk PRIMARY KEY (role_id, key)
);
GRANT SELECT ON role_keys TO hris_app;

INSERT INTO roles (id, scope, name, is_system, first_held_at, created_at, updated_at)
SELECT id, 'group', name, is_system, first_held_at, created_at, updated_at FROM group_roles;
INSERT INTO role_keys (role_id, key, created_at) SELECT role_id, key, created_at FROM group_role_keys;

DROP INDEX account_group_roles_role_id_idx;
ALTER TABLE account_group_roles DROP CONSTRAINT account_group_roles_role_id_fk;
ALTER TABLE account_group_roles
    ADD COLUMN scope TEXT NOT NULL DEFAULT 'group' CONSTRAINT account_group_roles_scope_ck CHECK (scope = 'group');
ALTER TABLE account_group_roles
    ADD CONSTRAINT account_group_roles_role_id_scope_fk FOREIGN KEY (role_id, scope) REFERENCES roles (id, scope);
CREATE INDEX account_group_roles_role_id_scope_idx ON account_group_roles (role_id, scope);
REVOKE INSERT, DELETE ON account_group_roles FROM hris_app;
REVOKE UPDATE (role_id, updated_at) ON account_group_roles FROM hris_app;

DROP TABLE group_role_keys;
DROP TABLE group_roles;
DROP FUNCTION group_role_keys_protect_system();
DROP FUNCTION group_roles_protect_system();
DROP TABLE company_role_keys;
DROP TABLE account_company_roles;
DROP TABLE company_roles;

CREATE TABLE account_company_roles (
    company_id UUID NOT NULL CONSTRAINT account_company_roles_company_id_fk REFERENCES companies (id),
    account_id UUID NOT NULL CONSTRAINT account_company_roles_account_id_fk REFERENCES accounts (id),
    role_id    UUID NOT NULL,
    scope      TEXT NOT NULL DEFAULT 'company' CONSTRAINT account_company_roles_scope_ck CHECK (scope = 'company'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT account_company_roles_pk PRIMARY KEY (company_id, account_id),
    CONSTRAINT account_company_roles_role_id_scope_fk FOREIGN KEY (role_id, scope) REFERENCES roles (id, scope)
);
CREATE INDEX account_company_roles_account_id_idx ON account_company_roles (account_id);
CREATE INDEX account_company_roles_role_id_scope_idx ON account_company_roles (role_id, scope);
ALTER TABLE account_company_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_company_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY account_company_roles_company ON account_company_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_company_roles_self ON account_company_roles FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
GRANT SELECT, INSERT, UPDATE, DELETE ON account_company_roles TO hris_app;

-- +goose StatementBegin
CREATE FUNCTION roles_protect_system() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP = 'UPDATE'
        AND OLD.first_held_at IS NULL AND NEW.first_held_at IS NOT NULL
        AND to_jsonb(NEW) - '{first_held_at,updated_at}'::text[] = to_jsonb(OLD) - '{first_held_at,updated_at}'::text[]
    THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'the system role cannot be changed or deleted'
        USING ERRCODE = 'restrict_violation', CONSTRAINT = 'roles_system_protected';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER roles_system_protected BEFORE UPDATE OR DELETE ON roles
    FOR EACH ROW WHEN (OLD.is_system) EXECUTE FUNCTION roles_protect_system();

-- +goose StatementBegin
CREATE FUNCTION role_keys_protect_system() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM roles WHERE id = NEW.role_id AND is_system) THEN
        RAISE EXCEPTION 'the system role holds no keys'
            USING ERRCODE = 'restrict_violation', CONSTRAINT = 'role_keys_system_protected';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER role_keys_system_protected BEFORE INSERT OR UPDATE ON role_keys
    FOR EACH ROW EXECUTE FUNCTION role_keys_protect_system();
