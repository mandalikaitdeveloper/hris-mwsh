# Auth

Status: planned (docs/plans/2026-12-31-api-foundation-sign-in.md)
Code: `apps/api/internal/modules/auth/`
Apps: both. This job builds the API only. The screens follow in later jobs
Plans: [2026-12-31-api-foundation-sign-in](../../plans/2026-12-31-api-foundation-sign-in.md)

## Purpose

One Account signs a person in to the HR app and to the employee app. The module proves who calls, for which app, for which
Company, and with which rights. Every later module depends on it.

## Problem and impact

- **Problem:** nothing is built. No module can check a person, a Company, or a right.
- **Who has it:** HR staff, who will open salaries and identity numbers. Employees, who will clock in every day on a phone.
- **Outcome:** one password for both apps. The HR app needs a second factor. HR gives access by a WhatsApp link and never
  knows a password.
- **Success signal:** the HTTP tests of every `ACn` row pass on real PostgreSQL. A session of one app never opens the other.
- **Non-goals:** screens, employee management, a screen or operation for roles, email or WhatsApp delivery by the server,
  native apps.
- **Affected:** all later modules. New data: accounts, sessions, access links, second factors, roles, a basic employee record.

## Codebase findings

- Exists: no application code. The layout and the platform parts are decided (`docs/architecture/0004-platform-primitives.md`,
  `docs/architecture/0006-module-layout.md`) [Certain].
- Reuse: password hash, session query, and session answer in `.agents/skills/backend-auth/references/implementation.md`; route
  groups, actor, and testkit in `.agents/skills/backend-dev-flow/references/` [Certain].
- Affected: ADR 0010 (session values), ADR 0015 (Company of an employee session), `AGENTS.md` → Open decisions.
- Practice: a password without a second factor has at least 15 characters; with one, at least 8. No rule about character kinds, no
  forced change, a blocklist check. NIST SP 800-63B-4 §3.1.1.2, <https://pages.nist.gov/800-63-4/sp800-63b.html> (read 2026-12-31).
- Practice: overall session time at most 30 days for a password alone (AAL1); at most 24 hours and 1 hour idle with two factors
  (AAL2). Same page, §2.
- Practice: 4 to 8 hours for a full office day, 15 to 30 minutes idle.
  <https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html> (read 2026-12-31).
- Practice: MFA for administrative or other high privileged users.
  <https://cheatsheetseries.owasp.org/cheatsheets/Multifactor_Authentication_Cheat_Sheet.html>.
- Practice: a reset token is random, single use, short-lived, stored safely, and bound to one person; the answer is the same for a
  known and an unknown account. <https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html>.
- Weak point 1: the authenticator app is often on the phone that holds the 30-day employee session. A code alone then opens the HR
  app for whoever holds the unlocked phone. BR9 answers it [Likely].
- Weak point 2: three letters give 17 576 usernames, and names collide long before that. The owner chose them with this known. BR21
  takes a free combination, so no Account stays without a name. Revisit at 12 000 Accounts.
- Weak point 3: a WhatsApp link can be forwarded. BR12 to BR14 limit the damage. HR sees the state of the link.

## Actors and permissions

| Actor | App | Mode | Can | Permission key | References (S27, `rbac`) | Row scope (S05) | Status |
|---|---|---|---|---|---|---|---|
| Anyone | both | – | sign in, redeem a link | public | – | – | planned |
| HR staff | hr-web | company | issue or void an access link, end the sessions of a person | `account:access` | – | Accounts of Employees of the active Company | planned |
| HR management | hr-web | group (setup of access for several Companies) | the same for an Account without an Employee, reset a second factor | `account:access_group` | – | the whole Group | planned |
| Account owner | both | own rows | change the password, end the own sessions, set up the second factor | session only | – | own Account | planned |
| Employee | employee-web | own rows | open the employee app | session only | – | own Employee | planned |

## Personal data

