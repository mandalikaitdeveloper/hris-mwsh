# UAT: sign-in screens

Date: 2026-12-31 · Branch: `feature/sign-in-screens` · Plan: [2026-12-31-sign-in-screens](../plans/2026-12-31-sign-in-screens.md)
Apps: hr-web, employee-web
Result: passed · Sign-off: UAT ok, 2026-12-31

## Environment

- Database: `hris_core_dev_uat_sign_in` (name checked) · Redis index 8
- API 3220, hr-web 3221, employee-web 3222, built servers, no worker
- Browser: live Orca browser · Viewports: hr-web 1280x800 and 1440x900 (desktop only, owner rule); employee-web 390x844, 360x800, 320, 390x500, touch: yes
- Runner: haiku, effort high (live Orca browser)
- Real device: none
- Fixture accounts: the invented people of `cmd/seed`: system role, HR of one Company, HR of two Companies, Group only, employee only

## 7a: scripted cases

The screenshots stay outside the repository: some show a setup key or recovery codes of the test accounts.

| AC | App | Case | Result | Run |
|---|---|---|---|---|
| AC1, AC8 | employee-web | Email or username opens the start page without a code | passed | 1 |
| AC43 | both | Wrong password, and a right one without an HR role: one text, no cookie | passed | 1 |
| AC42 | both | A live session opens the start page instead of the sign-in | passed | 1, 7b |
| AC44, AC45, AB14 | employee-web | Access link: the token leaves the address, refused password, saved, used, expired, no token, lost answer | passed | 1, 3 |
| AC51, AB17 | both | Sign-out in one tab ends the others; Back shows no data; stores are empty | passed | 1, 3 |
| AC33 | both | An ended session says so at the next focus (focus event simulated in hr-web) | passed | 1 |
| AC54 | employee-web | Without a server: the offline page at `/` and `/login`, no name, no Company | passed | 4 |
| AB13, AB15 | both | Foreign redirect target and a forged change of the app | passed | 1 |
| AC6, AC46 | hr-web | Setup, ten recovery codes, the box is needed | passed | 1, 3 |
| AC4, AC5, AC7 | hr-web | Code, used code, recovery code twice | passed | 1 |
| AC29, AC30 | hr-web | Trusted device, other browser, removed device | passed | 1 |
| AC47, AC48 | hr-web | Last Company; a new browser opens the first one by name; a removed role | passed | 1 |
| AC49 | both | The buttons between the apps show only for the right people | passed | 1, 7b |
| AC11, AC50 | both | Change between the apps, code, and password after 8 hours | passed | 1 |
| AB16 | both | Another person in the same browser: each app shows only its own person; a change replaces the session | passed | 2 |
| AC34, AC35, AC52, AC53 | hr-web | Idle and fixed warnings, tabs, an old cookie gives the sign-in once | passed | 1 |
| AC58 | hr-web | New recovery codes; an old one is refused | passed | 1 |
| AC3, AC27 | both | `SAW` in capital and `bus` in small letters; the account menu shows SAW | passed | 4 |
| AC22, AC59 | employee-web | Six weak passwords are refused with their own reason, a strong one is saved and signs in; the meter in six states at 390 and 360 | passed | 5 |
| AC56, AC57 | both | Help text, brand in the frame | passed | 1, 3 |

## PWA checks (employee-web only)

- Manifest, icons, invitation for Android and iOS, dismissal that stays: pass
- Cache: static files, the offline page, and the public icon only: pass
- Offline page with a stopped server: pass. The offline emulation of the browser lets a reload through to the network, so it proves nothing here
- Installed app, a new version on a phone, a real Android phone or iPhone: not checked, no device

## 7b: exploratory run

Agent: haiku, new session, no diff given. Personas: HR of two Companies, system role. AC42, AC46, AC49, AC11 hold.

Findings of all runs:

- X1 (medium): Rina opens the employee app without a password → rejected: she is an Employee in the seed; the brief of the tester was wrong
- X2 (low): the region of the toasts has an English name → accepted: fixed in fd547c2. The library adds its hotkey to the name
- X3 (low): the Group page looks empty → rejected: the empty state shows ("Belum ada menu untuk Grup")
- F1 (owner): small text on a phone, weak look → accepted: text sizes per app (c95e812, 82e84e0) and the brand frame (43c82c9, d85f413, 55aafad, 7b05f8a)
- F2 (medium): 200% text widens the page at 320px → accepted: fixed in 0d38385, d3c5816
- F3 (medium): the offline page did not show at a reload → rejected: an effect of the emulation; proven in run 4 with a stopped server
- F4 (low): a new browser opens "PT Contoh Dua" first → rejected: BR34 takes the first one by name
- F5 (low): an unknown Company in the address left the last one in the sidebar; the search field had no text → accepted: b5a4eea
- F6 (low): focus ring 2.85:1 → accepted: d93c583, at least 3:1
- F7 (low): the logo broke without a network; old look of the offline page → accepted: 7b05f8a, 5c8ef54
- F8 (low): 200% text at 320px gives one word per line in the title; the page of a dead link has no button; the tab title stays during the recovery codes → rejected: readable, and the texts are those of the copy table
- F9 (owner): the text of the meter dropped below its line, the list of the rules was too big → accepted: b4c1e9b, 587c563
- F10 (medium): the meter said Kuat beside a refusal of the API → accepted: 179ff32

## Runs

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1 | 9874e8c | 29 | 22 | 3 | 4 |
| 2 | 55aafad | 3 groups: width, keyboard, change of the person | 3 | 0 | 0 |
| 3 | 7b05f8a | 10 flows, look of both apps | 9 | 1 (F3) | 0 |
| 4 | 6a058cf | 2 flows: new usernames, stopped server | 2 | 0 | 0 |
| 5 | d1237fe | 13 states and refusals of a new password | 13 | 0 | 0 |

## Evidence check

- [x] No screenshot is committed.
- [x] No trace, HTML report, or JSON file was committed or uploaded.
- Not verified: a real phone, a real screen reader, a real wake of a sleeping laptop, the installed app
