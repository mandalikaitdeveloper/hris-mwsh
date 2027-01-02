---
name: frontend-dev-flow
description: 'Entry point for ALL frontend work in apps/hr-web, apps/employee-web, packages/ui, and packages/web-core (TanStack Start BFF, React 19). Picks the path, routes each layer to its skill, holds the rule catalog. Use first for any page, form, table, PWA, test, or UI bug.'
---

# Frontend: Entry Point

**Team mode position:** `FE` (`docs/team.md` → Position boundary).

Each web app is a TanStack Start app that works as a **BFF (backend for frontend)**. Only its server code calls the Go API.
The browser talks to its own origin and holds an httpOnly cookie, never a token (ADR 0001, 0005, 0007).

```
Browser ──(HTML, server functions, same origin, cookie)──► TanStack Start server ──(Bearer)──► Go API
```

| App | For | API group | Guard of a server function | Active context |
|---|---|---|---|---|
| `apps/hr-web` | HR management, desktop first in use | `/hr/*` | `operation("GET /hr/divisions")` | in the URL: `/c/$companyId/...` or `/group/...` |
| `apps/employee-web` | employees, PWA, phone first | `/me/*` | `sessionOnly` | none: the session fixes the Company |

**State on 2027-01-01:** both apps have their frame and the feature `session`; `employee-web` also has `access`, and `hr-web` has `company`, `organization`, and `account`. A form
follows `apps/hr-web/src/features/company/components/company-add-sheet.tsx`: the submit button of the example is older than DS-O04. A list
follows `apps/hr-web/src/features/company/components/company-list.tsx`: the table of the example is older than ADR 0028. They win over the example. The folder `templates/example` is a complete small app in the
agreed layout: guards, session, errors, one list, one form, one status change, and tests. It passed the build, the type
check, its tests, and a Chromium run. Copy from the nearest feature of the app. When none shows the layer yet, copy from
the example. When a skill text and the example differ, the example is right: fix the text.

## 1. Choose the path

**Fast path**: a small, reversible change inside one feature (label, column, style, an optional field that is already in the
contract). It has none of these triggers: contract change, new route, new server function, new permission or auth change, new
form or mutation, service worker change, cross-feature behavior, destructive action, unclear business rule, or a bug with an
unknown root cause. Write the plan mini, make the change, adjust its test, and run `frontend-verify`.

**Standard or Full path**: everything else (`docs/ai-development-flow.md` §2). Continue below.

## 2. Preflight

1. Read `docs/product-context.md` for domain work and `docs/DESIGN.md` for UI work. Run
   `bun docs/lessons/lessons.mjs find frontend <words>` and read each hit.
2. Name the app. A screen for HR and a screen for employees are two features in two apps.
3. Read the closest feature in `src/features/` and its routes. Copy its patterns.
4. Read the API operations that you call in the committed `openapi.json`. When one is missing, stop: the API change comes
   first (`backend-dev-flow`).
5. Read `references/rules.md` once per session. Other skills cite its rule IDs.
6. Run `feature-context-load`, or read `docs/modules/<module>/` and the plan.
7. A new list screen needs a loading mode in `ui.md`. When it is not there, ask the user exactly: "Mode daftar untuk
   <screen>? 1 = paginasi (default), 2 = infinite scroll, 3 = infinite scroll + virtualisasi". Record the answer.
8. State the plan in a few lines, each with a verify step.

## 3. Layer → skill map

| Step | Layer | Skill |
|---|---|---|
| A | Contract types, `<feature>.server.ts`, server function, server route, error mapping | `frontend-api-client` |
| B | Route: URL state, loader, query options, invalidation | `frontend-route` |
| C | Form schema, React Hook Form, server errors, mutation | `frontend-forms` |
| D | Floorplan, placement, UI text (copy table first) | `frontend-design` |
| D | Components, table, sheets, dialogs, tokens | `frontend-ui` |
| E | Session cookie, sign-in, sign-out, layout guard | `frontend-auth` |
| E | Permission checks, choices from another module | `rbac` |
| E | Second tab, stale form banner, polling, SSE | `live-updates` |
| E | Manifest, service worker, update, offline page | `references/pwa.md` |
| F | Tests, written with or before each logic layer | `frontend-testing` |
| gate | Security review | `frontend-security-review` |
| gate | Code review against `references/rules.md` | `frontend-code-review` |
| done | Quality gate, required before you say "done" | `frontend-verify` |

Typical orders: new screen A → B → C → D → E → F → gates. New filter: B → D → F. Bug: F first.

Before each task, write `Invoking <skill> for <T#> <layer>.` Mode and gates: flow §5 and §7.

## 4. Where a value lives

| Value | Owner |
|---|---|
| Server data | TanStack Query, through a server function |
| Active context (`hr-web`), filter, sort, tab, page | URL |
| Search text that can hold a name or an identity number | `useState`, sent by a POST server function (FS11) |
| Form values and errors | React Hook Form |
| UI state of one component | `useState` |
| UI state across components (sidebar) | a React context |

One value has one owner. Do not copy it into a second one.

## 5. Use the example

```bash
mkdir -p /tmp/fe-example && cp -R .agents/skills/frontend-dev-flow/templates/example/. /tmp/fe-example/
cd /tmp/fe-example && bun install && cd apps/hr-web
bunx vite build && bunx tsc --noEmit && bunx --bun vitest run
```

The build comes first: it writes the route tree that the type check needs. Never install or build inside `.agents/`. In the
example the test files end with `.vitest.ts`, so the script tests of the repo skip them. In an app they end with `.test.ts`.

## References

| File | Read when |
|---|---|
| `references/rules.md` | Once per session, and before a review |
| `references/architecture.md` | First frontend task of a session, a new app or package file, or when someone proposes another data layer |
| `references/react.md` | You write a component, an effect, or a context |
| `references/anti-patterns.md` | Before you bring a habit from another React setup |
| `references/performance.md` | A new route, list, package, font, or image; a slow page |
| `references/reliability.md` | Failures, retries, a lost answer, a release while tabs are open, error boundaries |
| `references/pwa.md` | Any work on the manifest, service worker, offline page, or update of `employee-web` |
| `templates/example/`, `templates/pwa/` | You write a layer for the first time in an app |
