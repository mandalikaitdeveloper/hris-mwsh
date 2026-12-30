---
name: backend-auth
description: 'Backend sessions and scope: opaque tokens, audience hr or employee, sign-in, revoke, passwords, Authenticator, actor, Company context, own-row scope (IDOR), 401/403/404 tests. Use when you touch sessions, credentials, or scope. For permission keys use rbac.'
---

# Sessions, Actor, and Scope

Rules: S01, S05, S09, S15, S20, S25, T02. Decision: ADR 0010. Code: `references/implementation.md`. Route groups and the actor:
`../backend-dev-flow/references/platform-request.md`. Permission keys: `rbac`.

**State on 2026-12-30:** planned. **Open decisions** (`AGENTS.md` → Open decisions): session lifetime and idle time per audience,
MFA, and how
an Account gets its keys per Company and for the Group mode. Ask before you build a part that depends on one. Do not invent a role
table.

## How a request is authorized

```mermaid
sequenceDiagram
  participant W as hr-web, employee-web, later a native app
  participant G as route group (platform/actor)
  participant A as Authenticator (module auth)
  participant H as handler → service
  W->>G: Authorization: Bearer <token>, X-Company-Id (only /hr)
  G->>A: token, wanted audience, claimed Company
  A->>A: hash → session with this audience, live → Account active → Company allowed → keys
  A-->>G: Actor, or 401, or 404
  G->>G: declared key held? else 403
  G->>H: actor in ctx
  H->>H: Require again; service filters by a.CompanyID or a.Self()
```

The API loads everything on each request. So a revoke, a suspension, or a changed right applies at the next request. Nothing is cached.

## The two audiences

| | `hr` | `employee` |
|---|---|---|
| Opens | `/hr/*` | `/me/*` |
| Client | `hr-web` | `employee-web`; later native Android and iOS, without a BFF |
| Company | claimed with `X-Company-Id`, checked on each request | the Company of the Employee; the header is ignored |
| Person | the Account | the Employee of the session (`a.Self()`) |
| Rights | permission keys | own rows only |

- One Account can have a session of each audience at the same time. They are two rows, and each one can be revoked alone.
- A token of one audience is 401 on the other group, in both directions, also when the Account has every right.
- The sign-in operation of each audience sets it on the server. The client never sends it as a field.
- An Account without an active Employee gets no `employee` session.
- `/me/*` is client-neutral: no cookie, no web header, no order of calls that only one client knows (H06).

## Scope in the service

- `/hr/*`: every query has `company_id = a.CompanyID`. A foreign id is 404.
- `/hr/group/*`: `a.CompanyID` is empty. The body names the Companies, and the service checks each one.
- `/me/*`: `a.Self()` gives the person. A record with an id has `AND employee_id = @self`. A colleague's record is 404.
- Never answer 403 for "exists, but not yours". That confirms the id.

## Auth tests

`testkit` gives `app.HR(company, keys...)` and `app.Employee(company, employee)`.

- [ ] No token, a wrong token, an ended session → 401.
- [ ] The token of the other audience → 401, for `/hr/*` and for `/me/*`.
- [ ] Without the key → 403, also with a wrong body (the key comes first).
- [ ] With exactly the needed key → success. An actor with all keys proves nothing.
- [ ] A Company that the Account may not use → 404. Without the header → 422.
- [ ] `/me/*` with an `X-Company-Id` of another Company → still the own row.
- [ ] A normal read moves `idle_ends_at`; a read with `X-Background-Read: true` does not; nothing moves `expires_at` (S31, ADR 0019).
- [ ] After a revoke, a suspension, or a password change → 401 at the next request.
- [ ] Unknown Account and wrong password: the same status, code, and text.

## Common mistakes

| Mistake | Result | Fix |
|---|---|---|
| A handler reads `X-Company-Id` | The claim becomes a fact | `act.CompanyID` |
| `/me/{employeeId}/…` | Anyone reads a colleague | No person in the path |
| Session found first, audience compared in some handlers | One forgotten handler opens HR data | The audience is in the query of the session, and the group compares again |
| 403 for a foreign record | The id is confirmed | `ErrNotFound` |
| Token in a log, an error, or the audit entry | A log reader can sign in | Log the session id |
| Keys stored in the token or in Redis | A revoke works late | Read them on each request |
| Slow hash for tokens, or a fast hash for passwords | Slow requests, or guessed passwords | SHA-256 for tokens, Argon2id for passwords |