| Data | Purpose | Permission to see it | Kept for | Who receives it |
|---|---|---|---|---|
| Email, username | sign-in | own Account; `account:access` | with the Account. Period after the end of employment: open decision | nobody outside |
| Employee number, name, active status, Company | bind a session to a person | own row; later the employee module | with the Employee | nobody outside |
| Phone number for WhatsApp | HR hands over the link | `account:access` | with the Employee | WhatsApp, when HR presses the button |
| Client address of a sign-in attempt | rate limit, investigation | nobody in the product | rate limit window; log: open decision | nobody outside |
| Secret of the second factor, hashes of codes and links | sign-in | nobody | until reset, use, or expiry | nobody |

## Scope

In scope:
- API foundation: configuration, database, migrations, errors, logs, health, route groups, permission registry, audit, rate limit,
  worker, tests, and the checks of `AGENTS.md` → Definition of done (backend).
- Sign-in for both apps, second factor, the change between the apps, sign-out, own sessions, password change.
- Access links for activation and reset.
- Roles per Company and Group roles as data, with the check on each request. The first administrator comes from `cmd/seed`.
- A basic Company record and a basic Employee record: number, name, phone, Company, active status.

Out of scope:
- Screens of both apps: the next jobs.
- Operations for Companies, Employees, and roles: their own modules, when the owner names them.
- Sending email or WhatsApp by the server: HR sends the link from the own WhatsApp.

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | One person has one Account with one password for both apps | DB constraint | planned |
| BR2 | An Account belongs to at most one Employee, and an Employee to one Company | DB constraint | planned |
| BR3 | The sign-in field takes an email or a username. Both are unique in the Group, without a difference between capital and small letters. The email is optional | service, DB constraint | planned |
| BR21 | Each Account has a username of exactly three letters `a` to `z`. The system makes it from the name; when each form of the name is taken, it takes a free one | service, DB constraint | planned |
| BR22 | Only a person with a Group role and the right for it resets the second factor of another Account. The reset ends every session of that Account, is in the audit log, and the next HR sign-in sets the factor up again | service | planned |
| BR4 | A sign-in to the HR app needs the password and a 6-digit code of an authenticator app | service | planned |
| BR5 | The first sign-in to the HR app sets up the second factor before anything else opens, and shows ten recovery codes once | service | planned |
| BR6 | A sign-in to the employee app needs the password only | service | planned |
| BR7 | An HR session ends 8 hours after the sign-in, or after 30 minutes without use. An employee session ends after 30 days, or after 14 days without use | service | planned |
| BR8 | From a live HR session, the employee app opens without a new sign-in | service | planned |
| BR9 | From a live employee session, the HR app opens with the 6-digit code when the password was typed at most 8 hours ago; else with the password and the code | service | planned |
| BR10 | Only an Account with a role gets an HR session. Only an Account with an active Employee gets an employee session | service | planned |
| BR11 | Rights come from one role per Company, or from one Group role. A Group role opens Group setup only, never operational data | service, DB constraint | planned |
| BR12 | HR gives access by a link that HR sends over WhatsApp. An activation link lives 24 hours, a reset link 1 hour | service | planned |
| BR13 | A link works once. A new link ends the earlier one. An Account has at most one live link | DB constraint, service | planned |
| BR14 | A redeemed link sets a new password, ends every session of the Account, and signs nobody in | service | planned |
| BR15 | Nobody except the person ever knows the password. HR sees the link once, at its creation | service | planned |
| BR16 | A password has at least 15 characters for an Account without a second factor and at least 8 with one, at most 128, and is not on the list of common passwords. There is no rule about character kinds | service, form | planned |
| BR17 | A failed sign-in gives one answer, also for an unknown name, a closed Account, or an Account without a password | service | planned |
| BR18 | After 10 failed attempts for one name and client in 15 minutes, the next ones wait. The Account is never locked for its owner on other clients | service | planned |
| BR19 | When an Employee becomes inactive, every employee session ends at once, and no new one starts | service | planned |
| BR20 | A password change ends all other sessions of the Account | service | planned |

## Acceptance criteria

