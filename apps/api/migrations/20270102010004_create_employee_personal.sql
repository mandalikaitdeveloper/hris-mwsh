-- +goose Up
-- The personal data of an Employee. Delete strategy of each table: hard, by the job of the erasure, 10 years after the
-- last day (BR31).

-- Each value but the citizenship may be missing: the list marks the person then (BR32).
CREATE TABLE employee_personal (
    company_id       UUID NOT NULL,
    employee_id      UUID NOT NULL,
    citizenship      TEXT NOT NULL CONSTRAINT employee_personal_citizenship_ck CHECK (citizenship IN ('citizen', 'foreigner')),
    sex              TEXT CONSTRAINT employee_personal_sex_ck CHECK (sex IN ('male', 'female')),
    birth_place      TEXT CONSTRAINT employee_personal_birth_place_ck CHECK (char_length(birth_place) BETWEEN 1 AND 100),
    birth_date       DATE,
    address          TEXT CONSTRAINT employee_personal_address_ck CHECK (char_length(address) BETWEEN 1 AND 500),
    marital_status   TEXT CONSTRAINT employee_personal_marital_status_ck
                         CHECK (marital_status IN ('single', 'married', 'divorced', 'widowed')),
    religion         TEXT CONSTRAINT employee_personal_religion_ck
                         CHECK (religion IN ('islam', 'protestant', 'catholic', 'hindu', 'buddhist', 'confucian')),
    contact_name     TEXT CONSTRAINT employee_personal_contact_name_ck CHECK (char_length(contact_name) BETWEEN 1 AND 200),
    contact_relation TEXT CONSTRAINT employee_personal_contact_relation_ck
                         CHECK (char_length(contact_relation) BETWEEN 1 AND 50),
    contact_phone    TEXT CONSTRAINT employee_personal_contact_phone_ck CHECK (contact_phone ~ '^[1-9][0-9]{7,14}$'),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_personal_pk PRIMARY KEY (company_id, employee_id),
    CONSTRAINT employee_personal_contact_ck CHECK (num_nonnulls(contact_name, contact_relation, contact_phone) IN (0, 3)),
    CONSTRAINT employee_personal_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
ALTER TABLE employee_personal ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_personal FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_personal_company ON employee_personal
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON employee_personal TO hris_app;
GRANT UPDATE (citizenship, sex, birth_place, birth_date, address, marital_status, religion, contact_name, contact_relation,
    contact_phone, updated_at) ON employee_personal TO hris_app;

-- One status per tax year, so the one of another year stays (BR30).
CREATE TABLE employee_ptkp (
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    year        INTEGER NOT NULL CONSTRAINT employee_ptkp_year_ck CHECK (year BETWEEN 2000 AND 2100),
    status      TEXT NOT NULL CONSTRAINT employee_ptkp_status_ck
                    CHECK (status IN ('TK/0', 'TK/1', 'TK/2', 'TK/3', 'K/0', 'K/1', 'K/2', 'K/3')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_ptkp_pk PRIMARY KEY (company_id, employee_id, year),
    CONSTRAINT employee_ptkp_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
ALTER TABLE employee_ptkp ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_ptkp FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_ptkp_company ON employee_ptkp
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON employee_ptkp TO hris_app;
GRANT UPDATE (status, updated_at) ON employee_ptkp TO hris_app;

-- sealed_number opens only in its own row (ADR 0016). digest finds an equal number of the same Company and kind without
-- opening one.
CREATE TABLE employee_identities (
    company_id    UUID NOT NULL,
    employee_id   UUID NOT NULL,
    kind          TEXT NOT NULL CONSTRAINT employee_identities_kind_ck CHECK (kind IN ('nik', 'passport', 'npwp')),
    sealed_number BYTEA NOT NULL CONSTRAINT employee_identities_sealed_number_ck
                      CHECK (octet_length(sealed_number) BETWEEN 1 AND 200),
    digest        BYTEA NOT NULL CONSTRAINT employee_identities_digest_ck CHECK (octet_length(digest) = 32),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_identities_pk PRIMARY KEY (company_id, employee_id, kind),
    CONSTRAINT employee_identities_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
-- BR5. An NPWP may repeat: a married couple can share one.
CREATE UNIQUE INDEX employee_identities_digest_uq ON employee_identities (company_id, kind, digest)
    WHERE kind IN ('nik', 'passport');
ALTER TABLE employee_identities ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_identities FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_identities_company ON employee_identities
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON employee_identities TO hris_app;
GRANT UPDATE (sealed_number, digest, updated_at) ON employee_identities TO hris_app;

-- +goose Down
DROP TABLE employee_identities;
DROP TABLE employee_ptkp;
DROP TABLE employee_personal;
