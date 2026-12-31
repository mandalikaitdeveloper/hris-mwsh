# 0005 Client apps

Status: Accepted 2026-12-30 (owner). Built 2026-12-31.

## Context

HR staff manage employees on a desktop. Employees use the product on a phone, first of all for attendance. The
owner wants to prove the employee app as a PWA, then move it to native Android, and after that to iOS.

## Decision

| App | For | API group | Dev port |
|---|---|---|---|
| `apps/hr-web` | HR management | `/hr/*` | 3201 |
| `apps/employee-web` | Employees; attendance comes first | `/me/*` | 3202 |

- Both are TanStack Start apps and BFFs, each with its own origin, cookie, session, navigation, and deploy.
- `apps/employee-web` is mobile first and PWA first: installable, with a service worker.
- Order of the employee client: PWA, then native Android, then native iOS. A step starts when the owner says that
  the earlier one succeeded.
- A native app calls `/me/*` directly with its own session token. So `/me/*` is client-neutral, and no
  business rule lives in a BFF.
- Shared code lives in packages: `packages/ui` (components, tokens), `packages/web-core` (BFF logic that knows no
  app identity), and `packages/api-client` (generated types).
- Direction: apps → `ui` → `web-core` → `api-client`. An app never imports another app.

```mermaid
flowchart LR
  HB[HR browser] -->|cookie| HW["apps/hr-web :3201"] -->|"/hr/*"| A["apps/api :3200"]
  EB[Employee phone, PWA] -->|cookie| EW["apps/employee-web :3202"] -->|"/me/*"| A
  N["Native Android, then iOS (later)"] -.->|"/me/*"| A
  A --> P[(PostgreSQL)]
  A --> R[(Redis)]
```

**PWA limits.** The service worker stores static build files and an offline page only. It never stores an
authenticated answer or personal data. The server time decides; the client time, location, and photo are claims.

Open decisions: offline clock-in, location check, photo or biometrics, device binding, push notifications, and the
native technology (`AGENTS.md` → Open decisions).

## Consequences

- An HR person who is also an employee signs in to each app with the same Account.
- A bug in the employee app does not run on the origin of the HR app.
- After the first native release, old clients stay in use. A change of `/me/*` must then be additive (H06).
- A change in a shared package runs the checks of both apps.

## Revisit when

- The owner starts the native app: decide its technology, its session storage, and the future of the PWA.
