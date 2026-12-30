# 0022 Sign-in, second factor, and rights

Status: Proposed 2026-12-31. The owner decided the rules. The start bundle of the sign-in job approves the technical part.

## Context

One Account opens two apps with different risk. The HR app shows salaries and identity numbers. The employee app runs on a phone with
a session of 30 days. HR gives access without an email provider.

## Decision

The owner decided:

- One Account and one password for both apps. The HR app also needs a code of an authenticator app.
- HR session: 8 hours, 30 minutes idle. Employee session: 30 days, 14 days idle.
- A trusted device skips the code for 30 days. The password is typed at each sign-in.
- One role per Company, and at most one Group role. A Group role opens setup only.
- The way from the HR app to the employee app needs nothing. The way back needs a code, and also the password when it was typed more
  than 8 hours ago.
- HR sends a one-time link over WhatsApp. The person sets the password.

Technical part:

- Time-based codes of RFC 6238, written with the standard library and tested with the vectors of the RFC. The secret is sealed with
  AES-256-GCM. No SMS code: a phone number can be taken over.
- A trusted device is a random token in an own `__Host-` cookie of the HR app, stored as a hash and bound to one Account. No fingerprint of
  the browser: it is easy to copy and hard to explain to the person.
- A one-time handoff key joins the two origins. It lives 1 minute and never is a session token.
- A fourth and fifth route group exist for the own Account: `/hr/session` and `/hr/account/*`. They need an `hr` session and declare
  `x-permission: session`. Each other `/hr/*` operation still declares a key (S01).
- Rights are read on each request with the two policies of ADR 0015, also for `account_company_roles`.

## Consequences

- A person who loses the phone and the recovery codes needs a holder of the Group right.
- Somebody with an unlocked phone and the authenticator on it can open the HR app within 8 hours after the password. The employee app
  alone stays open for 30 days. Ending the sessions of that person closes both.
- The web apps put handoff keys and link tokens in the fragment of an address only.

## Revisit when

- Passkeys can replace the password and the code in both apps.
- A role needs a condition, for example only the own Division.
