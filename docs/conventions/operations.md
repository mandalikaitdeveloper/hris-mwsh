# Operations

**State on 2026-12-30: no server exists. The deployment target is an open decision**
(`AGENTS.md` → Open decisions). ADR 0026 owns the release branches. This file holds the rules that apply to each target. A value marked **open** needs the
owner before the first real user signs in. Do not fill it in silently.

## Secrets

- A secret comes from the environment only, and the process refuses to start without a required one (S04).
- Each environment has its own secrets. Development values never work on a server.
- A repo file, a log, a ticket, a screenshot, and a command argument never hold a secret. `.env.example` holds names and
  harmless examples.
- Each secret has a written way to change it before its first use: who, which processes restart, and how old values end.
- Encryption keys are stored apart from the database and its backups.

## Database

| Point | Rule |
|---|---|
| Roles | The API and the worker log in as `hris_app`. Migrations run as the owner role. The process stops at start when its role bypasses the policies or owns a table (ADR 0009) |
| Text order | Create the database with `--template=template0 --locale-provider=builtin --builtin-locale=C.UTF-8`. The order of the operating system can change with an upgrade and break text indexes. A name that a user sorts gets `COLLATE "id-x-icu"` in its column |
| Logs of PostgreSQL | `log_error_verbosity = terse`: otherwise a refused insert prints the whole row, with name and salary, in its `DETAIL` line. `log_parameter_max_length = 0`: parameters are personal data |
| Slow queries | `log_min_duration_statement = 500ms` and the extension `pg_stat_statements`. Read the ten slowest once a month, and after each release |
| Growing tables | Vacuum settings in the migration of the table (D21). An alert when a table has not been vacuumed for a day of heavy writing |
| Connections | The pools of all processes, the River workers, and one listener per API process stay below 80% of `max_connections`, also while the old and the new release run together (`backend-database` → `references/performance.md` → Pool) |
| Several API processes | A process keeps no state that another one needs. A limit in memory protects one process; a shared limit lives in Redis |

Redis holds counters and short signals only (ADR 0003). An empty Redis is a valid state after a restart.

## Migrations with a running release

1. The deploy runs `cmd/migrate` first, once, as its own step with the owner role. The API and the worker never migrate and do not
   know that role. A lock lets a second
   `migrate` wait. When it fails, the deploy stops, and the old release goes on. The running release must work with the new schema
   (D15).
2. A removal takes two releases: stop the use, then remove the column.
3. The new API and worker start. `/health/ready` is green before the old ones stop.
4. The web apps follow the API, because the contract is additive (H06).
5. A rollback starts the old release on the new schema. Never revert a migration on a database with real data.

Two clients stay old for longer: an installed PWA until its user accepts the new version, and later a native app. So the
API supports the contract of the release before it, and `/me/*` stays additive after the first native release (ADR 0005).

The order holds from the first deployment. Before it, the development database may be reset (`docs/product-context.md`).

## Shutdown

- The API turns `/health/ready` red, serves for `API_DRAIN` until the proxy has noticed, ends the open streams (C06), and finishes
  running requests within its limit.
- The worker stops fetching jobs and finishes the running ones. A job that is cut runs again, so it is idempotent (J03).
- The supervisor waits longer than that limit before it kills a process.

## Web apps

| Point | Rule |
|---|---|
| Variables | `.env.example` of each app names them. `APP_NAME` and the folder `APP_ICON_DIR` (`icon-192.png`, `icon-512.png`, `icon-maskable-512.png`, `icon-apple-180.png`) carry the brand of the deployment. `HR_APP_URL` and `EMPLOYEE_APP_URL` must be the public addresses: the change between the apps uses them (ADR 0023). `APP_ENV` other than `production` shows a badge |
| Origin | Each app has its own host name. HTTPS always: the `__Host-` cookie and the service worker need it |
| Time limits | browser > web server > API request (30 s) > statement (10 s) > wait for a connection (3 s). The inner limit ends first, so the outer layer gets a clear answer (C09) |
| Client address | The API trusts it only together with the secret of the web server (S15, ADR 0010) |
| Body size | The proxy, the web app, and the API have limits that agree. The API decides |
| Streams | The proxy does not buffer `text/event-stream`, and its idle timeout is above 15 seconds (`live-updates`) |
| Overload | The API answers 503 `unavailable` when its pool is full. The proxy and the web server repeat a read once and never a write (C08) |
| Static files | Hashed build files are cached for long. The HTML, the service worker file, and the manifest are always checked again |
| Release id | A build of a web app sets `BUILD_ID` to the commit of the release. All processes of one release have the same value. Without it, the build takes the clock, and two builds of one commit look like two releases |
| Files of the last release | A deploy adds the new hashed files and keeps those of the previous release until the next deploy. An open tab still asks for them. Only then may the older ones go |
| Private answers | `Cache-Control: no-store`. No shared cache stores them |

## Logs

- One line per request with the route pattern, status, time, request id, Account id, and Company id. No name, email, identity
  number, token, or
  body (S03).
- The proxy logs the path of a request without its query. A query can hold the position of a person's device or a search text (S03).
- Logs leave the server to a store that the server can only append to.
- **Open:** how long request logs and audit rows are kept (`privacy.md` → Retention).

## Alerts

The tool is ADR 0018 (proposed). **Alert on what users feel**: clock-in fails or is slow, sign-in fails, a job result is missing.
High CPU is a graph, not an alert.

For each main task, the owner sets a target ("99.5% of clock-ins in a month answer without an error within 2 seconds" is an
example, not a decision). With few requests, one
error is a large share. So an alert also needs a minimum count, as below.

An alert goes to a person, through a channel outside the server that it watches. It says what broke, since when, and
where to look. It holds no personal data. The numbers are proposed defaults; the deploy plan confirms them.

| Signal | Alert when |
|---|---|
| API or worker down | `/health/ready` fails for 2 minutes, seen from outside |
| Errors | 5xx above 2% of the requests for 5 minutes, with at least 20 errors |
| Slow | the p95 of a main operation above its target for 15 minutes |
| Jobs | a job is discarded after its last try, or the oldest waiting job is older than 10 minutes |
| Sign-in attack | locked Accounts or 429 answers far above a normal day |
| Space, connections | disk above 80%, or no free connection for 1 minute |
| Backup | no good backup in the last 26 hours |

Remove or fix an alert that nobody acts on.

## Backup and restore

| Point | Rule |
|---|---|
| What | the database, the object storage when it exists, and the encryption keys, each in its own safe place |
| How | a base backup each night and the WAL files all day (point-in-time recovery), so a wrong `DELETE` at 10:00 can go back to 09:59. Encrypted, in another location than the server. A logical dump needs its own role with `BYPASSRLS`: `FORCE` binds the owner too, and `pg_dump` then stops with an error |
| Proof | a restore into an empty server on a schedule: to a chosen minute: it starts, the migrations match, the row counts are plausible, an encrypted value opens with the stored key, and the API answers. Record the date, duration, and result. No record means no backup |
| Deletions | a restore brings deleted people back. Each deletion for privacy writes its id and time to a list that lives with the backups. Run the list again before anybody signs in |
| **Open** | how much data may be lost, how fast the system must be back, and how long a backup is kept |

## Before the first real user

- [ ] The owner decided the deployment target, the start of a `hotfix` (ADR 0026), and each value marked open here.
- [ ] The deploy carries the licence notices of the libraries and of their data, for example `LICENSE_DATA` of `tzf-dist` (ADR 0029).
- [ ] A restore was tested.
- [ ] Each alert reached a person once.
- [ ] `docs/conventions/privacy.md` → "Before the first real employee" is done.
