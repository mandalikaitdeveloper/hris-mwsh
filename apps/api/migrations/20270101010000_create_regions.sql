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

-- Regencies, districts, and villages: fixed reference data without a company_id. Delete strategy: never by the
-- application, which may only read; only a migration changes them. The rows come from regions.tsv (SOURCE.md).
CREATE TABLE regencies (
    code          TEXT PRIMARY KEY CONSTRAINT regencies_code_ck CHECK (code ~ '^[0-9]{2}\.[0-9]{2}$'),
    province_code TEXT NOT NULL CONSTRAINT regencies_province_code_fk REFERENCES provinces (code),
    name          TEXT NOT NULL CONSTRAINT regencies_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT regencies_province_code_ck CHECK (starts_with(code, province_code || '.'))
);
CREATE INDEX regencies_province_code_idx ON regencies (province_code);
GRANT SELECT ON regencies TO hris_app;

-- search holds the words of the own name and of the names above it (location BR19).
CREATE TABLE districts (
    code         TEXT PRIMARY KEY CONSTRAINT districts_code_ck CHECK (code ~ '^[0-9]{2}\.[0-9]{2}\.[0-9]{2}$'),
    regency_code TEXT NOT NULL CONSTRAINT districts_regency_code_fk REFERENCES regencies (code),
    name         TEXT NOT NULL CONSTRAINT districts_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    search       TSVECTOR NOT NULL,
    CONSTRAINT districts_regency_code_ck CHECK (starts_with(code, regency_code || '.'))
);
CREATE INDEX districts_regency_code_idx ON districts (regency_code);
GRANT SELECT ON districts TO hris_app;

-- search holds the postal code too. The unique pair is the target of the key of a Location.
CREATE TABLE villages (
    code          TEXT PRIMARY KEY
                      CONSTRAINT villages_code_ck CHECK (code ~ '^[0-9]{2}\.[0-9]{2}\.[0-9]{2}\.[0-9]{4}$'),
    district_code TEXT NOT NULL CONSTRAINT villages_district_code_fk REFERENCES districts (code),
    name          TEXT NOT NULL CONSTRAINT villages_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    postal_code   TEXT NOT NULL CONSTRAINT villages_postal_code_ck CHECK (postal_code ~ '^[0-9]{5}$'),
    search        TSVECTOR NOT NULL,
    CONSTRAINT villages_district_code_ck CHECK (starts_with(code, district_code || '.')),
    CONSTRAINT villages_district_code_code_uq UNIQUE (district_code, code)
);
GRANT SELECT ON villages TO hris_app;

-- +goose Down
DROP TABLE villages;
DROP TABLE districts;
DROP TABLE regencies;
DROP TABLE provinces;
