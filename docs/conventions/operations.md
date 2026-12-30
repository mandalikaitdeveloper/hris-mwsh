# Operations

**State on 2026-12-30: no server exists. The deployment target and the release branch model are open decisions**
(`AGENTS.md` → Open decisions). This file holds the rules that apply to each target. A value marked **open** needs the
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
| Slow queries | `log_min_duration_statement` on and `log_parameter_max_length = 0`: the parameters are personal data |
| Connections | The pools of all processes, the River workers, and one listener per API process stay below 80% of `max_connections` |
| Several API processes | A process keeps no state that another one needs. A limit in memory protects one process; a shared limit lives in Redis |

Redis holds counters and short signals only (ADR 0003). An empty Redis is a valid state after a restart.

## Migrations with a running release

1. The migration runs first, as its own step. The running release must work with the new schema (D15).
2. A removal takes two releases: stop the use, then remove the column.
3. The new API and worker start. `/health/ready` is green before the old ones stop.
4. The web apps follow the API, because the contract is additive (H06).
5. A rollback starts the old release on the new schema. Never revert a migration on a database with real data.

Two clients stay old for longer: an installed PWA until its user accepts the new version, and later a native app. So the
API supports the contract of the release before it, and `/me/*` stays additive after the first native release (ADR 0005).

The order holds from the first deployment. Before it, the development database may be reset (`docs/product-context.md`).

## Shutdown

- The API stops accepting requests, ends the open streams (C06), and finishes running requests within its limit.
- The worker stops fetching jobs and finishes the running ones. A job that is cut runs again, so it is idempotent (J03).
- The supervisor waits longer than that limit before it kills a process.

## Web apps

| Point | Rule |
|---|---|
| Origin | Each app has its own host name. HTTPS always: the `__Host-` cookie and the service worker need it |
| Client address | The API trusts it only together with the secret of the web server (S15, ADR 0010) |
| Body size | The proxy, the web app, and the API have limits that agree. The API decides |
| Streams | The proxy does not buffer `text/event-stream`, and its idle timeout is above 15 seconds (`live-updates`) |
| Static files | Hashed build files are cached for long. The HTML, the service worker file, and the manifest are always checked again |
| Private answers | `Cache-Control: no-store`. No shared cache stores them |

## Logs

- One line per request with the route pattern, status, time, and request id. No name, email, identity number, token, or
  body (S03).
- Logs leave the server to a store that the server can only append to.
- **Open:** how long request logs and audit rows are kept (`privacy.md` → Retention).

## Alerts

An alert goes to a person, through a channel outside the server that it watches. It says what broke, since when, and
where to look. It holds no personal data. The numbers are proposed defaults; the deploy plan confirms them.

| Signal | Alert when |
|---|---|
| API or worker down | `/health/ready` fails for 2 minutes, seen from outside |
| Errors | 5xx above 2% of the requests for 5 minutes, with at least 20 errors |
| Jobs | a job is discarded after its last try, or the oldest waiting job is older than 10 minutes |
| Sign-in attack | locked Accounts or 429 answers far above a normal day |
| Space, connections | disk above 80%, or no free connection for 1 minute |
| Backup | no good backup in the last 26 hours |

Remove or fix an alert that nobody acts on.

## Backup and restore

| Point | Rule |
|---|---|
| What | the database, the object storage when it exists, and the encryption keys, each in its own safe place |
| How | encrypted, in another location than the server |
| Proof | a restore into an empty server on a schedule: it starts, the migrations match, the row counts are plausible. Record the date, duration, and result. No record means no backup |
| Deletions | a restore brings deleted people back. Each deletion for privacy writes its id and time to a list that lives with the backups. Run the list again before anybody signs in |
| **Open** | how much data may be lost, how fast the system must be back, and how long a backup is kept |

## Before the first real user

- [ ] The owner decided the deployment target, the release branches, and each value marked open here.
- [ ] A restore was tested.
- [ ] Each alert reached a person once.
- [ ] `docs/conventions/privacy.md` → "Before the first real employee" is done.
