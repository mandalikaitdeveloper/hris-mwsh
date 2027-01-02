# Location

Status: implemented
Plans: [2027-01-02-work-location](../../plans/2027-01-02-work-location.md)
Design: [ui.md](ui.md), [api.md](api.md), [data.md](data.md), [flow.md](flow.md), [ADR 0029](../../architecture/0029-map-and-address-search.md)
Apps: hr-web · Modes in hr-web: company, and group (one place prepares the Locations of every Company)

## Purpose

A master of the places where Employees work. The employee record and attendance use it later.

## Problem and impact

- **Problem:** an Employee works at a fixed place, but the system knows no place. The employee record cannot name one, and no
  rule about a day has a time zone (ADR 0014).
- **Who has it:** HR management of the Group and of each Company.
- **Outcome:** each Company has its list of work locations before the first Employee is entered.
- **Success signal:** an admin enters the Locations of two Companies in the HR app, also while the map service is down. Each
  active Location has a code, an address, and a time zone.
- **Non-goals (proposed):** attendance, the check of the position of a phone, schedules, holidays, minimum wages, and the
  assignment of an Employee to a Location. The last one belongs to the employee module, which has no operations yet.
- **Affected:** the employee module (later), attendance (later), ADR 0014, the setup steps of the Group mode.

## Codebase findings

- Not found: a table, an operation, or a screen for a work location; `platform/localtime` (named by D18, not built).
- Exists: `companies` has one free-text `address` and no time zone (`docs/modules/company/data.md`).
- Exists: `employees` has no location, and `hris_app` may only read it
  (`apps/api/migrations/20261231040000_create_companies_employees.sql`).
- Exists: both web apps refuse the position of the device with `Permissions-Policy: geolocation=()`
  (`apps/hr-web/src/start.ts:35`, `apps/employee-web/src/start.ts:31`). The content policy also allows no outside map.
- Reuse: the pair of a Company key and a `_setup` key, as in `company` and `organization`
  (`apps/api/internal/platform/permission/registry.go`); `db.InCompany` and the policy of ADR 0009.
