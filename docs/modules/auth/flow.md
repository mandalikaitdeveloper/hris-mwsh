# Auth — Flows

Status of every flow: implemented.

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
- A challenge lives 10 minutes and ends after 5 attempts, a wrong password at the code step included. Then the person starts again with the password.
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
    X->>Y: open /switch of the other app
    Y-->>X: redirect to /switch/send with a random state
    X->>A: POST /hr/session/handoff or /me/session/handoff
    A-->>X: one-time key, 1 minute
    X->>Y: /switch/receive with the key and the state in the fragment
    Y->>Y: compare the state with the cookie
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

- The state proves that the target app itself started the change (ADR 0023).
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
    expired --> voided: HR issues a new one
    used --> [*]
    voided --> [*]
    expired --> [*]
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| → open | HR (`hr-web`) | Account active and not the own one; the actor holds every right of the target | voids the open link, audit entry |
| open → used | the person (public) | one conditional update: open, not expired, Account active | password hash, all sessions ended, trusted devices and started sign-ins removed, audit entry |
| open → voided | HR, or the system | still open | audit entry |

- The purpose comes from the Account: no password yet is `activate`, else `reset`.
- The answer to HR holds the token once, with the digits of the phone for `wa.me`. Without a phone, or when its read fails, `phone` is null. The web app builds the address. The token sits in
  the fragment of the address, so no server log sees it.
- A link ends when the person gains a right after its issue, in a Company or in the Group, also through a Jabatan that the person already holds (owner, 2027-01-01). The link
  stores the rights of that moment, and the redemption compares them under the lock of the Account. A new link then follows "Rights of a target".
- An unknown, used, voided, expired, or outgrown link and a closed Account get the same 404.

## Audit (S02)

Each successful change writes one audit entry in its transaction: Account id, session or row id, and the outcome. No token, name, email, code,
or phone.

| Action | When |
|---|---|
| `auth.sign_in`, `auth.sign_out` | a session starts or ends by the person; the entry names the audience and the way: password, code, recovery code, trusted device, handoff |
| `auth.second_factor_set`, `auth.recovery_codes_replaced` | setup, and new codes |
| `auth.device_trusted`, `auth.device_removed` | one entry per device |
| `auth.password_changed`, `auth.link_redeemed` | with the count of ended sessions |
| `auth.link_issued`, `auth.link_voided`, `auth.sessions_ended`, `auth.second_factor_reset`, `auth.account_closed` | by HR or the system; actor and target |
| `auth.account_added`, `auth.account_changed` | HR adds a person, or changes the name or the email; the entry names the fields only |
| `auth.system_role_given` | by `cmd/bootstrap`; the actor is the system |
| `company.seeded`, `employee.seeded`, `auth.seed_role_made`, `auth.seed_role_keys`, `auth.seed_account`, `auth.seed_access_reset` | by `cmd/seed` on a local database only |

A challenge, a wrong attempt, and the issue of a handoff key are no change of the business data. They go to the log with their outcome (S30).

## Rights of a target (AB4)

HR of a Company may issue a link, void it, or end sessions only when both hold: every key of the target in this Company is a key of
the actor, and the target has no role in another Company and no Group role. Otherwise 403, and a holder of the Group key does it.
"Belongs to this Company" means a Jabatan or a bound Employee here. An Employee of another Company counts as access elsewhere.
A holder of a Group key may do it for an Account whose Group keys the actor holds. To **issue a link** for an Account with a right in some Company, the actor also
needs `organization_setup:grant` (owner, 2026-12-31): a link lets its holder set the password, so it gives those rights. To end sessions or a link needs no second right.

The policy of a Company hides the roles in other Companies. So the service works in one transaction, in this order:

1. Lock the row of the target in `accounts`. Each change of a role takes the lock of this row too, so no right appears in between.
2. Set `app.account_id` to the target, read all its roles, and clear the setting.
3. Set `app.company_id`, check that the target belongs to this Company → else 404, compare the rights → else 403, then write.

`platform/db` has one function for this order. The two settings are never set at the same time.

A target with the system role needs an actor with the system role, in every operation of this section and for the reset of the factor.

## Account lifecycle

| Event | Who calls | Effect in one transaction |
|---|---|---|
| Employee becomes inactive | the later employee module, through `auth.CloseAccount(ctx, tx, …)` | Account `closed`, sessions ended, trusted devices and started sign-ins removed, link voided, audit entry |
| Password change by the owner | both apps | other sessions ended, trusted devices and started sign-ins removed, link voided, audit entry |
| Other sessions ended by the owner | both apps | other sessions ended, audit entry. Trusted devices stay |
| Sessions ended by HR | `hr-web` | all sessions ended, trusted devices and started sign-ins removed, audit entry |
| Reset of the second factor | HR with the Group key | factor and recovery codes deleted, trusted devices and started sign-ins removed, sessions ended, audit entry |

**Lock order.** One order holds for the whole module: the row of the system role, then the row of the Account, then its sessions, links, devices, and
factor.

- An operation that gives or takes a role, or closes an Account, always starts with the role row, also when the Account holds no system role. It
  cannot know that before it has the lock.
- Every other operation starts with the Account row and never takes the role row afterwards.
- Each step of a sign-in to the HR app reads the role again under the lock of the Account row. So a role that goes away in the meantime opens nothing.
- A change of the own Account then checks the session in use again under the lock, so a session that ended in the meantime changes nothing.
- Under both locks, the close and the loss of the role are refused with `invalid_state` when no other active holder is left (BR28).

An `/me/*` request also checks on each call that the Employee is active, so a missed call of `CloseAccount` opens nothing there.

## Each request

1. Hash the token. Find the live session of the wanted audience with an active Account. A read that a person asked for, and
   each write, moves the idle time. A background read (`X-Background-Read`, or a stream) never does (BR7, S31).
2. `/hr/*` with a Company: read the roles in `db.InAccount`. An inactive or unknown Company → 404 for everybody. A holder of the
   system role gets all Company keys of the registry, without a role in this Company. Anybody else needs a role in it → else 404.
3. `/hr/group/*`: read the keys of the Group role, or all Group keys for the system role.
4. `/hr/session`, `/hr/account/*`: an own route group with the `hr` audience. It never calls `Require`. With `X-Company-Id`, the session answer also holds the keys of that Company.
5. `/me/*`: read the bound Employee in `db.InAccount`, then check in `db.InCompany` that it is active → else 401.

## First holder of the system role

`cmd/bootstrap` runs once on the server, by a person who has the database login of the owner. It takes a name and an optional email.

1. Lock the row of the system role. The first migration of the roles makes this row.
2. When `first_held_at` of this row is set → stop with an error and change nothing. Nothing ever clears it, so a later loss of all holders is no
   way in.
3. Set `first_held_at`, make the Account without a password, give it the role, make an activation link, and write the audit entries. Steps 1 to 3
   are one transaction.
4. Print the username, in capital letters, and the link token once.

The API has no operation for this. The person then sets the password with the link and the second factor at the first sign-in.

## Ends of a session (BR25)

- `GET /hr/session` and `GET /me/session` hold `idle_ends_at`, and `expires_at` for the HR app. For the employee app `expires_at` is null.
- The apps compare these times with the clock of the answer, not with a timer: a timer stops while a computer sleeps.
- The API never tells an app why a session is over. The app knows it had one, and says that the time is over.
- The web server renews the cookie of the employee app with each session answer, because a browser keeps a cookie at most 400 days.

## Jobs

| Name | Trigger | Idempotent by (J03) | Retry |
|---|---|---|---|
| `auth.cleanup` | daily at 19:30 UTC | deletes by age, in batches | River default |
