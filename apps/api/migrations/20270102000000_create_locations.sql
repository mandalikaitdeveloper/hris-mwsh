-- +goose Up

-- Delete strategy: hard, only an unused row (location BR10, BR11); else inactive. Each later table points at
-- (company_id, id) with ON DELETE RESTRICT. The audit log keeps the change.
CREATE TABLE locations (
    id            UUID PRIMARY KEY,
    company_id    UUID NOT NULL CONSTRAINT locations_company_id_fk REFERENCES companies (id),
    code          TEXT NOT NULL CONSTRAINT locations_code_ck CHECK (char_length(code) BETWEEN 1 AND 20),
    name          TEXT NOT NULL CONSTRAINT locations_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    kind          TEXT NOT NULL CONSTRAINT locations_kind_ck
                      CHECK (kind IN ('office', 'store', 'warehouse', 'factory', 'other')),
    address       TEXT NOT NULL CONSTRAINT locations_address_ck CHECK (char_length(address) BETWEEN 1 AND 500),
    district_code TEXT NOT NULL CONSTRAINT locations_district_code_fk REFERENCES districts (code),
    village_code  TEXT,
    postal_code   TEXT CONSTRAINT locations_postal_code_ck CHECK (postal_code ~ '^[0-9]{5}$'),
    phone         TEXT CONSTRAINT locations_phone_ck CHECK (char_length(phone) BETWEEN 1 AND 30),
    latitude      DOUBLE PRECISION CONSTRAINT locations_latitude_ck CHECK (latitude BETWEEN -90 AND 90),
    longitude     DOUBLE PRECISION CONSTRAINT locations_longitude_ck CHECK (longitude BETWEEN -180 AND 180),
    radius_m      INTEGER CONSTRAINT locations_radius_m_ck CHECK (radius_m BETWEEN 50 AND 1000),
    time_zone     TEXT NOT NULL CONSTRAINT locations_time_zone_ck
                      CHECK (time_zone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura')),
    status        TEXT NOT NULL DEFAULT 'active' CONSTRAINT locations_status_ck CHECK (status IN ('active', 'inactive')),
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- A village belongs to the district of the Location; without a village the key does not check (location BR17).
    CONSTRAINT locations_district_code_village_code_fk FOREIGN KEY (district_code, village_code)
        REFERENCES villages (district_code, code),
    CONSTRAINT locations_point_ck CHECK (num_nonnulls(latitude, longitude, radius_m) IN (0, 3)),
    CONSTRAINT locations_company_id_id_uq UNIQUE (company_id, id)
);
CREATE UNIQUE INDEX locations_company_id_code_uq ON locations (company_id, upper(code));
CREATE UNIQUE INDEX locations_company_id_name_uq ON locations (company_id, lower(name));
CREATE INDEX locations_company_id_name_id_idx ON locations (company_id, name, id);
CREATE INDEX locations_district_code_village_code_idx ON locations (district_code, village_code);
ALTER TABLE locations ENABLE ROW LEVEL SECURITY;
ALTER TABLE locations FORCE ROW LEVEL SECURITY;
CREATE POLICY locations_company ON locations
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON locations TO hris_app;
GRANT UPDATE (code, name, kind, address, district_code, village_code, postal_code, phone, latitude, longitude,
    radius_m, time_zone, status, version, updated_at) ON locations TO hris_app;

-- +goose Down
DROP TABLE locations;
