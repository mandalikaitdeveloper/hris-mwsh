# Auth — API

`apps/api/openapi.json` is the source of truth. Status of every operation: implemented. The consumers are the screens of the next jobs.

Each public operation says why it is public (S01). Each one except the sign-out has a rate limit (S15) and also answers 429 and 503. The
sign-out has none, so a person can always sign out, also when Redis is down.

| Method | Path | App | Purpose | Access | Success | Errors |
|---|---|---|---|---|---|---|
| POST | `/auth/employee/sign-in` | employee-web | Sign in with the password | public | 200 session | 401, 422 |
| POST | `/auth/employee/handoff` | employee-web | Open from an HR session with a one-time key | public | 200 session | 401, 422 |
| POST | `/auth/hr/sign-in` | hr-web | Prove the password, with the device token when the browser has one | public | 200 session or challenge | 401, 422 |
| POST | `/auth/hr/handoff` | hr-web | Open from an employee session with a one-time key | public | 200 challenge | 401, 422 |
| POST | `/auth/hr/sign-in/code` | hr-web | Finish with a code or a recovery code, and the password when the challenge needs it. Can ask for a device token | public | 200 session | 401, 422 |
| POST | `/auth/hr/sign-in/setup` | hr-web | Get the secret for a `setup` challenge | public | 200 secret | 401, 422 |
| POST | `/auth/hr/sign-in/setup/confirm` | hr-web | Confirm the first code | public | 200 session and recovery codes | 401, 422 |
| POST | `/auth/links/redeem` | both | Set a password with an access link | public | 204 | 404, 422 |
| POST | `/auth/sign-out` | both | End the session of the token. A dead token is fine | public | 204 | – |
| GET | `/hr/session` | hr-web | Own Account, both ends, Companies, Group rights, and the keys of the claimed Company | session | 200 | 401, 404 |
| GET | `/me/session` | employee-web | Own name, Company name, both ends, and whether the HR app is open to this person | session | 200 | 401 |
| POST | `/hr/session/handoff` | hr-web | Make a key for the employee app | session | 201 | 401, 403 |
| POST | `/me/session/handoff` | employee-web | Make a key for the HR app | session | 201 | 401, 403 |
| PUT | `/hr/account/password`, `/me/account/password` | each | Change the own password with the current one | session | 204 | 401, 422, 429, 503 |
| POST | `/hr/account/sessions/end-others`, `/me/account/sessions/end-others` | each | End the other sessions of the own Account | session | 204 | 401 |
| GET | `/hr/account/trusted-devices` | hr-web | List the own trusted devices, 100 at most | session | 200 | 401 |
| DELETE | `/hr/account/trusted-devices/{id}` | hr-web | Remove one | session | 204 | 401, 404 |
| POST | `/hr/account/recovery-codes` | hr-web | Replace the recovery codes, with a code | session | 200 | 401, 422, 429, 503 |
| GET | `/hr/accounts/{id}/access` | hr-web, company | Access state: no password yet, open link until when, active, closed | `account:access` | 200 | 401, 403, 404 |
| POST | `/hr/accounts/{id}/access-link` | hr-web, company | Issue a link. The token is in this answer only | `account:access` | 201 | 401, 403, 404, 409 |
| POST | `/hr/accounts/{id}/access-link/void` | hr-web, company | End the open link | `account:access` | 204 | 401, 403, 404, 409 |
| POST | `/hr/accounts/{id}/sessions/end` | hr-web, company | End all sessions of a person, for example after a lost phone | `account:access` | 204 | 401, 403, 404 |
| GET, POST | `/hr/group/accounts/{id}/…` with the same four endings | hr-web, group: access of HR staff who work for several Companies | The same for each Account | `account_setup:access` | as above | as above |
| POST | `/hr/group/accounts/{id}/second-factor/reset` | hr-web, group: one place for the bypass of a lost phone | Reset the second factor | `account_setup:reset_factor` | 204 | 401, 403, 404 |
| GET | `/health`, `/health/ready` | operations | Liveness and readiness. Not in the contract | public | 204 | 503 |

## Error codes

- A wrong name, password, code, challenge, or handoff key is 401 `invalid_credentials`, always with the same text. A closed Account, an
  Account without a password, a missing role, and a missing Employee get the same answer (BR17, AC14).
- The wrong **current** password in a password change is 422 `validation_failed` at the path `current_password`. A 401 would end the session
  in the web app.
- A code that is needed for new recovery codes and is wrong is 422 at the path `code`.
- An access link for a closed Account, or a void without an open link, is 409 `invalid_state`.
- A refused password is 422 with the reason at the path `password`: `too_short`, `too_long`, or `too_common`, and `same_password` in a
  password change.
- A `/hr/*` operation answers 404 for an unknown, inactive, or foreign Company in `X-Company-Id`, and 422 when a Company operation gets none.

## Fields that decide the next step

| Operation | Field | Meaning |
|---|---|---|
| `/auth/hr/sign-in` | request `device_token` | Token of a trusted browser. A dead or foreign one changes nothing |
| `/auth/hr/sign-in` | answer `next` | `session`: signed in on a trusted device; `code` and `setup`: `challenge` is set |
| `/auth/hr/handoff` | answer `needs_password` | The next step also needs `password` |
| `/auth/hr/sign-in/code` | request `code`, `password`, `device_token` | A code, or the password on a trusted device. Both when `needs_password` |
| `/auth/hr/sign-in/code` | request `trust_device`, `device_label` | Trust this browser for 30 days. The label is required then. The answer holds `device_token` once, never after a recovery code |

A wrong password at the code step counts as a wrong code (BR18).

## Planned with the sign-in screens

- `GET /hr/session` gets `employee_app_open`: whether the Account has an active Employee in an active Company (BR35). Additive (H06).
- The recovery codes get three groups of five characters (BR39). The fields and limits of the contract stay.
- `cmd/seed` fills a local database with invented people. It is no operation.

## Contract changes

| Date | Change | Breaking (H06) | Plan |
|---|---|---|---|
| 2026-12-31 | First contract | no | [plan](../../plans/2026-12-31-api-foundation-sign-in.md) |
