# Security Review: API foundation and sign-in

Date: 2026-12-31 · Gate: `backend-security-review` · Author: `claude:opus-5.6` (coordinator; the code is from `claude:sonnet`)
Scope: `024794e..3263022`, everything under `apps/api`
Status: PASS after the fixes below

Operations reviewed: 29 in `apps/api/openapi.json` (9 public, 7 of the own Account in the HR app, 4 of a Company, 5 of the Group, 4
`/me/*`), the health probes, `cmd/bootstrap`, and the job `auth.cleanup`.

## Findings

| ID | Severity | Location | Rule | Finding and consequence | Disposition |
|---|---|---|---|---|---|
| S1 | medium | `service_second_factor.go`, `service_device.go` | A09, S02 | New recovery codes and the removal of a device answered 500 when the request named a Company: the audit policy refused the entry. Nothing leaked, but a person could not remove a lost device while a Company was open | accepted, fixed in `09de985`; a table test covers every change of the own-account group and fails for a new operation without a row |
| S2 | low | the same two operations | D14 | The session in use was not checked again under the lock. A session that HR ended while the call waited could still remove a device, or get new codes with a right code | accepted, fixed test-first in `3263022` |
| S3 | low | `service_handoff.go` | S15, S22 | A live session can make handoff keys without a limit of its own | rejected: each call needs a live session and writes one small row; the key lives 1 minute, works once, and the job deletes it after a day |

Accepted by design, so no finding:

- A holder of `account_setup:access` can issue a link for an Account with rights in a Company, and so could enter the employee app as that person.
  The owner approved it (flow.md → Rights of a target). The HR app still needs the second factor, each step is in the audit log, and a holder of the
  system role is out of reach.
- After a reset of the second factor, a password of 8 to 14 characters stays valid. The employee app accepts it with and without the factor.
- The first holder of the system role has one activation link. BR30 covers the recovery and blocks the first release.

### Coverage (owasp.md)

- Idempotency: not found: checked each POST; the module has an approved exception, and links, codes, challenges, and keys work once by a conditional
  update. Repeat and parallel tests exist (AB3, AB9, one code used 10 times, 10 password changes).
- Race conditions: not found: checked the lock order (role row, Account, the rest), the limits (`Reserve` before the check), and the two closes of AB12.
  S2 was the one gap.
- N+1: not found: no list loads a row per item; the `Authenticator` has a test of its number of statements.
- Checked, not found: OWASP-A01 to OWASP-A09, API1 to API6, API8, API9
- OWASP-A10: found: S1
- API7, API10: n/a: the API calls no other system

### Checked with a running program

The real `cmd/api` on `hris_core_dev`: 401 without a session on `/hr/session` and `/me/session`; 404 for `/openapi.json`, `/docs`, `/schemas/*`, and
`/debug/pprof/`; the same 401 body for both sign-ins with an unknown name; 422 for the added field `is_system`; 413 for a body of 2 MB; 204 for a
sign-out without a token. The log held the network of the client, never the typed name. SIGTERM ended it with exit 0.

`govulncheck ./...`: no vulnerabilities found.

### Abuse-case walk

| Operation | 1 tamper | 2 repeat | 3 access | 4 foreign id | 5 amount | 6 posted | 7 file/CSV |
|---|---|---|---|---|---|---|---|
| sign-ins, code, setup | ok, strict body | ok, used once (D12) | public, limits of BR18, one answer | n/a | n/a | n/a | n/a |
| handoff keys | ok, target from the audience | ok, one session of 10 calls | ok, 403 without the other app | ok, bound to the session | n/a | n/a | n/a |
| redeem | ok | ok, one of 20 | public, limit of 20, one 404 | n/a | n/a | n/a | n/a |
| link, void, end sessions, factor reset | ok, purpose from the server | ok, a new link voids the old one | ok, 401, 403, own Account 403 | ok, 404 | n/a | n/a | n/a |
| own password, other sessions, devices, codes | ok | ok | ok, session only | ok, 404 | n/a | n/a | n/a |
