-- +goose Up

-- Delete strategy: hard. No company_id: a role belongs to the Group.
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
-- No UPDATE of is_system or first_held_at. updated_at is here only because SELECT ... FOR UPDATE needs one column.
GRANT SELECT ON roles TO hris_app;
GRANT UPDATE (updated_at) ON roles TO hris_app;

-- Delete strategy: hard. No company_id: the keys of a Group record.
CREATE TABLE role_keys (
    role_id    UUID NOT NULL CONSTRAINT role_keys_role_id_fk REFERENCES roles (id),
    key        TEXT NOT NULL CONSTRAINT role_keys_key_ck CHECK (char_length(key) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT role_keys_pk PRIMARY KEY (role_id, key)
);
GRANT SELECT ON role_keys TO hris_app;

-- Delete strategy: hard. The audit log keeps the change. scope is a constant that backs the foreign key.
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
-- ADR 0022: the same pair of policies as account_employees.
CREATE POLICY account_company_roles_company ON account_company_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_company_roles_self ON account_company_roles FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
GRANT SELECT, INSERT, UPDATE, DELETE ON account_company_roles TO hris_app;

-- Delete strategy: hard. The audit log keeps the change. No company_id: a Group right.
CREATE TABLE account_group_roles (
    account_id UUID NOT NULL CONSTRAINT account_group_roles_account_id_fk REFERENCES accounts (id),
    role_id    UUID NOT NULL,
    scope      TEXT NOT NULL DEFAULT 'group' CONSTRAINT account_group_roles_scope_ck CHECK (scope = 'group'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT account_group_roles_pk PRIMARY KEY (account_id),
    CONSTRAINT account_group_roles_role_id_scope_fk FOREIGN KEY (role_id, scope) REFERENCES roles (id, scope)
);
CREATE INDEX account_group_roles_role_id_scope_idx ON account_group_roles (role_id, scope);
GRANT SELECT ON account_group_roles TO hris_app;

-- The system role takes every key from the registry, so nobody may change, delete, or give keys to its row (BR26).
-- first_held_at goes from null to a time once: cmd/bootstrap reads it to run only once (BR29). updated_at may move
-- with that change and not alone.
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

-- The one row of the system role (BR26). The id is made here, the only place that has no uuid.NewV7().
INSERT INTO roles (id, scope, name, is_system) VALUES (uuidv7(), 'group', 'Administrator Sistem', true);

-- +goose Down
DROP TABLE account_group_roles;
DROP TABLE account_company_roles;
DROP TABLE role_keys;
DROP TABLE roles;
DROP FUNCTION role_keys_protect_system();
DROP FUNCTION roles_protect_system();
