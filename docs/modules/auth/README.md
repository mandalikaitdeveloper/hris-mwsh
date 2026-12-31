# Auth

Status: implemented
Code: `apps/api/internal/modules/auth/`
Apps: both
Plans: [2026-12-31-api-foundation-sign-in](../../plans/2026-12-31-api-foundation-sign-in.md), [2026-12-31-sign-in-screens](../../plans/2026-12-31-sign-in-screens.md)

Since 2027-01-01 a Jabatan and a Group role hold the rights. The module `organization` owns them and the rules for people
([README](../organization/README.md), [ADR 0025](../../architecture/0025-company-roles-and-group-roles.md)). The operations for people are here in the code.

## Purpose

One Account signs a person in to the HR app and to the employee app. The module proves who calls, for which app, for which
Company, and with which rights. Every later module depends on it.

## Problem and impact

- **Problem:** before this job, no module can check a person, a Company, or a right.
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
- Practice: overall session time should be at most 30 days for a password alone (AAL1); at most 24 hours and 1 hour idle with two factors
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
- Practice: MFA mainly for a new device or location is an accepted way to lower the burden (OWASP MFA cheat sheet, Risk Based
  Authentication). It is below AAL2 of NIST, which wants two factors at each authentication. The owner chose it with this known.
- Weak point 3: a WhatsApp link can be forwarded. BR12 to BR14 limit the damage. HR sees the state of the link.

- Practice: a sign-in accepts a paste and a password manager in each field, the 6-digit code in one field included.
  <https://www.w3.org/WAI/WCAG22/Understanding/accessible-authentication-minimum.html> (WCAG 2.2, 3.3.8, read 2026-12-31).
- Practice: `current-password`, `new-password`, and `one-time-code` as `autocomplete`, one password field with a button that shows it.
  <https://web.dev/articles/sign-in-form-best-practices> (read 2026-12-31).
- Practice: a saved recovery code has at least 64 random bits. NIST SP 800-63B-4 §4.2, <https://pages.nist.gov/800-63-4/sp800-63b.html>, and the OWASP
  Multifactor Authentication cheat sheet (read 2026-12-31). The codes of the first job have 10 characters, about 50 bits
  (`apps/api/internal/modules/auth/recovery.go`). Nobody holds one yet, so BR39 changes them now [Certain].
- Practice: NIST also asks for a notice after the use of a recovery code. No channel to the person exists yet: the audit log holds the event. Revisit with
  the first message channel.
- Exists for the screens: every operation of `api.md`; the example app in `.agents/skills/frontend-dev-flow/templates/example/`; the PWA files in
  `templates/pwa/` [Certain]. Missing: `GET /hr/session` does not say whether the employee app is open to the Account, which BR35 needs [Certain].

## Actors and permissions

| Actor | App | Mode | Can | Permission key | References (S27, `rbac`) | Row scope (S05) | Status |
|---|---|---|---|---|---|---|---|
| Anyone | both | – | sign in, redeem a link | public | – | – | implemented |
| HR staff | hr-web | company | see the access state, issue or void an access link, end the sessions of a person | `account:access` | – | Accounts of Employees of the active Company | implemented |
| HR management | hr-web | group (access of HR staff who work for several Companies) | the same for each Account | `account_setup:access` | – | the whole Group | implemented |
| HR management | hr-web | group (the bypass of a lost phone needs one place) | reset a second factor | `account_setup:reset_factor` | – | the whole Group | implemented |
| Account owner | both | own rows | change the password, end the own sessions, set up the second factor | session only | – | own Account | implemented |
| Employee | employee-web | own rows | open the employee app | session only | – | own Employee | implemented |

## Personal data

