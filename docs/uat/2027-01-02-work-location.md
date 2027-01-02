# UAT: work locations and their CSV import

Date: 2027-01-02 · Branch: `feature/work-location` · Plans: [module](../plans/2027-01-02-work-location.md), [import](../plans/2027-01-02-location-import.md)
Apps: hr-web
Result: passed · Sign-off: UAT ok, 2027-01-02

## Environment

- Database: `hris_core_dev_uat_work_location` (name checked) · Redis index 9
- API 3210, worker, hr-web 3211 (production build). A second pair 3212 and 3213 had no map style and a dead address service
- Browser: live Orca browser · Viewports: 1440x900, 1280x800, 1024x768, 390x844, touch: no
- Runner: haiku, effort high (live Orca browser); four testers, each with its own personas
- Real device: none
- Fixture accounts, invented: RUH (system role), SAW (PT Contoh Satu, all rights), RIK (PT Contoh Satu and PT Contoh Dua), AGS (no delete right, no import right), BUS (read only)

## 7a: scripted cases

AC4 and AC8 have no screen. Automatic tests prove them, and also AC20, AC24, AC28, and AC32.

| AC | App | Case | Result | Screenshot |
|---|---|---|---|---|
| list | hr-web | S1, S2, R7: 50, 100, 123 rows by scrolling; filters and sort in the address | passed | [png](2027-01-02-work-location/S1.png) |
| AC2 | hr-web | S4, G2: a used code in small letters is refused; another Company may use it | passed | [png](2027-01-02-work-location/S4.png) |
| AC3 | hr-web | S5: each empty required field has its message; "Tambah" stays disabled | passed | – |
| AC5, AC6 | hr-web | S6: latitude alone, radius 49, 1001, and 50 | passed | [png](2027-01-02-work-location/S6.png) |
| AC7, AC18, AC19 | hr-web | S3, R1: 55271 and Sosromenduran fill the postal code and WIB; one toast | passed | [png](2027-01-02-work-location/S3.png) |
| AC9 | hr-web | S7: WITA fills, WIB with its note stays after a reload | passed | [png](2027-01-02-work-location/S7.png) |
| AC10 | hr-web | S8: a point in Singapore is refused | passed | [png](2027-01-02-work-location/S8.png) |
| AC11 | hr-web | S9, G4: deactivate, list, activate, change | passed | [png](2027-01-02-work-location/S9.png) |
| AC12 | hr-web | S10, G4, G6: delete; no button without the right | passed | [png](2027-01-02-work-location/S10.png) |
| AC13, AC15 | hr-web | S11, F1: no search while typing, one request per press, "© OpenStreetMap" | passed | [png](2027-01-02-work-location/F1.png) |
| AC14 | hr-web | D1: dead map and dead address service; the Location is saved by hand | passed | [png](2027-01-02-work-location/D1.png) |
| AC16 | hr-web | G3: the setup step names PT Contoh Dua, then it is done | passed | [png](2027-01-02-work-location/G3.png) |
| AC17 | hr-web | S13: phone with 31 characters; an empty one | passed | – |
| AC21 | hr-web | I1, I2: a good file; one wrong row locks the file, the download has all rows | passed | [png](2027-01-02-work-location/I2.png) |
| AC22 | hr-web | I6, I7, J3, R3: both templates, the wrong template, other refused files | passed, finding U1 | [png](2027-01-02-work-location/J3.png) |
| AC23 | hr-web | J1, J2: two Companies; an unknown and an inactive Company lock the whole file | passed | [png](2027-01-02-work-location/J1.png) |
| AC25 | hr-web | I3: skip, then update; an empty cell keeps the stored value | passed | [png](2027-01-02-work-location/I3.png) |
| AC26 | hr-web | I4: an inactive Location locks "Perbarui" only | passed | [png](2027-01-02-work-location/I4.png) |
| AC27 | hr-web | I7: 501 rows, above 1 MB | passed, finding U1 | – |
| AC29, AC30, AC31 | hr-web | R5: position, refused permission, no position; the address fills after the second press only. The position was simulated | passed | [png](2027-01-02-work-location/R5.png) |
| AC1, AB1 | hr-web | S15, R6: pages and a Location of another Company give not found | passed | [png](2027-01-02-work-location/S15.png) |
| AB2 | hr-web | G5: two tabs; the draft stays, the save is refused | passed | [png](2027-01-02-work-location/G5.png) |
| AB7 | hr-web | J4: a run of the Company mode is not found in the Group mode | passed | [png](2027-01-02-work-location/J4.png) |
| AB8 | hr-web | J2: one reason for an unknown and an inactive Company | passed | [png](2027-01-02-work-location/J2.png) |
| AB9 | hr-web | I9: "Impor" in two tabs gives one import | passed | – |
| AB11 | hr-web | I5: a formula is escaped in the download; HTML stays text | passed | – |
| run | hr-web | I8, R4: reload during a run, a second import is refused, the page ends by itself | passed | [png](2027-01-02-work-location/R4.png) |
| rights | hr-web | G6, G7, G8, J5, R2: read only, no import right, direct addresses | passed | [png](2027-01-02-work-location/G8.png) |
| layout | hr-web | S16, F4, I10: no sideways scroll; G9: keyboard only | passed | [png](2027-01-02-work-location/F4.png) |

