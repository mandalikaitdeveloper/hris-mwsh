# 0005 One web app with two areas

Status: Accepted 2026-12-30 (owner). Not built yet.

## Context

HR staff manage employees. Employees use their own data. HR staff are employees too, so one person often
needs both.

## Decision

- One app, `apps/web`, with one origin, one session cookie, and one sign-in.
- Two areas with their own layout: the **HR area** and the **employee area**.
- The API has two matching route groups. `/hr/*` needs a permission key on each operation. `/me/*` serves
  only the caller's own rows and needs a session.
- Shared components live in `apps/web/src/components/`. No `packages/ui` exists, because one app uses them.

```mermaid
flowchart LR
  B[Browser] -->|cookie, same origin| W["apps/web :3201"]
  W -->|"Bearer, /hr/* and /me/*"| A["apps/api :3200"]
  A --> P[(PostgreSQL)]
  A --> R[(Redis)]
```

## Consequences

- A bug in the employee area runs on the same origin as the HR area. The API check is the control, never
  the layout (S01, FS01).
- One deploy releases both areas.

## Revisit when

- The HR area must run on a private network, or a native mobile app needs the API directly.