| Data | Purpose | Permission to see it | Kept for | Who receives it |
|---|---|---|---|---|
| Email, username | sign-in | own Account; `account:access` | with the Account. Period after the end of employment: open decision | nobody outside |
| Display name of an Account without an Employee | HR and the audit reader recognize the Account | own Account; `account:access`, `account_setup:access` | with the Account. Period after its end: open decision | nobody outside |
| Employee number, name, active status, Company | bind a session to a person | own row; later the employee module | with the Employee | nobody outside |
| Phone number for WhatsApp | HR hands over the link | `account:access` | with the Employee | WhatsApp, when HR presses the button |
| Client address of a sign-in attempt | rate limit, investigation | nobody in the product | rate limit window; log: open decision | nobody outside |
| Secret of the second factor, hashes of codes and links | sign-in | nobody | until reset, use, or expiry | nobody |
| Trusted device: browser and system name, last use | the person recognizes and removes it | own Account | until 30 days after its end | nobody |

## Scope

In scope:
- API foundation: configuration, database, migrations, errors, logs, health, route groups, permission registry, audit, rate limit,
  worker, tests, and the checks of `AGENTS.md` → Definition of done (backend).
- Sign-in for both apps, second factor, the change between the apps, sign-out, own sessions, password change.
- Access links for activation and reset.
- Roles per Company and Group roles as data, with the check on each request. The first administrator comes from `cmd/bootstrap`.
- Sign-in screens (2026-12-31, second job): both web apps with their shared packages, sign-in, setup of the second factor, recovery codes, access link,
  change between the apps, sign-out, end of a session, a simple start page, the installable employee app, and invented data for a local database.
- A basic Company record and a basic Employee record: number, name, phone, Company, active status.

Out of scope:
- Screens for the own Account (password change, trusted devices, other sessions) and for HR (issue a link, end sessions, reset a
  factor): later jobs. The second group needs the list of Employees.
