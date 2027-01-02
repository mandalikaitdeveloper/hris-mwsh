# Source of regions.tsv

`regions.tsv` holds the code, the name, and the postal code of each regency, district, and village. Each line has three
fields with a tab between them. A regency and a district have no postal code. A name has no space around it.

| Data | Source | Notice |
|---|---|---|
| Codes and names (`db/wilayah.sql`) | <https://github.com/cahyadsn/wilayah> | `LICENSE-wilayah` |
| Postal codes (`db/wilayah_kodepos.sql`) | <https://github.com/cahyadsn/wilayah_kodepos> | `LICENSE-kodepos` |

Both files name Kepmendagri 300.2.2-2138 of 2025. Read on 2027-01-02.

Never edit the file by hand. A new release of the list is a new migration with its own file.