- Constraint: ADR 0014 proposes one time zone per work location. The owner has not decided it.
- Constraint: an assignment with a date needs rows with `valid_from` and `valid_to` (D19).
- Practice: a written work agreement names the place of work, "tempat pekerjaan" (UU 27/2026 Pasal 77 ayat (1),
  <https://jdih.kemnaker.go.id/peraturan/baca_digital/3126>, read 2027-01-02). The JDIH lists UU 13/2003 as revoked by this law
  (<https://jdih.kemnaker.go.id/peraturan/detail/3126/undang-undang-nomor-27-tahun-2026>). The closing articles were not
  readable. [Likely]
- Practice: the manpower report applies to each branch or independent part of a company (UU 7/1981 Pasal 4 ayat (2),
  <https://id.wikisource.org/wiki/Undang-Undang_Republik_Indonesia_Nomor_7_Tahun_1981>, read 2027-01-02; a transcription). Not
  checked: whether UU 27/2026 changes it. [Likely]
- Not found: an article that names the place of work as the base of the regional minimum wage. Payroll checks it again.
- Practice: Odoo 18 gives a work location a Company, a name, an active flag, a required address, and a type: home, office, or other
  (<https://sources.debian.org/src/odoo/18.0.0%2Bdfsg-2/addons/hr/models/hr_work_location.py>, search extract, 2027-01-02).
- Practice: in SAP SuccessFactors the location holds the address and by default the time zone of the Employee
  (<https://learning.sap.com/courses/sap-successfactors-employee-central-core-administration/introducing-foundation-objects>,
  search extract, 2027-01-02).
- Practice: Mekari Talenta keeps the branch of an Employee apart from the attendance locations. One Employee can have up to 30
  attendance locations. The radius is 50 to 1000 m, 80 m by default. Outside it, a superior approves
  (<https://help-center.talenta.co/hc/en-us/articles/56260970474777>,
  <https://help-center.talenta.co/hc/en-us/articles/9288650157465>, search extracts, 2027-01-02; the pages refused a direct read).
  [Likely]
- Practice: Android asks for a radius of at least 100 to 150 m for good results
  (<https://developer.android.com/develop/sensors-and-location/location/geofencing>, read 2027-01-02). It is written for
  background geofences, so it is a hint for one clock-in, not a limit.
- Practice: Google lets a customer keep the coordinates of a place for at most 30 days in a row, and only a `place_id` forever. Its
  results must not go on a map of somebody else
  (<https://developers.google.com/maps/documentation/places/web-service/policies>,
  <https://cloud.google.com/maps-platform/terms/maps-service-terms>, read 2027-01-02). The terms do not say whether a pin that HR
  moves by hand falls under it.
- Practice: Mapbox lets a customer keep a result forever with `permanent=true`, for 5 USD per 1 000 requests, without a free tier.
  Each keystroke of a search counts as one request. Map loads are free up to 50 000 per month
  (<https://docs.mapbox.com/api/search/geocoding/>, <https://www.mapbox.com/pricing>, read 2027-01-02). The page also names a
  Commercial Application License for some business software; not checked for this product.
- Practice: the public OpenStreetMap search forbids autocomplete and allows at most 1 request per second. Its map tiles have no
  guarantee (<https://operations.osmfoundation.org/policies/nominatim/>, <https://operations.osmfoundation.org/policies/tiles/>,
  read 2027-01-02).
- Practice: that public search does allow a search that a user starts, with a moderate number of users, at most 1 request per second
  for the whole application, an identifying User-Agent, and a way to switch it off. It advises a proxy with a cache (same policy page).
- Practice: results of OpenStreetMap may be stored forever beside own data, without share-alike, with a credit to OpenStreetMap
  (<https://osmfoundation.org/wiki/Licence/Community_Guidelines/Geocoding_-_Guideline>, read 2027-01-02).
- Practice: OpenFreeMap gives map tiles free, also for commercial use, without a key, a limit, or cookies. It has no SLA and can stop
  without notice. It can run on an own server (<https://openfreemap.org/>, <https://openfreemap.org/tos/>,
  <https://openfreemap.org/privacy/>, read 2027-01-02).
- Practice: one PMTiles file on S3-compatible storage can hold an own map, cut to one region
  (<https://docs.protomaps.com/pmtiles/cloud-storage>, <https://docs.protomaps.com/pmtiles/cli>, read 2027-01-02). The size for
  Indonesia was not found.
- Practice: MapLibre GL JS 6 draws such a map. It needs `worker-src 'self'` and `img-src data: blob: 'self'` in the content policy
  (<https://maplibre.org/maplibre-gl-js/docs/>, read 2027-01-02).
- Recommendation for the map: MapLibre with OpenFreeMap tiles. The API sends the search to Nominatim, behind a button, with a cache and
  one shared limit of 1 request per second. Both addresses are settings, so an own server can replace them without a new screen.
- Practice: the Go library `tzf` finds the zone of a coordinate without a network. Its default borders are right to about 111 m. It
  keeps about 13 MiB of memory; the code is MIT, the data ODbL (<https://github.com/ringsaturn/tzf>, read 2027-01-02).
- Practice: Keppres 41/1987 sets the three zones of Indonesia (<https://www.bmkg.go.id/tanda-waktu>, search extract, 2027-01-02).
- Practice: Workday sets the time zone on the location, with a default that a person can change for one location, and the worker follows the
  primary location (search extract, 2027-01-02). [Likely]
- Practice: the decree gives a zone to whole provinces, so a province is enough to find the zone. No border data is needed.
- Practice: the codes and names of the 38 provinces follow Kepmendagri 300.2.2-2138 of 2025
  (<https://github.com/cahyadsn/wilayah>, `db/wilayah.sql`, MIT, read 2027-01-02; a transcription). [Likely]
- Practice: the same source has 514 regencies and cities, 7 285 districts, and 83 762 villages. Its sister list
  (<https://github.com/cahyadsn/wilayah_kodepos>, MIT, read 2027-01-02) has a postal code for each village. Own count of both files: every code matches.
- Practice: 10 632 postal codes exist. Half of them cover 6 or more villages, 125 cover more than one regency, and none covers two provinces. Other lists
  sometimes name another code, for example for Sosromenduran. So a postal code narrows the choice, and HR can correct it.
- Practice: a search result of OpenStreetMap is no source for the region. "Jalan Malioboro" came back with the district Depok, which is wrong.
- Measured: the four tables with their search need 36 MB. A search takes 1 to 3 ms. A test database takes 0.1 s more.
- Recommendation: HR finds the region in one search box, and the server takes the zone from its province. HR can correct the zone. `geozone` only refuses a point
  outside Indonesia. So the zone needs neither a point nor a map provider.

## Weak points of the request

1. "Location" can mean three things: the home place of an Employee, the area where a clock-in is valid, and a branch in a report.
   One master can serve all three, but the link to the Employee differs.
2. "An Employee works only at the fixed place" fails for a person who covers another place, travels, or works in the field.
3. A place without an Employee proves little. The assignment waits for the employee module.
4. A radius check is weak evidence: the phone sends a claim, which a person can fake (`docs/conventions/privacy.md` section 5).

5. An automatic zone from the point fails without a point. The required district solves it (BR7).
6. A zone that HR corrects can be wrong. The form shows when it differs from the province, and the audit log names the changed field.

## Actors and permissions

| Actor | App | Mode | Can | Permission key | Row scope (S05) | Status |
|---|---|---|---|---|---|---|
| Group admin | hr-web | group: one place prepares the Locations of every Company | Read; add, change, deactivate, activate; delete | `location_setup:read`, `:write`, `:delete` | each Company | implemented |
| Group admin | hr-web | group: one file prepares several Companies | Import | `location_setup:import` | each active Company | planned (`docs/plans/2027-01-02-location-import.md`) |
| Company admin | hr-web | company | Import | `location:import` | the active Company | planned (`docs/plans/2027-01-02-location-import.md`) |
| Company admin | hr-web | company | The same for the own Company | `location:read`, `:write`, `:delete` | the active Company | implemented |

## Personal data

| Kind | Purpose | Permission | Retention | Receiver |
|---|---|---|---|---|
| Position of the device of an HR person, only after "Lokasi Saat Ini" (BR29) | put the point of a workplace where the person stands | write | not stored; a saved point is the one of the workplace | the location service of the browser; Nominatim gets the coordinates without the person (BR30); OpenFreeMap gets the IP address and the tile numbers around the point |

The address, the phone number, and the point are of a workplace, not of a person. The help text of the phone asks for no private number. The browser of an HR person loads map images from
OpenFreeMap, so that service and its network provider receive the IP address, the origin of the app, and the
area of the map on the screen. The search goes through the API, so Nominatim receives only the
text and the address of the server.

## Business rules

"Source" is the user unless the row says ASSUMPTION; those rows are in Clarifications.

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | A Location belongs to one Company. A place that two Companies use is entered in each | service, DB constraint | implemented |
| BR2 | A Location has a code of 1 to 20 characters, unique in its Company, without a difference of capitals | DB constraint | implemented |
| BR3 | A Location has a name and an address. The name is unique in its Company, without a difference of capitals (ASSUMPTION) | service, DB constraint | implemented |
| BR4 | A Location has one kind: Kantor, Outlet, Gudang, Pabrik, or Lainnya. The kind changes no rule | DB constraint | implemented |
| BR5 | A point (latitude and longitude) is optional. Both values exist, or none | DB constraint | implemented |
| BR6 | With a point, the Location has a radius. HR chooses a whole number from 50 to 1000 m; the form starts with 100 m. Without a point there is no radius | service, DB constraint | implemented |
| BR7 | A Location has a district (kecamatan). Its regency and province follow from it. Without a chosen zone, the server takes the zone of the province | service, DB constraint | implemented |
| BR8 | HR can correct the zone to WIB, WITA, or WIT. The point never changes the zone | service, DB constraint | implemented |
| BR9 | A point outside the three zones of Indonesia is refused (ASSUMPTION) | service | implemented |
| BR10 | An inactive Location cannot be chosen for new work. Its data stays, and it can become active again | service | implemented |
| BR11 | Only a Location that nothing uses can be deleted, with an own right | DB constraint, service | implemented |
| BR12 | The address search starts only from the button "Cari" or the Enter key in its box, never while a person types. A result sets the point; HR can move the pin | hr-web | implemented |
| BR13 | A failure of the map or the search never blocks a save | hr-web, service | implemented |
| BR14 | The credit of OpenStreetMap is visible on each map and beside the search results | hr-web | implemented |
| BR15 | The setup step "Lokasi" of the Group is done when each active Company has at least one active Location | service | implemented |
| BR16 | A phone number of the workplace is optional, 1 to 30 characters | DB constraint | implemented |
| BR17 | A village (kelurahan or desa) is optional and belongs to the district of the Location | service, DB constraint | implemented |
| BR18 | A postal code is optional and has 5 digits. Without a sent one, the server takes the one of the village. HR can correct it | service, DB constraint | implemented |
| BR19 | One search box finds a region by the village, the district, the regency, the province, or the postal code | service, hr-web | implemented |
| BR20 | HR can add and change Locations from a CSV file. The Company mode takes rows of the own Company only. The Group mode takes rows of several Companies | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR21 | Each mode has its own template. Only the one of the Group mode has the column "Kode Perusahaan", and there it is required. A file of the other mode is refused | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR22 | In a file, the postal code and the name of the district are required. Together they name the region. The name of the village is optional | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR23 | A row matches a stored Location by its code. HR chooses to skip or to update the matches | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR24 | An update keeps the stored value of an empty optional cell. With another district, an empty village means none, and an empty zone means the one of the province | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR25 | One wrong row refuses the whole file, in the Group mode for every Company of the file. Nobody can start it: the button is locked and the server refuses too. Each wrong row has a reason. A warning locks nothing | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR26 | A row of an inactive Location is wrong when HR chooses to update (BR10). With "skip" the row changes nothing, so it is right. The same holds for each other reason that comes from a stored Location of the same code | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR27 | A file has at most 1 MB and 500 rows, in both modes | service | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR29 | "Lokasi Saat Ini" reads the position of the device once, only after a press, and sets the point. HR can move the pin. Nothing follows the device | hr-web | implemented |
| BR30 | After BR29, the page offers the address and the region of that position. They fill the form only after a second press, and HR can change them | service, hr-web | implemented |
| BR28 | A preview that nobody starts goes away after 1 day, or at once when the same person uploads another file in the same mode. The rows go away when the run ends. Only a run that failed by BR31 keeps them, for 7 days | service, job | planned (`docs/plans/2027-01-02-location-import.md`) |
| BR31 | The worker checks each row again. When one is wrong now, it writes nothing for that Company, and the run fails with the rows and their reasons | service, job | planned (`docs/plans/2027-01-02-location-import.md`) |

## Acceptance criteria

PT A and PT B are Companies of one Group. Rina is a Group admin. Sari is the admin of PT A.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given a Location of PT B, when Sari opens its id, then 404 | - | HTTP test |
| AC2 | BR2 | Given `JKT-01` in PT A, when Sari adds `jkt-01`, then the code is taken; Rina can add `JKT-01` in PT B | both | HTTP test |
| AC3 | BR3 | Given a form without an address, when Sari saves, then the field says that it is required | company | HTTP test |
| AC4 | BR4 | Given the kind "Kebun", when a request sends it, then 422 | - | HTTP test |
| AC5 | BR5 | Given a latitude without a longitude, when it is sent, then 422 | company | HTTP test |
| AC6 | BR6 | Given a point, when Sari sends a radius of 49 or 1001, then it is refused; 50, 250, and 1000 are saved | company | HTTP test |
| AC7 | BR7 | Given the district Kuta in Bali and no zone, when Sari saves, then the zone is WITA; without a district, or with an unknown one, 422 | company | HTTP test |
| AC8 | BR7 | Given each of the 38 provinces, then its zone is the one of `data.md` → Provinces | - | migration test |
| AC9 | BR8 | Given a district in Bali and the zone WIB, when Sari saves, then WIB is saved, also with a point in Denpasar; the zone `Asia/Pontianak` is 422 | company | HTTP test |
| AC10 | BR9 | Given the point 1.35, 103.82 (Singapore), when Sari saves, then it is refused | company | HTTP test |
| AC11 | BR10 | Given an active Location, when Sari deactivates it, then the list shows it as Nonaktif and a change of its fields is 409; after the activation a change works | company | HTTP test |
| AC12 | BR11 | Given an unused Location, when Sari deletes it with the delete right, then it is gone; without that right 403 | company | HTTP test |
| AC13 | BR12 | Given Sari types an address, when she has not pressed "Cari", then no search request leaves the browser | company | component test |
| AC29 | BR29 | Given the form, when Sari has not pressed "Lokasi Saat Ini", then the browser asks for no position; after the press, the pin stands at the position and the accuracy shows | both | component test, UAT |
| AC30 | BR29, BR13 | Given a refused permission, no position, or a position outside Indonesia, then a text says what to do, and the form still works | both | component test |
| AC31 | BR30 | Given a position in Suryatmajan, when Sari presses "Pakai Alamat Ini", then Alamat, Wilayah, Kode Pos, and Zona Waktu are filled; without the press, they stay as they were | both | HTTP test, component test, UAT |
| AC14 | BR13 | Given the search service is down, when Sari types the address and the point by hand, then the Location is saved | company | service test, UAT |
| AC15 | BR14 | Given a map, then "© OpenStreetMap" is visible | both | UAT |
| AC16 | BR15 | Given PT A with an active Location and PT B with an inactive one only, when Rina opens the start page, then the step "Lokasi" names PT B; after PT B gets an active one, the step is done | group | HTTP test |
| AC17 | BR16 | Given a phone number of 31 characters, when Sari saves, then it is refused; an empty one is saved as none | company | HTTP test |
| AC18 | BR17 | Given the district Gedongtengen, when Sari saves the village Sosromenduran, then it is saved; a village of another district is 422; no village is saved as none | company | HTTP test |
| AC19 | BR18 | Given the village Sosromenduran and no postal code, when Sari saves, then it is 55271; a sent 55166 is saved as it is; `5527` is 422 | company | HTTP test |
| AC20 | BR19 | Given "55271", then Sosromenduran is in the results; given "sukamaju bandung", then each result holds a word that starts with "sukamaju" and one that starts with "bandung"; given "gedongtengen", then the district itself is a result too | company | HTTP test |
| AC21 | BR20, BR25 | Given a file with 10 rows and 2 wrong ones, when Sari uploads it, then the preview counts 8 and 2, "Impor" is locked, a start by a direct request is 409, and nothing is stored. The download has all 10 rows, and the 2 have a reason. After she corrects it and uploads it again, all 10 are stored | company | HTTP test, job test, UAT |
| AC22 | BR21 | Given the template of the Group mode, when Sari uploads it in the Company mode, then it is refused and the text names the right template; the reverse too | both | HTTP test, UAT |
| AC23 | BR20 | Given a file with rows of PT A, PT B, and an unknown code, when Rina uploads it, then nobody can start it, for PT A and PT B too. Without the unknown row, both Companies get their rows | group | HTTP test, job test, UAT |
| AC24 | BR22 | Given 55271 and "Gedong Tengen", then the region is Gedongtengen and the zone WIB; given 55271 and "Kuta", then the row is wrong and the reason names Gedongtengen | both | HTTP test |
| AC25 | BR23, BR24 | Given the stored `JKT-01` with a phone number, when a file holds `jkt-01` with another name and no phone, then "skip" changes nothing, and "update" changes the name and keeps the phone | company | job test, UAT |
| AC26 | BR26 | Given an inactive Location, when a file holds its code, then "update" is locked and names the row; "skip" can start and leaves it as it is | company | HTTP test, job test |
| AC27 | BR27 | Given 501 rows, or 498 stored Locations and 5 new rows, then the file is refused, or 3 rows are wrong and the import is locked | company | HTTP test |
| AC32 | BR31 | Given a preview without a wrong row, when somebody takes the name of row 5 before the job runs, then nothing of the file is stored, and the result names row 5; in the Group mode another Company still gets its rows | both | job test |
| AC28 | BR28 | Given a preview of 25 hours and a run that ended 8 days ago, when the clean-up runs, then the first is gone and the second has counts only | - | job test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Status |
|---|---|---|---|---|---|
| AB1 | Other Company | Sari changes or deletes a Location of PT B by its id | 404 | S09 | implemented |
| AB2 | Race | Two people change one Location at the same version | One is saved, the other is 409 `stale_version` | D12 | implemented |
| AB3 | Search flood | One person sends many searches | The limit of the person answers 429, and the whole application stays at 1 request per second | S15 | implemented |
| AB4 | Search as a proxy | A request tries to send the API to another address through the search text | The address comes from a setting; the text is only a parameter | BR12 | implemented |
| AB5 | Redirect or internal address | The search host answers with a redirect, or its name resolves to an internal address | 503, and no second request or connection | S21 | implemented |
| AB6 | False answer | The search service sends a huge body, or a coordinate outside the range | 503 for the body; the wrong result is left out | S23 | implemented |
| AB12 | False address | The address service names a region that does not exist, or a text with control characters | No region, or no address; only a region of the own data is offered | S23 | implemented |
| AB7 | Other Company | Sari opens the run of PT B by its id, or writes the code of PT B into a file | 404; the column is refused | S09 | planned (`docs/plans/2027-01-02-location-import.md`) |
| AB8 | Unknown Company | A Group file names a Company that is inactive or does not exist | The same reason for both | S09 | planned (`docs/plans/2027-01-02-location-import.md`) |
| AB9 | Double start | Two people start one run, or River runs the job twice | One run, one change per row | J03, D12 | planned (`docs/plans/2027-01-02-location-import.md`) |
| AB10 | Lost right | The starter loses the key before the job runs | The run fails and writes nothing | S01 | planned (`docs/plans/2027-01-02-location-import.md`) |
| AB11 | Hostile file | A zip, an image, a huge line, a formula in a cell | Refused, or stored as text; the download escapes it | S18, S19 | planned (`docs/plans/2027-01-02-location-import.md`) |
| AB13 | Full disk or database | A person with the right sends many files | No part of a file stays on the disk. A new file replaces the unstarted previews of the same person | S15, S19 | planned (`docs/plans/2027-01-02-location-import.md`) |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| D10, FD04 | The list is `infinite`, 50 rows per page; the API stays keyset | user |
| D11 | Hard delete of an unused row, else inactive | user, BR11 |
| D18 | The zone is stored on each Location; its default comes from the province of the district | user; ADR 0014 |
| S11 | No `Idempotency-Key` for adding a Location (2027-01-02) | nothing is sent or posted; the unique code refuses a repeat. Test: parallel adds of one code (T8) |
| S11 | No `Idempotency-Key` for deactivate and activate (user, 2027-01-02) | the status and the version guard the one statement, so a repeat answers 409. Test: 10 parallel calls give one change and one audit entry (T8) |
| S14 | Delete has its own key but no reason; a deactivation needs neither | user accepted it. Only a row that nothing uses can go, as for an unused Division in `organization`. No access, money, or record of a person changes |
| S21 | The address of the search is a checked setting | ADR 0029 |
| S27 | `location_setup:read` and `:write` open the choice of a Company | one key finishes the task |
| H06 | Additive only | `api.md` → Contract changes |
| S18, J02 | An import has its own key and runs in the worker | user; [ADR 0030](../../architecture/0030-csv-imports.md) |
| S11 | No `Idempotency-Key` for the upload and the start | an upload writes no Location; the start is one conditional update. Test: two parallel starts |
| S02 | One audit entry for the start and one for the end of a run, with counts | a file can change 500 rows; the counts show its size |
| DS-F04 | A page, not a sheet | user; the form holds a map |
| FA02 | The browser loads map tiles from another host | ADR 0029 |

## Clarifications

### Session 2027-01-02

- Q: which module comes before the employee module → A: Location, because an Employee works at a fixed place (user)
- Q: who owns a place that two Companies use → A: each Company has its own list; such a place is entered twice (user)
- Q: in how many Locations may an Employee work → A: one main Location, and additional ones (user). The employee module builds it
- Q: is there, or will there be, a workplace outside WIB → A: yes or maybe, so the zone belongs to the Location (user). This answers
  question 1 of ADR 0014; its other questions stay open
- Q: how is the zone chosen → A: automatically from the place, because the form will probably use an external API (user). The
  provider and a correction by hand: see below
- Q: does a Location hold a point and a radius → A: yes, both optional (user). Their use for a clock-in stays an open decision
- Q: may HR change the zone that the point gave → A: no, it follows the point. Without a point, HR chooses it (user)
- Q: who manages the list → A: the Group mode for every Company, and each Company for itself (user)
- Q: has a Location a kind → A: yes, a fixed list (user). The values are a proposal: Kantor, Toko, Gudang, Pabrik, Lainnya
- Q: which map → A: the owner asked for a free and open-source one. Proposal: see Recommendation for the map; question round 3
- Q: which map → A: now the public services, for the development; later probably an own server, because the owner depends on this data
  (user). Before the first deploy the owner decides: own server or public services
- Q: what happens when a Location closes → A: it becomes inactive; an unused one can be deleted with an own right (user)
- Q: which radius → A: 50 to 1000 m, 100 m at first, and HR chooses it freely (user). Reading: freely inside this range
- Q: has a Location a code → A: yes, required and unique in the Company (user)
- Finding: the zone data names `Asia/Pontianak` for West Kalimantan. It has the same clock as `Asia/Jakarta`, so the server stores
  `Asia/Jakarta` and keeps the closed list of ADR 0014. The plan proves it with the installed version
- ASSUMPTION: the address is required and the name is unique (BR3) → a written agreement names the place of work
- ASSUMPTION: a point outside Indonesia is refused (BR9) → ADR 0014 has three zones only
- ASSUMPTION: a deactivation needs no reason and belongs to "Kelola" → it stops no person, unlike a Company
- ASSUMPTION: at most 500 Locations per Company → no source, a proposal
- ASSUMPTION: the Group mode opens one Company at a time → row level security has no bypass (ADR 0025)
- ASSUMPTION: a change of the point or the zone never changes an old record → ADR 0014 stores the zone in each attendance record
- Q: where does the form open → A: on its own page, with the map beside the fields (user)
- Q: is "Lokasi" a step of the Group start → A: yes, the fifth one (user). It adds BR15 and AC16
- Finding: no form chooses a Location yet. So AC11 now proves the status and the refused change. The employee module proves that its choice leaves
  an inactive Location out
- Q: why is the radius no global setting → A: it stays per Location, with 100 m at first (user). This confirms BR6; the sizes of workplaces differ
- Q: does the zone come from the point or from the province → A: from the province, because the point can be unclear or missing. HR can edit the
  zone when it is wrong (user). This replaces the two answers above about the zone, BR7, BR8, and AC7 to AC9. BR9 and AC10 stay
- Q: a phone number of the workplace → A: yes, optional (user). It adds BR16 and AC17
- Q: the UI word of the kind `store` → A: "Outlet" (user). The stored value stays `store`
- Q: how does the list load → A: infinite scroll, in the look of the shared table of `feature/data-table` (user). This replaces `paged`
- Q: only the province, or also the levels below it and the postal code → A: one search box fills all of them (user). The district is required, the
  village is optional (user). The postal code fills itself, and HR can change it (user). It changes BR7 and adds BR17 to BR19, AC18 to AC20
- ASSUMPTION: the postal code is optional, because a district alone has no single one
- ASSUMPTION: the region never comes from a result of the map → the finding above
- ASSUMPTION: the newer provinces have the zone of the province that they came from → the decree of 1987 does not name them
- ASSUMPTION: a list of Locations has no CSV and no print → nobody asked for them
- ASSUMPTION: another region fills the zone and the postal code again, also over a correction → the form shows it before the save
- Q: a CSV import → A: yes, before the merge, with one template per mode (user). It replaces a part of the ASSUMPTION above: the list still has no CSV export
- Q: what happens with a code that exists → A: HR chooses skip or update (user)
- Q: how does a file name the region → A: the district is always required, and the postal code finds it (user)
- Q: direct write or a job → A: a job, as with a queue (user)
- Q: an empty optional cell in an update → A: the stored value stays (user)
- Finding: 11 580 pairs of postal code and district name exist, and each names one district, also without spaces. 15 names of a village occur twice in one
  district with one postal code. Such a row without a clear village is wrong, and HR leaves the village empty or uses the form
- Q: how many rows may a file have → A: 500 in both modes; the owner expects fewer than 100 Locations (user, start bundle)
- Q: how long do the rows stay → A: the periods of BR28 (user, start bundle)
- Q: must the postal code of a file belong to its district → A: yes (user, start bundle): the form accepts another one (BR18), a file has nobody who looks at each row
- Q: what does "Lokasi Saat Ini" fill → A: the point, and a suggested address that HR checks (user, 2027-01-02)
- Q: the form on a desktop → A: cards at the left, one card of the point at the right, the save buttons always visible (user, 2027-01-02)
- Finding: 15 public points in 14 cities, asked at Nominatim: the names gave the district for 13 and nothing for 2. Its postal code often
  differs from the region data, so only names match, and the postal code comes from the own data
- Finding: a computer without GPS can be wrong by hundreds of meters or more. So the accuracy shows, with a warning above 200 m
- Q: a file with a wrong row → A: nothing can start until the file is right (user, later on 2027-01-02). This replaces the first BR25, where the other rows went in
- Q: one wrong row of PT A in a Group file → A: the whole file is locked (user)
- Q: a row that becomes wrong before the job runs → A: the job writes nothing for that Company (user)
- Q: the code of an inactive Location → A: wrong only with "update" (user)
- Finding: the download must hold all rows. A file with the wrong rows only would lose the right ones, because none was stored
- Deferred to the employee module: the main and the additional Locations of an Employee, with dates (D19), and what happens to them
  when their Location becomes inactive

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | Problem and impact; user |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0008 |
| CV3 | Scope and non-goals | Clear | user; non-goals |
| CV4 | Rules and examples | Clear | BR1 to BR31, AC1 to AC32 |
| CV5 | Data, lifecycle, delete strategy | Clear | BR10, BR11 |
| CV6 | States and transitions | Clear | active and inactive, both directions (BR10) |
| CV7 | UX flow and list mode | Clear | The list is `infinite` (user) |
| CV8 | Edge, failure, and abuse cases | Clear | BR13, AB1 to AB6 |
| CV9 | Integrations and background work | Clear | Map and search; their failure: BR13. No job |
| CV10 | Non-functional, privacy, compliance | Clear | Personal data; no legal rule is enforced here |
| CV11 | Impact on modules and the contract | Clear | Problem and impact → Affected |
| CV12 | Terminology | Clear | "Location" (UI "Lokasi"), user; the design adds it to `docs/product-context.md` |
| CV13 | Completion signal | Clear | Acceptance criteria |

## Ready

Ready: 2027-01-02, user — the Definition of Ready holds (`feature-discovery` step 7). The user accepted the ASSUMPTION rows.
The later answers of the same day change BR4, BR7, and BR8, and add BR16 to BR19. The user approves them with the changed plan.