- Operations for Companies, Employees, and roles, the system role included (BR30): their own modules, when the owner names them.
- Sending email or WhatsApp by the server: HR sends the link from the own WhatsApp.

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | One person has one Account with one password for both apps | DB constraint | implemented |
| BR2 | An Account belongs to at most one Employee, and an Employee to one Company | DB constraint | implemented |
| BR3 | The sign-in field takes an email or a username. Both are unique in the Group, without a difference between capital and small letters. The email is optional | service, DB constraint | implemented |
| BR21 | Each Account has a username of exactly three letters. The system makes it from the name: one word gives its first three letters (Budi: BUD), two words give two letters of the first and one of the second (Budi Santo: BUS), three or more words give the first letter of the first three (Budi Santo Wijaya: BSW). When it is taken or offensive, the next one comes from other letters of the same name, letters of each word first; when each form of the name is taken, it is a free one. A name of one or two letters keeps them at the start and counts up from a (Al: ALA, then ALB). The database stores small letters; every screen and print shows capital letters | service, DB constraint | implemented |
| BR22 | Only a person with a Group role and the right for it resets the second factor of another Account. The reset ends every session of that Account, is in the audit log, and the next HR sign-in sets the factor up again | service | implemented |
| BR4 | A sign-in to the HR app needs the password and a 6-digit code of an authenticator app. On a trusted device (BR23) the password is enough | service | implemented |
| BR5 | The first sign-in to the HR app sets up the second factor before anything else opens, and shows ten recovery codes once | service | implemented |
| BR6 | A sign-in to the employee app needs the password only | service | implemented |
| BR7 | An HR session ends 12 hours after the sign-in, or after 30 minutes without use. An employee session has no fixed end: it lives while the person uses the app, and ends after 30 days without use. A background read is no use | service, DB constraint | implemented |
| BR8 | From a live HR session, the employee app opens without a new sign-in | service | implemented |
| BR9 | From a live employee session, the HR app opens with the 6-digit code when the password was typed at most 8 hours ago; else with the password and the code. On a trusted device, the password alone also opens it | service | implemented |
| BR23 | After a right code, the person can choose to trust the device for 30 days. The choice is off by default. The trust belongs to one Account and one browser, and ends after 30 days, at a password change or reset, at a reset of the second factor, when HR ends the sessions of the person, or when the person removes it | service | implemented |
| BR24 | Each way into the HR app asks for something that the person types: the password or a code. A trusted device never replaces the password. New recovery codes always need a code | service | implemented |
| BR25 | The end of a session never leaves a person on a dead page. The app goes to the sign-in page with a reason and returns to the same page after the sign-in. This holds for an open page, a computer that wakes up, the Back button, each open tab, and an old cookie | both web apps | implemented |
| BR10 | Only an Account with at least one right gets an HR session, by a Jabatan or a Group role (BR12 of `organization`). Only an Account with an active Employee gets an employee session | service | implemented |
| BR11 | An Account has at most one Jabatan in each Company and at most one Group role. A Group role opens Group setup only, never operational data, except the system role (BR26) | service, DB constraint | implemented |
| BR26 | One Group role is the system role (`is_system`). It holds every key of the registry, also of a module that comes later, in the Group mode and in each active Company. Nobody can change or delete it | service, DB constraint | implemented |
| BR27 | The system role changes no other rule: its holder needs the second factor, works in one Company at a time, and each change is in the audit log | service | implemented |
| BR29 | The first holder of the system role comes from a command on the server. It works only while no Account ever held the role | service | implemented |
| BR28 | Only a holder of the system role touches the access of another holder. At least one active Account holds it | service | implemented |
| BR30 | Only a holder of the system role gives it to somebody or takes it away, never for the own Account | service | later: no operation gives or takes it; the database refuses it too |
| BR12 | HR gives access by a link that HR sends over WhatsApp. An activation link lives 24 hours, a reset link 1 hour | service | implemented |
| BR13 | A link works once. A new link ends the earlier one. An Account has at most one live link | DB constraint, service | implemented |
| BR14 | A redeemed link sets a new password, ends every session of the Account, and signs nobody in | service | implemented |
| BR15 | Nobody except the person ever knows the password. HR sees the link once, at its creation | service | implemented |
| BR16 | A new password has at least 15 characters for an Account without a second factor and at least 8 with one, at most 128. It holds a small letter, a capital letter, a digit, and a symbol; a space counts as a symbol. It is refused when it is common (also when only its letters are a common password), when it is easy to guess (4 equal characters in a row, 4 letters or digits that count up or down, 5 neighbours of a keyboard row), or when it holds the own username or a word of the own name, in any script and without a difference of capitals, accents, or apostrophes (a word of 4 characters and more anywhere, one of 3 only as a whole run of letters, a shorter one never; a word with a letter outside the Latin script from 2 characters anywhere). A password that was set before stays valid | service, DB of common passwords in the binary | implemented |
| BR17 | A failed sign-in gives one answer, also for an unknown name, a closed Account, or an Account without a password | service | implemented |
| BR18 | After 10 failed attempts for one name and client in 15 minutes, the next ones wait. The same holds after 100 failed attempts of one client address over all names, and after 10 wrong codes for one Account and client. The Account is never locked for its owner on other clients | service | implemented |
| BR19 | When an Employee becomes inactive, the Account closes: every session of both apps ends at once, and no new one starts | service | implemented |
| BR20 | A password change ends all other sessions of the Account | service | implemented |
| BR31 | Each app has its own sign-in page with one name field and a password. A person who is signed in and opens it goes to the start page | both web apps | implemented |
| BR32 | Every access link opens one page in the employee app. After the new password, the page offers the sign-in of both apps. It signs nobody in | employee-web | implemented |
| BR33 | The recovery codes show once, with a copy and a download. The person goes on only after ticking that the codes are saved | hr-web | implemented |
| BR34 | After an HR sign-in, the app opens the context that this browser used last: a Company or the Group mode. Without one, or when the Account may no longer use it, an Account with a Group right opens the Group mode. Every other Account opens its first Company by name. An Account without any role sees a page without access | hr-web | implemented |
| BR35 | A button opens the other app (BR8, BR9). It shows only when the other app is open to this Account | both web apps, service | implemented |
| BR36 | A sign-out ends the session of one app in all its tabs. The other app and the trust of the device stay | both web apps | implemented |
| BR37 | The HR app warns 2 minutes before a session ends. "Tetap Masuk" moves the idle end. The fixed end of 12 hours cannot move, and the warning says so | hr-web | implemented |
| BR38 | The employee app can be installed on a phone. The invitation comes after the first sign-in. Without a network it says so, and it stores no personal data on the phone | employee-web | implemented |
| BR39 | A recovery code holds at least 64 random bits | service | implemented |
| BR40 | A person who forgot the password, or lost the phone and the codes, reads on the sign-in page to contact the HR of the own Company. The page asks for no name and tells nothing about an Account | both web apps | implemented |
| BR42 | A person changes the own username, and a holder of the right for accounts changes the one of another. The form stays three letters, and a taken one is refused at the field. The change is in the audit log | service, DB constraint | planned (next job: own account, list of Accounts) |
| BR43 | A page that sets a password shows a meter with four levels (Lemah, Cukup, Kuat, Sangat kuat) and the list of the rules, each one ticked while the person types. The meter helps; the API decides: it alone knows the name and the common passwords, and after its refusal the meter shows Lemah until the text changes | employee-web; later pages use the same component | implemented |
| BR41 | The name and the icon of each app come from the deployment. The defaults are "HRIS" and "HRIS Karyawan" | both web apps | implemented |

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
| AC9 | BR7 | Given an HR session of 08.00 with use at least every 20 minutes, then it works at 19.59 and is refused at 20.01 | - | service test |
| AC10 | BR7 | Given an HR session without use for 31 minutes, then it is refused. Given an employee session that is used every day, then it still works after 400 days; without use it is refused after 30 days and 1 minute, also when background reads went on | - | service test |
| AC11 | BR8 | Given Sari's HR session, when she opens the employee app, then she has an employee session without a password | - | HTTP test |
| AC12 | BR9 | Given Sari typed her password 2 hours ago in the employee app, when she opens the HR app, then the code is enough | - | HTTP test |
| AC13 | BR9 | Given she typed it 9 hours ago, then the code alone is refused, and password with code works | - | HTTP test |
| AC29 | BR23 | Given Sari trusted her office laptop on 1 January at 08.00, when she signs in there on 30 January, then the password is enough; on 31 January at 08.01 the code is asked again | - | service test |
| AC30 | BR23 | Given a trusted laptop, when she signs in from another browser, or Rina signs in on that laptop, then the code is asked | - | HTTP test |
| AC31 | BR23 | Given a trusted laptop, when HR ends Sari's sessions, or she changes her password, then the next sign-in there asks for the code | - | HTTP test |
| AC32 | BR24 | Given a trusted device and a key from the employee app without password and code, then no HR session opens | - | HTTP test |
| AC33 | BR25 | Given an HR page is open at the end of the session, when Sari clicks, or the laptop wakes up, or she returns to the tab, then the sign-in page opens with "Waktu masuk Anda sudah berakhir", and after the sign-in the same page opens | sign-in screens | UAT |
| AC34 | BR25 | Given three open tabs, when the session ends or she signs out in one, then all three show the sign-in page; after one sign-in the others work after a reload | sign-in screens | UAT |
| AC35 | BR25 | Given she signed out, when she presses Back, then no page with data shows. Given an old cookie in the browser, when she opens the app, then the sign-in page opens once, without a loop | sign-in screens | UAT |
| AC36 | BR3 | Given the email `sari@contoh.id`, when she types `Sari@Contoh.ID`, then she is signed in; and a second Account with `SARI@contoh.id` is refused | - | HTTP and DB test |
| AC14 | BR10 | Given Budi without a role, when he signs in to the HR app, then he gets the same answer as for a wrong password | - | HTTP test |
| AC15 | BR10 | Given an HR Account without an Employee, when it signs in to the employee app, then it is refused | - | HTTP test |
| AC16 | BR11 | Given Sari's role in PT A, when she asks for PT B, then the answer is 404 | - | HTTP test |
| AC17 | BR11 | Given a Group role only, when it asks for data inside PT A, then the answer is 404 | - | HTTP test |
| AC37 | BR26 | Given Rudi with the system role and no role in PT B, when he opens PT B, then he has every Company key there; a new Company opens to him without a change of his rights; an inactive one is 404 | - | HTTP test |
| AC38 | BR26 | Given a new key in the registry, then Rudi holds it without a change of the data; a new name or a delete of the system role is refused by the database | - | service and DB test |
| AC39 | BR27 | Given Rudi without a code or a trusted device, then he gets no HR session; his change in PT B has an audit entry with his Account and PT B | - | HTTP test |
| AC40 | BR28 | Given Rudi is the last holder, when his Account would close, then it is refused with `invalid_state`; with a second active holder it closes | - | service test |
| AC41 | BR29 | Given an empty system, when the command runs, then one Account without a password holds the role and one activation link is printed; a second run, also at the same time, or after the last holder lost the role, changes nothing and fails | - | command test |
| AC18 | BR12 | Given an activation link of yesterday 09.00, then it works today at 08.59 and is refused at 09.01; a reset link is refused after 61 minutes | - | service test |
| AC19 | BR13 | Given a link, when HR makes a new one, then the first is refused | - | HTTP test |
| AC20 | BR14 | Given Budi with two sessions, when he redeems a reset link, then both sessions end, and the answer holds no session | - | HTTP test |
| AC21 | BR15 | Given HR made a link, when HR reads the Account again, then the state of the link shows, not the link | - | HTTP test |
| AC22 | BR16 | Given Budi without a second factor, then 14 characters are refused and 15 are accepted; refused with their own reason are: no capital letter, no digit, no symbol, `Passwordpassword1!`, `Aaaaa-bbbb-cccc-1`, `Sepeda-12345-biru`, and a password with `santoso` or `BUS` as a word | - | HTTP test, service test |
| AC23 | BR17 | Given an unknown name and a known name with a wrong password, then status, code, and text are equal | - | HTTP test |
| AC24 | BR18 | Given 10 failed attempts for `bds` from one client, then the next is refused with "wait", also with the right password; from another client Budi signs in | - | HTTP test |
| AC25 | BR19 | Given Sari with a live session in each app, when her Employee becomes inactive, then the next request of both is refused, and so is a new sign-in | - | HTTP test |
| AC27 | BR21 | Given the names Budi, Budi Santoso, and Budi Santoso Wijaya, then the usernames are `bud`, `bus`, and `bsw`; given a second Budi Santoso, then he gets another one from his name; `bd1`, `bdss`, and `b s` are refused | - | service test |
| AC28 | BR22 | Given Sari lost her phone, when a holder of the Group right resets her factor, then her sessions end and her next HR sign-in opens the setup; the same reset on the own Account is refused, and HR of PT A without a Group role is refused | - | HTTP test |
| AC26 | BR20 | Given Sari with three sessions, when she changes her password, then the session in use stays and two end | - | HTTP test |
| AC42 | BR31 | Given Sari with a live HR session, when she opens the sign-in page of the HR app, then the start page opens | sign-in | UAT |
| AC43 | BR31 | Given Budi (PT A, no role) on the sign-in page of the HR app with his right password, then he reads the same text as for a wrong password | sign-in | UAT, server test |
| AC44 | BR32 | Given Budi's activation link, when he sets 15 characters, then the page says that the password is saved and shows two buttons, and he is signed in nowhere | access link | UAT |
| AC45 | BR32 | Given a link that was used, when it opens and he sends a password, then the page says to ask HR of his Company for a new link | access link | UAT |
| AC46 | BR33 | Given Sari just confirmed her first code, when she has not ticked the box, then "Lanjut" says what is missing and stays; after the tick the start page opens | recovery codes | UI test, UAT |
| AC47 | BR34 | Given Rina with roles in PT A and PT B who last used PT B in this browser, when she signs in, then PT B opens. In another browser PT A opens | start | server test, UAT |
| AC48 | BR34 | Given Rina last used PT B and her role there is gone, when she signs in, then PT A opens and nothing names PT B | start | server test |
| AC49 | BR35 | Given Budi without a role, then the employee app shows no button for the HR app. Given Rudi without an Employee, then the HR app shows no button for the employee app | start | HTTP and UI test |
| AC50 | BR35 | Given Sari typed her password 9 hours ago in the employee app, when she presses the button, then the HR app asks for password and code; 2 hours ago, for the code only | code step | UAT |
| AC51 | BR36 | Given Sari signed in to both apps, when she signs out of the HR app, then its second tab shows the sign-in page and the employee app still works | sign-in | UAT |
| AC52 | BR37 | Given an HR session of 08.00 without use since 10.00, then the warning shows at 10.28; after "Tetap Masuk" at 10.29 the idle end is 10.59 | warning | UI test |
| AC53 | BR37 | Given the same session in use at 19.58, then the warning says that she must sign in again at 20.00 and offers no way to stay | warning | UI test |
| AC54 | BR38 | Given a phone without a network, when the employee app opens, then a page says so without a name or data; after a sign-out the storage of the browser holds build files only | offline page | UAT |
| AC55 | BR39 | Given a new set of codes, then each has 15 characters of the 31 letters and digits, which is 74 bits | - | service test |
| AC56 | BR40 | Given the sign-in page, when the person opens the help, then it names the HR of the own Company and asks for nothing | sign-in | UAT |
| AC57 | BR41 | Given a deployment with the name "Contoh HR", then the page title and the sign-in page show it without a new build | sign-in | server test |
| AC58 | BR24 | Given Sari lost the page with her codes, when she signs in with the authenticator and opens "Kode Cadangan", then a code of the authenticator gives ten new codes, and an old one is refused | new recovery codes | UAT |
| AC59 | BR43 | Given the page of an access link, when Budi types, then the level and the ticks follow each character, a screen reader hears the level, and a password that breaks a rule other than the length never shows more than Lemah; one of 8 to 14 characters shows at most Cukup, because the page does not know whether the Account has a second factor | access link | UI test, UAT |
| AC60 | BR34 | Given the system administrator with rights in the Group and in PT A, when that person signs in with a new browser, then the Group mode opens. After a visit of PT A, the next sign-in in this browser opens PT A | start | server test, UAT |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Test | Status |
|---|---|---|---|---|---|---|
| AB1 | Wrong audience | An employee session calls `/hr/*`, and an HR session calls `/me/*` | 401 `unauthenticated` | S20 | HTTP test | implemented |
| AB2 | Lost unlocked phone | The finder opens the HR app from the employee app with the authenticator on the same phone | The password is needed after 8 hours | BR9 | AC13 | implemented |
| AB3 | Double redeem | 20 parallel redeems of one link | One success, the others get the uniform refusal | BR13, D12 | race test | implemented |
| AB4 | HR takes over an Account | HR issues a reset link for the own Account, or for an Account with rights that HR does not hold | 403 `permission_denied` | S14 | HTTP test | implemented |
| AB11 | Way up to the system role | A holder of `account_setup:access` or `account_setup:reset_factor` without the system role issues a link for Rudi, ends his sessions, or resets his factor | 403 `permission_denied` | S14, BR28 | HTTP test | implemented |
| AB12 | Two holders leave at the same time | The last two holders close in parallel | One closes, the other is refused | BR28, D14 | race test | implemented |
| AB5 | Other Company | HR of PT A issues a link for an Account of PT B | 404 `not_found` | S09 | HTTP test | implemented |
| AB6 | Code guessing | Many codes for one started sign-in | At most 5 codes per started sign-in, then it ends | S15 | HTTP test | implemented |
| AB7 | Name search | Compare answers and times for known and unknown names | Same answer, same work | BR17 | HTTP test | implemented |
| AB8 | Link in a log | The token shows up in a log or an audit row | It is in neither | S03 | log test | implemented |
| AB10 | Copied trust | The device token of Sari is sent with the name and password of Rina, or after it ended | The code is asked; the answer does not say why | BR23 | HTTP test | implemented |
| AB9 | Handoff theft | The one-time key of BR8 is used twice, or after one minute | Refused | BR8 | HTTP test | implemented |
| AB13 | Redirect to a foreign site | A link opens the sign-in page with a target on another site | The start page opens after the sign-in | FS04 | server test | implemented |
| AB14 | Token in an address | A link or handoff token shows in the address bar, the history, a log, or the Referer | It sits in the fragment, and the page removes it at once | FS11, S03 | browser test | implemented |
| AB15 | Sign-in as the attacker | Another site posts the sign-in form, or an attacker sends a link with a handoff key of the own Account | 403 by the origin check; the key is refused without the state of this browser (ADR 0023) | FS07 | server test | implemented |
| AB16 | Another person in the same browser | Budi signs in, or a handoff arrives, while tabs of Sari are open | The old session ends for the browser, each tab loads again, no data of Sari shows | FD05, FS14 | UAT | implemented |
| AB17 | Shared computer | After the sign-out somebody presses Back, or opens the storage of the browser | No page with data, no token, no codes | FS14 | UAT | implemented |
| AB18 | Token in the browser code | A script reads the session, the started sign-in, or the device token | All three sit in HttpOnly cookies; no server function returns one | FS02 | server test | implemented |
| AB19 | Page in a frame | Another site shows the sign-in page in a frame and lays own buttons over it | The browser refuses the frame | FS08 | server test | implemented |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| S11 | Exception, approved at the start bundle: no operation of this module takes an `Idempotency-Key` | A state guard gives the same outcome: a link, a code, a challenge, and a handoff key work once; a new link voids the earlier one; ending a session twice changes nothing |
| D11 | Sessions, links, challenges, handoff keys: hard delete by a job. Accounts: never deleted, `closed` instead | The audit log and later records name the Account |
| D16 | `accounts`, `sessions`, and the other tables of one Account have no `company_id` and no policy. `account_employees` and `account_company_roles` have two policies (ADR 0015) | The Company is not known before the session is proven |
| S01 | `/hr/session` and `/hr/account/*` need an `hr` session and declare `x-permission: session`, which is no key of the registry | They reach the own Account only (ADR 0022) |
| S15 | Redis down: a sign-in answers 503 | A sign-in without a limit is open to guessing |

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | user, 2026-12-31 |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0005, 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | user, 2026-12-31 |
| CV5 | Data, lifecycle, delete strategy | Clear | design sets D11 per table; retention after employment stays an open decision |
| CV6 | States and transitions | Clear | BR5, BR12 to BR14, BR19 |
| CV7 | UX flow and list mode | Clear | BR25, BR31 to BR41; the design writes `ui.md`. No list |
| CV8 | Edge, failure, and abuse cases | Clear | table above |
| CV9 | Integrations and background work | Clear | no outside service; a cleanup job for ended sessions and links |
| CV10 | Non-functional, privacy, compliance | Clear | table above; no legal rule is implemented |
| CV11 | Impact on modules and the contract | Clear | first contract |
| CV12 | Terminology | Clear | new terms: Role (Peran), Access link (Tautan akses), Second factor (Verifikasi dua langkah) |
| CV13 | Completion signal | Clear | AC and AB rows |