PT A and PT B are Companies of one Group. Sari is HR staff and an Employee of PT A. Budi is an Employee of PT A without a role.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given Sari with one password, when she signs in to each app, then both accept it | - | HTTP test |
| AC2 | BR2 | Given Budi's Account, when a second Employee is bound to it, then the database refuses it | - | DB test |
| AC3 | BR3 | Given the username `bds`, when he types `BDS`, then he is signed in; and a second Account with `bds` is refused | - | HTTP and DB test |
| AC4 | BR4 | Given Sari's right password and no code, then she gets no HR session, only the question for the code | - | HTTP test |
| AC5 | BR4 | Given a code that was already used, then it is refused | - | HTTP test |
| AC6 | BR5 | Given Sari without a second factor, when she signs in to the HR app, then only its setup opens; after a right code she has a session and ten recovery codes | - | HTTP test |
| AC7 | BR5 | Given a recovery code, when it is used twice, then the first works and the second is refused | - | HTTP test |
| AC8 | BR6 | Given Budi's right password, then he has an employee session without a code | - | HTTP test |
| AC9 | BR7 | Given an HR session of 08.00, then it works at 15.59 and is refused at 16.01, also with use in between | - | service test |
| AC10 | BR7 | Given an HR session without use for 31 minutes, then it is refused; an employee session is refused after 14 days and 1 minute | - | service test |
| AC11 | BR8 | Given Sari's HR session, when she opens the employee app, then she has an employee session without a password | - | HTTP test |
| AC12 | BR9 | Given Sari typed her password 2 hours ago in the employee app, when she opens the HR app, then the code is enough | - | HTTP test |
| AC13 | BR9 | Given she typed it 9 hours ago, then the code alone is refused, and password with code works | - | HTTP test |
| AC14 | BR10 | Given Budi without a role, when he signs in to the HR app, then he gets the same answer as for a wrong password | - | HTTP test |
| AC15 | BR10 | Given an HR Account without an Employee, when it signs in to the employee app, then it is refused | - | HTTP test |
| AC16 | BR11 | Given Sari's role in PT A, when she asks for PT B, then the answer is 404 | - | HTTP test |
| AC17 | BR11 | Given a Group role only, when it asks for data inside PT A, then the answer is 404 | - | HTTP test |
| AC18 | BR12 | Given an activation link of yesterday 09.00, then it works today at 08.59 and is refused at 09.01; a reset link is refused after 61 minutes | - | service test |
| AC19 | BR13 | Given a link, when HR makes a new one, then the first is refused | - | HTTP test |
| AC20 | BR14 | Given Budi with two sessions, when he redeems a reset link, then both sessions end, and the answer holds no session | - | HTTP test |
| AC21 | BR15 | Given HR made a link, when HR reads the Account again, then the state of the link shows, not the link | - | HTTP test |
| AC22 | BR16 | Given Budi without a second factor, then 14 characters are refused, 15 are accepted, and `passwordpassword` is refused | - | HTTP test |
| AC23 | BR17 | Given an unknown name and a known name with a wrong password, then status, code, and text are equal | - | HTTP test |
| AC24 | BR18 | Given 10 failed attempts for `bds` from one client, then the next is refused with "wait", also with the right password; from another client Budi signs in | - | HTTP test |
| AC25 | BR19 | Given Budi's live session, when he becomes inactive, then the next request is refused | - | HTTP test |
| AC27 | BR21 | Given the name Budi Santoso, then the username has three letters of that name; given a second Budi Santoso, then he gets another one; `bd1`, `bdss`, and `b s` are refused | - | service test |
| AC28 | BR22 | Given Sari lost her phone, when a holder of the Group right resets her factor, then her sessions end and her next HR sign-in opens the setup; the same reset on the own Account is refused, and HR of PT A without a Group role is refused | - | HTTP test |
| AC26 | BR20 | Given Sari with three sessions, when she changes her password, then the session in use stays and two end | - | HTTP test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Test | Status |
|---|---|---|---|---|---|---|
| AB1 | Wrong audience | An employee session calls `/hr/*`, and an HR session calls `/me/*` | 401 `unauthenticated` | S20 | HTTP test | planned |
| AB2 | Lost unlocked phone | The finder opens the HR app from the employee app with the authenticator on the same phone | The password is needed after 8 hours | BR9 | AC13 | planned |
| AB3 | Double redeem | 20 parallel redeems of one link | One success, the others get the uniform refusal | BR13, D12 | race test | planned |
| AB4 | HR takes over an Account | HR issues a reset link for the own Account, or for an Account with rights that HR does not hold | 403 `permission_denied` | S14 | HTTP test | planned |
| AB5 | Other Company | HR of PT A issues a link for an Account of PT B | 404 `not_found` | S09 | HTTP test | planned |
| AB6 | Code guessing | Many codes for one started sign-in | At most 5 codes per started sign-in, then it ends | S15 | HTTP test | planned |
| AB7 | Name search | Compare answers and times for known and unknown names | Same answer, same work | BR17 | HTTP test | planned |
| AB8 | Link in a log | The token shows up in a log or an audit row | It is in neither | S03 | log test | planned |
| AB9 | Handoff theft | The one-time key of BR8 is used twice, or after one minute | Refused | BR8 | HTTP test | planned |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| S11 | Exception, to be approved at the start bundle: sign-in, redeem, and code check take no `Idempotency-Key` | The state guard makes a repeat harmless: a link and a code work once |

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | user, 2026-12-31 |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0005, 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | user, 2026-12-31 |
| CV5 | Data, lifecycle, delete strategy | Clear | design sets D11 per table; retention after employment stays an open decision |
| CV6 | States and transitions | Clear | BR5, BR12 to BR14, BR19 |
| CV7 | UX flow and list mode | N/A | no screen in this job |
| CV8 | Edge, failure, and abuse cases | Clear | table above |
| CV9 | Integrations and background work | Clear | no outside service; a cleanup job for ended sessions and links |
| CV10 | Non-functional, privacy, compliance | Clear | table above; no legal rule is implemented |
| CV11 | Impact on modules and the contract | Clear | first contract |
| CV12 | Terminology | Clear | new terms: Role (Peran), Access link (Tautan akses), Second factor (Verifikasi dua langkah) |
| CV13 | Completion signal | Clear | AC and AB rows |

