# 0022 Sign-in, second factor, and rights

Status: Accepted 2026-12-31 (owner, start bundle of the sign-in job). The API is built. ADR 0025 replaces its role tables.

## Context

One Account opens two apps with different risk. The HR app shows salaries and identity numbers. The employee app runs on a phone with
a long session. HR gives access without an email provider.

## Decision

The owner decided:

- One Account and one password for both apps. The HR app also needs a code of an authenticator app.
- HR session: 12 hours, 30 minutes idle. Employee session: no fixed end, 30 days idle.
- A trusted device skips the code for 30 days. The password is typed at each sign-in.
- One role per Company, and at most one Group role. A Group role opens setup only.
- One Group role is the system role, `is_system`: all rights in the Group mode and in each Company.
- The way from the HR app to the employee app needs nothing. The way back needs a code, and also the password when it was typed more
  than 8 hours ago.
- HR sends a one-time link over WhatsApp. The person sets the password.

Technical part:

- Time-based codes of RFC 6238, written with the standard library and tested with the vectors of the RFC. The secret is sealed with
  AES-256-GCM. No SMS code: a phone number can be taken over.
- A trusted device is a random token in an own `__Host-` cookie of the HR app, stored as a hash and bound to one Account. No fingerprint of
  the browser: it is easy to copy and hard to explain to the person.
- A one-time handoff key joins the two origins. It lives 1 minute and never is a session token.
- An own route group serves the own Account in the HR app: `/hr/session` and `/hr/account/*`. Its guard checks an `hr` session and nothing
  else. It documents `x-permission: session`, as `/me/*` does. The word is no key of the registry, and the guard never passes it to
  `Require`. A test fails when an operation of another `/hr` group declares it (S01).
- The system role is a set of rights, not a way around the checks. The Authenticator gives its holder all keys of the registry for the wanted
  scope. `Require`, the Company of the request, row level security, the second factor, and the audit log work as for each other person. No
  code asks "is this the system role" outside the module `auth`.
- `cmd/bootstrap` makes the first holder of the system role once. No operation of the API can do it.
- A sliding session needs no refresh token: the API reads the session row on each request, so a use moves the idle end, and a revoke works
  at once.
- Rights are read on each request. `account_company_roles` has the policies of ADR 0015:

```sql
CREATE POLICY account_company_roles_company ON account_company_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_company_roles_self ON account_company_roles FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
GRANT SELECT, INSERT, UPDATE, DELETE ON account_company_roles TO hris_app;
```

- `app.account_id` is set by two callers only: the Authenticator for the Account of a proven session, and the check of the rights of a
  target (`docs/modules/auth/flow.md`). The first job tests both policies with the role `hris_app`.

## Consequences

- A person who loses the phone and the recovery codes needs a holder of the Group right.
- Somebody with an unlocked phone and the authenticator on it can open the HR app within 8 hours after the password. The employee app
  alone stays open while somebody uses it. Ending the sessions of that person closes both.
- The Account of a system holder is the most valuable target. Give the role to one or two persons, and never as a daily work account.
- The web apps put handoff keys and link tokens in the fragment of an address only.

## Revisit when

- Passkeys can replace the password and the code in both apps.
- A role needs a condition, for example only the own Division.