## Clarifications

### Session 2026-12-31, sign-in screens

- Q: Scope? → A: the sign-in of both apps first; the page of the own Account is the next job (user)
- Q: Where does the WhatsApp link open? → A: one page in the employee app, then two buttons (user)
- Q: What opens after an HR sign-in with several Companies? → A: the last one of this browser (user)
- Q: What opens in a new browser for an Account with Company and Group rights? → A: the Group mode (user, 2027-01-01)
- Q: Invented data in `hris_core_dev`? → A: yes, with a command that refuses a database that is not local (user)
- Q: Recovery codes? → A: the person must tick that they are saved (user)
- Q: Name of the apps? → A: "HRIS" and "HRIS Karyawan", changeable by a setting (user)
- Q: Installable employee app? → A: now, the basics, without offline work (user)
- Q: Start page without modules? → A: a simple one, without a menu or invented numbers (user)
- ASSUMPTION: the first sign-in after a link asks for the name and the new password again → BR14 already says that a link signs nobody in
- Design review, 2026-12-31: a reload or a lost answer can lose the recovery codes → the job gets one small page more, "Kode Cadangan", that makes new ones. The rest
  of the page of the own Account stays a later job

### Session 2026-12-31

- Q: Scope of the first job? → A: API foundation and the sign-in API (user)
- Q: Second factor in the HR app? → A: required (user)
- Q: Session times? → A: HR 8 hours, 30 minutes idle; employee 30 days, 14 days idle (user)
- Q: Session times, changed later the same day → A: HR 12 hours with 30 minutes idle; employee stays signed in while the app is used, 30 days
  idle (user). This passes the 30 days of NIST AAL1; BR19, BR20, and the end by HR are the balance