## Clarifications

### Session 2026-12-31

- Q: Scope of the first job? → A: API foundation and the sign-in API (user)
- Q: Second factor in the HR app? → A: required (user)
- Q: Session times? → A: HR 8 hours, 30 minutes idle; employee 30 days, 14 days idle (user)
- Q: Rights? → A: one role per Company, plus a Group role (user)
- Q: Employee sign-in now? → A: yes; one Account works for the back office and for attendance (user)
- Q: One Account in two Companies as an Employee? → A: no (user)
- Q: Change between the apps? → A: sign in once; to the back office with the 6-digit code (user)
- Q: Sign-in names? → A: email and username only (user)
- Q: First password and reset? → A: HR sends a one-time link over WhatsApp; the person sets the password (user)
- Q: Life of a link? → A: activation 24 hours, reset 1 hour, single use (user)
- Q: Access after the employment ends? → A: closed at once (user)
- Q: Password again on the way to the HR app? → A: when it was typed more than 8 hours ago (user)
- Q: Form of the username? → A: exactly three letters (user)
- Q: Who resets a lost second factor? → A: a person with a Group role, never for the own Account, with an audit entry (user)
- ASSUMPTION: 10 attempts per name and client in 15 minutes (BR18), 5 codes per started sign-in (AB6), 1 minute for the change
  between the apps (AB9) → these values; the start bundle shows them
- ASSUMPTION: this job makes no operation that creates an Account or an Employee → seed and tests make them until the employee module

## Ready

Ready: 2026-12-31, user — the Definition of Ready holds (`feature-discovery` step 7).

## Open questions

- Retention of an Account, an Employee, and sign-in logs after the employment ends — owner: user, blocks: the first deploy