Findings:

- U1 (medium): a file above 1 MB is refused, but the earlier file stays chosen and can be checked → accepted: fixed in `c82daf5`
- U2 (low): eight reasons of a wrong row differ from the approved texts → accepted: fixed in `86fae25`
- U3 (low): the disabled button reads "Impor 0 Baris" → accepted: fixed in `c82daf5`

The testers reported three more failures. The orchestrator repeated or checked each one against the design, and none is a defect:
the sort works (R7), the submit button is disabled by design, and the address service has no result for one search text.

## 7b: exploratory run

Agent: claude:haiku, effort high, new session, prompt `.agents/prompt-uat-explore.md`, no diff given. It ran on `49ee66b`, the build with the fixes of U1 to U3.
Personas: RUH, SAW, BUS.

| AC/AB | Result |
|---|---|
| AC2, AC3, AC5, AC6, AC10 to AC13, AC15, AC17, AC19, AC20, AC22 to AC26, AC29 to AC31 | pass |
| AB1, AB2, AB7, AB8, AB9, AB11 | pass |
| AC7, AC9, AC18, AC21, AC27 | pass for the part that a screen can show; HTTP tests prove the refused direct requests |
| AC14, AC16 | not run by this agent; 7a proves them (D1, G3) |

Findings:

- X1 (medium by the agent, low by the orchestrator): the correction file writes `'-7,7926` and `'+62812…` with an apostrophe → rejected: the sign is the escape of S18. The import takes it off
  again, and the stored value is right. It also keeps a spreadsheet from changing the number: without it a `+` of a phone number is lost ([png](2027-01-02-work-location/X1.png))
- X2 (medium by the agent): a row without a postal code is wrong, but the form fills it → rejected: BR22, decided by the user
- X3 (low): the example of "Kode Perusahaan" is `PTA`, not a code of this Group → rejected: an example is no real code
- X4 (low): "Perbaiki: Kode Pos." without a message at the field → rejected: the field still had the focus. The message shows when the person leaves it (DS-O04, case S13)
- X5 (low): the badge keeps the old status while the banner of a change stands → rejected: the page changes nothing by itself while a form has changes
- X6 (low): the box "Wilayah" shows its hint again after a choice, and the choice stands below it → accepted by the user: the box names the choice ([png](2027-01-02-work-location/X6.png))

## Run 3: the fix of X6

Agent: claude:haiku, effort high, live Orca browser, persona SAW and BUS, build `5c189fe`.

| Case | Result | Screenshot |
|---|---|---|
| W1 to W3: the box names the village or the district; the search field opens empty; the same choice fills the postal code again | passed | [png](2027-01-02-work-location/W1.png) |
| W4, W5: the name holds after a save, a reload, Batal, and "Pakai Alamat Ini" | passed | – |
| W6: a long name is cut at 390 px, and the page does not scroll sideways | passed | [png](2027-01-02-work-location/W6.png) |
| W7: a file above 1 MB replaces the chosen one (U1), and a wrong row locks the button | passed | [png](2027-01-02-work-location/W7.png) |
| W8: a reader sees the region as text | passed | – |

## Runs

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1, 7a | 251403f | 52 | 52, with U1 to U3 as findings | 0 | 0 |
| 2, 7b | 49ee66b | 33 | 26, and 5 in part | 0 | 2 not run |
| 3, fix of X6 | 5c189fe | 8 | 8 | 0 | 0 |

## Evidence check

- [x] Each PNG was checked: no password, token, cookie, reset link, or real person is visible.
- [x] No trace, HTML report, or JSON file was committed or uploaded.
- Not verified: a file saved by Excel or Google Sheets, a drag from the file manager, an upload from a phone, a real device position, and a real refusal of the permission.