- Q: Browser stays on a dead page at the end of a session? → A: must not happen (user). BR25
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
- Q: How does the name become the username? → A: Budi = BUD, Budi Santo = BUS; when taken, other letters of the name (user, 2026-12-31). Three or more words = first letters (proposal, accepted)
- Q: Rules of a password? → A: length, plus a capital letter, a digit, and a symbol, plus nothing easy to guess, and a meter (user, 2026-12-31). NIST SP 800-63B-4 advises against rules about character kinds; the owner chose them with this known
- Q: May it change? → A: yes, by the person and by an admin, still exactly three letters, unique; in the next job (user, 2026-12-31)
- Q: Who resets a lost second factor? → A: a person with a Group role, never for the own Account, with an audit entry (user)
- Q: A code at each HR sign-in on the same device? → A: no; a trusted device skips the code for 30 days (user, after the first Ready)
- Q: A role with all rights (`is_system`)? → A: yes, in the Group and in all Companies (user, 2026-12-31)
- Q: A second system holder, and the recovery of a locked one? → A: later, with the module for roles (user, 2026-12-31)
- ASSUMPTION: 10 attempts per name and client in 15 minutes (BR18), 5 codes per started sign-in (AB6), 1 minute for the change
  between the apps (AB9) → these values; the start bundle shows them
