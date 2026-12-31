# Security Review: sign-in screens

Date: 2026-12-31 · Gates: `backend-security-review` (T1 to T3) and `frontend-security-review` (T4 to T14) · Author: `claude:opus-5.6` (coordinator; the code is
from `claude:sonnet`)
Scope: `c2e79be..9874e8c`: `apps/hr-web`, `apps/employee-web`, `packages/`, and the changes of `apps/api`
Status: PASS after the fix below

Entry points reviewed: 33 server functions and server routes (30 public with a true reason, 3 behind a guard: the two handoff keys and the new recovery codes behind
`sessionOnly`, the last context behind `operation`), `cmd/seed`, and two changed session answers of the API.

## Findings

| ID | Severity | Location | Rule | Finding and consequence | Disposition |
|---|---|---|---|---|---|
| W1 | medium | server entry of both web apps | S06, API4 | The web server read a body of any size before the validator. Four POSTs of 60 MB without a session took the process from 48 to 301 MB, so a script could stop the app | accepted, fixed in `442cfa3`: 64 KB, 413 |
| W2 | medium | tab channel of `hr-web` | FD10, AB16 | Two names of one channel hid a new sign-in from the open tabs of the earlier person. Found by the coordinator at the merge | accepted, fixed in `bdd6e52` with a test over a real channel |
| W3 | medium | brief of T10 | AB16 | The change to the HR app would have kept an older HR session, so the new person would land in it | accepted, fixed before the commit `919d4d7` |
| W4 | low | `public/` of both apps | FS08 | A static file (offline page, service worker, icon) has no CSP header | rejected: these files hold no script of a page, no data, and no control that a frame could abuse; the proxy adds the common headers (`docs/conventions/operations.md`) |

Accepted by design: the authenticator secret and the recovery codes reach the browser, because the person must read them. They live in the state of one page.

### Coverage (owasp.md)

- Idempotency: not found: the approved exception of the module holds (README → SOP decisions). The pages post once, and a lost answer has its own text.
- Race conditions: not found: no check-then-act in the web servers; the API holds the locks. The state of ADR 0023 works once.
- N+1: not found: no list; each server function makes at most two calls of the API.
- OWASP-A07: found: W2, W3
- API4: found: W1
- Checked, not found: OWASP-A01 to OWASP-A06, A08 to A10, API1 to API3, API5, API6, API8, API9
- API7, API10: n/a: no address of a request is ever fetched

### Checked with the running servers (production builds)

A cross-site POST and a POST without origin headers: 403. A path that leaves the icon folder: 404. Every page and answer of the server code has `no-store` and
`frame-ancestors 'none'`. `/switch/receive` with a foreign state never reaches the API. `redirect` to another site opens the own start page (UAT). `verify-greps` and `verify-bundle`: no
hit, no server variable, no source map. `bun audit`: no vulnerability in 538 packages.

### Changes of the API

`employee_app_open` and `account_id` tell the caller about the own Account only (S05). `cmd/seed` refuses a host that is not local, a foreign database name, and a database with data that it did
not make; it checks the parsed connection, `PGHOST` included. A recovery code has 74 bits.
