# Sessions: Implementation

The code is the source: `apps/api/internal/modules/auth/`. This page says where each part is, and which rule a change must keep.

| File | Owns |
|---|---|
| `internal/platform/actor/` | `Actor`, `Audience`, the route groups, the function type `Authenticator` |
| `internal/platform/permission/` | the registry of keys (`rbac`) |
| `token.go`, `password.go`, `code.go`, `recovery.go`, `username.go` | pure functions: tokens and `Secret`, Argon2id, RFC 6238 codes, recovery codes, usernames |
| `settings.go` | every lifetime and limit |
| `service_authenticate.go`, `service_rights.go`, `service_session.go` | the `Authenticator`, the keys of a role, a new session, and its ends |
| `service_signin.go`, `service_hr_signin.go`, `service_second_factor.go`, `service_device.go`, `service_handoff.go` | the ways in |
| `service_ownsession.go`, `service_password.go`, `service_signout.go` | the own Account |
| `service_target.go`, `service_access.go`, `service_factor_reset.go`, `service_close.go` | changes of another Account |
| `service_cleanup.go`, `service_bootstrap.go` | the daily job, and the first holder of the system role |

`platform` does not import the module. `internal/app` passes `auths.Authenticate` to `actor.NewRoutes` (A03).

## Passwords

- Argon2id with 64 MiB, 3 passes, 4 lanes, behind a limit of parallel hashes (S22). Measure the slots on the server.
- A password is normalized (NFC) before the hash and before the policy check. Two keyboards can write one letter in two ways.
- An empty stored hash means "no such Account": the same work runs, so the time tells nothing (S15).
- To raise the parameters, change `current`. An old hash still verifies, and `stale` makes the sign-in store a new one.
- Hash before the transaction. Then read the Account again under its lock: another change can have won (D14).

## Sessions

- One statement finds the session: hash, audience, not revoked, both ends, active Account. Nothing → 401 without a reason.
- A normal read moves the idle time, at most once a minute. A background read never does (S31).
- `SessionEnds` is a part of each sign-in answer and of both session answers (ADR 0019). `expires_at` is null for an employee.
- The `Authenticator` runs on every request, so its number of statements is fixed by a test (T09).

## Rules of a change

- **Lock order:** the row of the system role, the Account row, then its sessions, devices, links, and factor.
- **Own Account:** start with `ofTheAccount(caller)`, because the transaction has no Company, and check the session again under the lock. A new
  operation of the group `Routes.Account` needs a row in `ownaccount_company_test.go`.
- **HR app:** each step that gives a challenge or a session runs in `inHRAccount`. It locks the Account and reads the role under the lock.
- **Another Account:** go through `changeTarget`. It refuses the own Account and a target with more rights (S14).
- **End of access:** `endAccess` ends the sessions, the trusted devices, and the started sign-ins. A new kind of credential goes there too.
- **Limits:** `Reserve` before the check and `Refund` after a success or a fault. A check first and a count afterwards lets parallel guesses pass.
- **Refusals:** every reason of a failed sign-in is `errBadCredentials`. A signed-in person gets 422 for a wrong password or code, never 401.
- **Secrets in a DTO** have the type `Secret`. Convert one with `string(in.Password)` only at the call that needs it.
- **Keys:** `SEALED_KEYS` holds numbered keys, and `SEALED_KEY_CURRENT` seals new values. To rotate, add a key, change the current one, and keep the
  old one while a row needs it.
