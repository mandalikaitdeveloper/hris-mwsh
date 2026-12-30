# Dev Flow Setup Design

Status: Approved by the owner, 2026-12-30.

## Intent

HRIS starts from zero. Before any application code, the repo needs one development flow that every
coding agent follows. This work delivers documents, skills, and check scripts only.

## Goals

- One lifecycle authority with tiers, user stops, a plan gate, review by another model family, and UAT.
- Architecture rules for a Go backend and a TanStack Start BFF frontend.
- One design system that owns the layout, sidebar, top bar, tables, and forms.
- A product context for HRIS.

## Non-goals

- No application code, migrations, dependencies of the apps, CI deploy, or push to a remote.
- No module backlog. The owner names the modules later.

## Anti-goals

- A document that names another repository, or that states a rule for another stack.
- A document that says something is built when it is only planned.
- Invented HR business rules.

## Approaches

| Approach | Trade-off | Result |
|---|---|---|
| `net/http` + Huma, `pgx` + `sqlc`, `goose`, River | Code-first contract, typed SQL, jobs in the data transaction; smaller community than Gin | Chosen |
| Gin or Echo + GORM | Popular; weaker contract and less visible SQL | Rejected |

| Web shape | Trade-off | Result |
|---|---|---|
| Two apps: `hr-web`, and `employee-web` as a PWA | Isolation, own release pace, a path to native; double auth and deploy | Chosen (owner, revised the same day) |
| One app, two layouts (HR, employee) | One sign-in and deploy; blocks the path to native | Rejected |

## Decisions of the owner

1. Backend in Go. Frontend in TanStack Start.
2. One Group (Grup) holds several Companies (Perusahaan). Operational modules work strictly inside one
   Company. The Group mode holds setup work only.
3. Two web apps: HR management, and an employee app that is PWA first with attendance first. Native Android comes
   after the PWA succeeds, then iOS.
4. The `superpowers` plugin helps with this setup only. After the setup it is off in this repo.
5. Plans and module docs replace a root CHANGELOG and TODO.
6. No decision, code, or document of an earlier HRIS is used.
7. The product is not released. A schema change may reset the development data.

## Architecture

- Modular monolith by feature: handler → service → repository. SQL only in repositories.
- Contract, one way: Go DTO → OpenAPI → generated TypeScript → web server functions.
- The browser never calls the API and never holds a token.
- Company data has a query filter and PostgreSQL row level security.

## Delivery order

1. Core documents. 2. Skills and prompts. 3. Check scripts, then the plugin switch.

## Left to the builder

File split, rule wording, and library versions. Check versions against current sources before writing them.
