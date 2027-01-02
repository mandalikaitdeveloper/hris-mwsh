# 0029 Map, address search, and the check of a point

Status: Proposed 2027-01-02 (named 0028 in the reviews before this number moved). The owner chose open-source services, public ones during the development. The start bundle of the location module
decides the rest.

## Context

HR puts the point of a workplace on a map, and the system keeps that point for years. Google allows coordinates to be kept for 30 days only. The
sources are in `docs/modules/location/README.md` → Codebase findings.

## Decision

| Part | Choice | Who calls it |
|---|---|---|
| Map in the page | MapLibre GL JS, loaded only on the page of a Location (FA16) | – |
| Map tiles | OpenFreeMap | the browser |
| Address search | Nominatim of OpenStreetMap, only after a button | `apps/api` |
| Check that a point is in Indonesia | `tzf` in the process of the API | – |

- **Settings.** `hr-web`: `MAP_STYLE_URL`. `apps/api`: `GEOCODER_URL` and `GEOCODER_USER_AGENT`. Each is optional. Without them, the map or the search
  is off and the form still works. So an own server replaces a public one without new code.
- **User agent.** The policy of Nominatim asks for a name of the application. The owner fills the setting. The code holds no name, person, or email.
- **Outbound address (S21).** The API reads `GEOCODER_URL` once at its start and refuses to start with a wrong one. It must be an `https` address, or an
  `http` address of this machine, as for the file storage. Its host is the whole allowlist: no request, search text, or answer can name another one.
  The client resolves that host, refuses a private, loopback, link-local, or unspecified address, and connects to the checked address. Only an
  address of this machine in the setting itself may be loopback. It follows no redirect.
- **Outbound call.** The client stops after 5 seconds and reads at most 256 KB. It decodes typed fields and checks each coordinate (C04, S23). It sends
  the search text, never the person or the Company. The text is not logged (S03).
- **Limit.** One counter in Redis lets one search per second pass for the whole application. A second one answers 429 and is not queued.
- **Cache.** Each API process keeps at most 200 answers for 24 hours in memory. Redis keeps its role of counters only.
  All Companies share it, so a fast answer can show that somebody searched the same text. This is accepted: the answer is public map data.
- **Content policy of `hr-web`.** `connect-src` gets the origin of the style, `img-src` gets `blob:`, and `worker-src` is `'self'`. Without
  `MAP_STYLE_URL` the policy stays as it is today. The browser sends no referrer. This load of tiles is the second exception to FA02, beside ADR 0024:
  one file of the feature holds it.
- **Point.** `tzf` finds the zone of a point. A point outside the closed list of ADR 0014 is refused. The found zone is not stored: the zone of a
  Location comes from its province, and HR can correct it (ADR 0014).
- **Position of the device (owner, 2027-01-02).** `hr-web` sends `Permissions-Policy: geolocation=(self)`; `employee-web` keeps it closed. The page reads the position
  once after a press, never in the background. The API asks Nominatim for the address of that point (`reverse`), through the same client, limit, and cache.
  This is the workplace that an HR person sets up. The position of an employee for attendance stays an open decision.
- **Credit.** Each map and each result list shows "© OpenStreetMap".

## Consequences

- The tile service and its network provider see the IP address of an HR person. No employee uses this page.
  They also get the origin of `hr-web` and the numbers of the tiles, which show the area around the workplace on the screen. No name and no account of a person goes there.
- After a press of "Lokasi Saat Ini", the location service of the browser can receive data of the network around the device. Nominatim receives the point, without the person.
  The map then shows that place, so the tile service receives the tile numbers of the area around the device together with the IP address.
- The map worker takes its policy from its own file, not from the page. So that file has its own header, and the map asks only the host of the style.
- `tzf` adds about 13 MiB of memory to the API. Its data is under the ODbL, so the licence notice stays with the program.
  The notices of the region data are inside the binary. Those of the Go libraries come with the first deploy (`docs/conventions/operations.md`).
- A public service can stop without notice. Then HR types the coordinates.

## Before the first deploy

The owner decides: own servers for tiles and search, or the public ones. An own search server needs the data of Indonesia, 1.6 GB as a raw file, and
its own PostgreSQL with PostGIS. On another machine of a private network, its address needs a change of the
rule above. An own map needs one tile file in the file storage.

## Revisit when

- `employee-web` shows a map, or HR needs a search while typing. Both need an own server first.