- Design, 2026-12-31: "closed at once" covers both apps (BR19), because the answer of the user named every session
- ASSUMPTION: ended sessions, links, and trusted devices are deleted 30 days after their end, challenges and handoff keys after 1 day → the start bundle shows it
- Build, 2026-12-31: an HR session whose roles are all gone still reaches the own Account (`/hr/session`, `/hr/account/*`), and nothing else
- Build, 2026-12-31: "end the other sessions" of the own Account keeps the trusted devices; the end by HR removes them
- ASSUMPTION: this job makes no operation that creates an Account or an Employee, except the first administrator → tests make them until the employee module

## Ready

Sign-in screens (BR25, BR31 to BR41): Ready 2026-12-31, user.

Sign-in API: Ready 2026-12-31, user; confirmed again the same day with BR23 and BR24 — the Definition of Ready holds (`feature-discovery` step 7).

## Open questions

- A second holder of the system role, and the recovery of a locked holder (BR30) — owner: user, blocks: the first release. Until then the only
  holder who loses the phone and the recovery codes is locked out. The same holds when the first activation link of `cmd/bootstrap` is lost
  or passes its 24 hours: the command does not run twice, so only SQL of the database owner helps
- Retention of an Account, an Employee, and sign-in logs after the employment ends — owner: user, blocks: the first deploy
