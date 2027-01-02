-- +goose Up

-- Fixed reference data without a company_id: every Company reads the same provinces. Delete strategy: never by the
-- application, which may only read; a new province is a new migration (location BR7). The codes and names follow
-- Kepmendagri 300.2.2-2138 of 2025, the zones Keppres 41/1987; a newer province has the zone of its origin.
CREATE TABLE provinces (
    code      TEXT PRIMARY KEY CONSTRAINT provinces_code_ck CHECK (code ~ '^[0-9]{2}$'),
    name      TEXT NOT NULL CONSTRAINT provinces_name_ck CHECK (char_length(name) BETWEEN 1 AND 100)
                  CONSTRAINT provinces_name_uq UNIQUE,
    time_zone TEXT NOT NULL CONSTRAINT provinces_time_zone_ck
                  CHECK (time_zone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura'))
);
INSERT INTO provinces (code, name, time_zone) VALUES
    ('11', 'Aceh', 'Asia/Jakarta'),
    ('12', 'Sumatera Utara', 'Asia/Jakarta'),
    ('13', 'Sumatera Barat', 'Asia/Jakarta'),
    ('14', 'Riau', 'Asia/Jakarta'),
    ('15', 'Jambi', 'Asia/Jakarta'),
    ('16', 'Sumatera Selatan', 'Asia/Jakarta'),
    ('17', 'Bengkulu', 'Asia/Jakarta'),
    ('18', 'Lampung', 'Asia/Jakarta'),
    ('19', 'Kepulauan Bangka Belitung', 'Asia/Jakarta'),
    ('21', 'Kepulauan Riau', 'Asia/Jakarta'),
    ('31', 'DKI Jakarta', 'Asia/Jakarta'),
    ('32', 'Jawa Barat', 'Asia/Jakarta'),
    ('33', 'Jawa Tengah', 'Asia/Jakarta'),
    ('34', 'DI Yogyakarta', 'Asia/Jakarta'),
    ('35', 'Jawa Timur', 'Asia/Jakarta'),
    ('36', 'Banten', 'Asia/Jakarta'),
    ('51', 'Bali', 'Asia/Makassar'),
    ('52', 'Nusa Tenggara Barat', 'Asia/Makassar'),
    ('53', 'Nusa Tenggara Timur', 'Asia/Makassar'),
    ('61', 'Kalimantan Barat', 'Asia/Jakarta'),
    ('62', 'Kalimantan Tengah', 'Asia/Jakarta'),
    ('63', 'Kalimantan Selatan', 'Asia/Makassar'),
    ('64', 'Kalimantan Timur', 'Asia/Makassar'),
    ('65', 'Kalimantan Utara', 'Asia/Makassar'),
    ('71', 'Sulawesi Utara', 'Asia/Makassar'),
    ('72', 'Sulawesi Tengah', 'Asia/Makassar'),
    ('73', 'Sulawesi Selatan', 'Asia/Makassar'),
    ('74', 'Sulawesi Tenggara', 'Asia/Makassar'),
    ('75', 'Gorontalo', 'Asia/Makassar'),
    ('76', 'Sulawesi Barat', 'Asia/Makassar'),
    ('81', 'Maluku', 'Asia/Jayapura'),
    ('82', 'Maluku Utara', 'Asia/Jayapura'),
    ('91', 'Papua', 'Asia/Jayapura'),
    ('92', 'Papua Barat', 'Asia/Jayapura'),
    ('93', 'Papua Selatan', 'Asia/Jayapura'),
    ('94', 'Papua Tengah', 'Asia/Jayapura'),
    ('95', 'Papua Pegunungan', 'Asia/Jayapura'),
    ('96', 'Papua Barat Daya', 'Asia/Jayapura');
GRANT SELECT ON provinces TO hris_app;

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
    province_code TEXT NOT NULL CONSTRAINT locations_province_code_fk REFERENCES provinces (code),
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
    CONSTRAINT locations_point_ck CHECK (num_nonnulls(latitude, longitude, radius_m) IN (0, 3)),
    CONSTRAINT locations_company_id_id_uq UNIQUE (company_id, id)
);
CREATE UNIQUE INDEX locations_company_id_code_uq ON locations (company_id, upper(code));
CREATE UNIQUE INDEX locations_company_id_name_uq ON locations (company_id, lower(name));
CREATE INDEX locations_company_id_name_id_idx ON locations (company_id, name, id);
CREATE INDEX locations_province_code_idx ON locations (province_code);
ALTER TABLE locations ENABLE ROW LEVEL SECURITY;
ALTER TABLE locations FORCE ROW LEVEL SECURITY;
CREATE POLICY locations_company ON locations
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON locations TO hris_app;
GRANT UPDATE (code, name, kind, address, province_code, phone, latitude, longitude, radius_m, time_zone, status,
    version, updated_at) ON locations TO hris_app;

-- +goose Down
DROP TABLE locations;
DROP TABLE provinces;
