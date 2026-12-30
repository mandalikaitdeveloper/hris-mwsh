# Auth — Flows

Status of every flow: planned (docs/plans/2026-12-31-api-foundation-sign-in.md).

## Sign-in to the HR app

```mermaid
sequenceDiagram
    actor P as Person
    participant W as hr-web server
    participant A as apps/api
    P->>W: name and password
    W->>A: POST /auth/hr/sign-in
    A->>A: limits, password, role check
    alt live device token of this Account
        A-->>W: session token and both ends
    else second factor exists
        A-->>W: next code, challenge
        P->>W: 6-digit code or recovery code
        W->>A: POST /auth/hr/sign-in/code
    else no second factor yet
        A-->>W: next setup, challenge
        W->>A: POST /auth/hr/sign-in/setup
        A-->>W: secret and otpauth address
        P->>W: first code of the authenticator
        W->>A: POST /auth/hr/sign-in/setup/confirm
    end
    A-->>W: session token, both ends, recovery codes after a setup
```

- With the code the person can ask to trust the device. The answer then holds a device token once: 32 random bytes, stored as a hash.
  The web app keeps it in an own HttpOnly cookie for 30 days and sends it with the next sign-in.
- A recovery code never makes a device trusted.
- A device token that is unknown, ended, or of another Account changes nothing: the code is asked.
- A challenge lives 10 minutes and ends after 5 wrong codes. Then the person starts again with the password.
- A code follows RFC 6238: 6 digits, 30 seconds, one step of tolerance on each side. The stored last step refuses a second use.
- The conditional update of the last step and the insert of the session share one transaction (D12).

## Change between the apps

```mermaid
sequenceDiagram
    actor P as Person
    participant X as app in use
    participant A as apps/api
    participant Y as other app
    P->>X: open the other app
    X->>A: POST /hr/session/handoff or /me/session/handoff
    A-->>X: one-time key, 1 minute
    X->>Y: redirect with the key in the fragment
    alt to the employee app
        Y->>A: POST /auth/employee/handoff
        A-->>Y: employee session
    else to the HR app
        Y->>A: POST /auth/hr/handoff with the key
        A-->>Y: challenge, and needs_password when password_at is older than 8 hours
        P->>Y: code, and the password when it is needed
        Y->>A: POST /auth/hr/sign-in/code
        A-->>Y: HR session
    end
```

- A key works once, for one target audience, and only while the session that made it is live.
- With a live device token, the password alone also finishes the challenge. The key alone never does (BR24).
- The new session copies `password_at`. When the password was typed again, it gets the new time.
- An Account without a second factor gets a `setup` challenge with `needs_password`: a setup always needs a fresh password.
- An Account without a role gets no key for the HR app: 403 `permission_denied`.

## Access link

```mermaid
stateDiagram-v2
    [*] --> open: HR issues
    open --> voided: HR issues a new one, HR voids, the Account closes, or the password changes
    open --> used: the person sets a password
    open --> expired: 24 hours for activate, 1 hour for reset
    used --> [*]
    voided --> [*]
    expired --> [*]
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| → open | HR (`hr-web`) | Account active and not the own one; the actor holds every right of the target | voids the open link, audit entry |
| open → used | the person (public) | one conditional update: open, not expired, Account active | password hash, all sessions ended, trusted devices removed, audit entry |
| open → voided | HR, or the system | still open | audit entry |

- The purpose comes from the Account: no password yet is `activate`, else `reset`.
- The answer to HR holds the token once, with the digits of the phone for `wa.me`. The web app builds the address. The token sits in
  the fragment of the address, so no server log sees it.
- An unknown, used, voided, or expired link and a closed Account get the same 404.

## Rights of a target (AB4)

HR of a Company may issue a link, void it, or end sessions only when both hold: every key of the target in this Company is a key of
the actor, and the target has no role in another Company and no Group role. Otherwise 403, and a holder of the Group key does it.
A holder of a Group key may do it for an Account whose Group keys the actor holds.

## Account lifecycle

| Event | Who calls | Effect in one transaction |
|---|---|---|
| Employee becomes inactive | the later employee module, through `auth.CloseAccount(ctx, tx, …)` | Account `closed`, sessions ended, trusted devices removed, link voided, audit entry |
| Password change by the owner | both apps | other sessions ended, trusted devices removed, link voided, audit entry |
| Sessions ended by HR | `hr-web` | all sessions ended, trusted devices removed, audit entry |
| Reset of the second factor | HR with the Group key | factor and recovery codes deleted, trusted devices removed, sessions ended, audit entry |

An `/me/*` request also checks on each call that the Employee is active, so a missed call of `CloseAccount` opens nothing there.

## Each request

1. Hash the token. Find the live session of the wanted audience with an active Account. Move the idle time (S31).
2. `/hr/*` with a Company: read the role keys in `db.InAccount`. No row for this Company, or an inactive Company → 404.
3. `/hr/group/*`: read the keys of the Group role.
4. `/hr/session`, `/hr/account/*`: no key. With `X-Company-Id`, the session answer also holds the keys of that Company.
5. `/me/*`: read the bound Employee in `db.InAccount`, then check in `db.InCompany` that it is active → else 401.

## Jobs

| Name | Trigger | Idempotent by (J03) | Retry |
|---|---|---|---|
| `auth.cleanup` | daily schedule | deletes by age, in batches | River default |
