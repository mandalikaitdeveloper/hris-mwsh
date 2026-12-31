# UAT: setup of the Group, the Companies, and the organization

Date: 2027-01-01 · Branch: `feature/group-company-setup` · Plan: [2026-12-31-group-setup](../plans/2026-12-31-group-setup.md)
Apps: hr-web; employee-web for the page of the access link only
Result: passed, waits for the owner · Sign-off: pending

## Environment

- Database: `hris_core_dev_uat_group_setup` (name checked in the start scripts), empty before `cmd/bootstrap` · Redis index 8
- API 3220, worker, hr-web 3221, employee-web 3222, production builds · MinIO 9000, bucket `hris-core-uat`
- Browser: live Orca browser · Viewports: 1280x800, 1440x900, touch: no (owner: hr-web on a desktop only)
- Runner: claude:haiku, effort high (live Orca browser)
- Real device: none
- Fixture accounts, made in the run: Rudi (system administrator), Sari (HR · Manager, PT Uji Satu), Rina (HR · Manager in both Companies), Budi (Gudang · Staff, later HR · Manager), Dewi (Gudang · Staff)

## 7a: scripted cases

| AC | App | Case | Result | Screenshot |
|---|---|---|---|---|
| company AC1 | hr-web | U1: the first administrator activates by the link, names the Group; switcher, breadcrumb, and step 1 follow | passed | [png](2027-01-01-group-setup/u1-group-start-name-1280.png) |
| company AC2 | hr-web | U2: the code `uja` beside `UJA` is refused at its field | passed | [png](2027-01-01-group-setup/u2-sheet-kode-taken-1280.png) |
| company AC4, organization AC11 | hr-web | U8: Sari sees PT Uji Satu only; the address of PT Uji Dua is the not-found page, `/group` is refused | passed | [png](2027-01-01-group-setup/u8-sari-group-refused-1280.png) |
| company AC5 | hr-web | U13: the deactivation closes PT Uji Satu at the next click of Sari; Rina works in PT Uji Dua meanwhile; the activation opens it again | passed | [png](2027-01-01-group-setup/u13-sari-after-deactivate-1280.png) |
| company AC7 | hr-web | U2, U4: a new Company gets its structure from the Group at once | passed | [png](2027-01-01-group-setup/u2-group-start-counts-1280.png) |
| company AC8 | hr-web | U3: `PUT` from the browser to the storage 200; the logo shows in the detail, the list, and the switcher (`naturalWidth` 320); a false image and one above 2 MB are refused and the old logo stays | passed | [png](2027-01-01-group-setup/u3-bad-bukan-gambar-1280.png) |
| organization AC1, AC2, AC4 | hr-web | U4: a cycle, a double name, and a double Jabatan are refused at their fields | passed | [png](2027-01-01-group-setup/u4-cycle-1280.png) |
| organization AC5 | hr-web | U5: levels, one tick, and the reason are stored and stay after a reload | passed | [png](2027-01-01-group-setup/u5-rights-filled-1280.png) |
| organization AC6, AC8, AC9 | hr-web | U9: no delete for Sari; the own Jabatan is text; a right that she lacks is disabled with its reason | passed | [png](2027-01-01-group-setup/u9-sari-gudang-staff-1280.png) |
| organization AC7, AC16 | hr-web | U7, U10: people with a Jabatan in one and in two Companies; the link shows once | passed | [png](2027-01-01-group-setup/u7-sari-link-dialog-hidden-1280.png) |
| organization AC10, AC15 | hr-web | U14: a Jabatan is replaced and taken; one that 3 people hold is not deleted | passed | [png](2027-01-01-group-setup/u14-delete-jabatan-refused-1280.png) |
| organization AC12 | hr-web | U11: Budi without a right gets no HR session | passed | [png](2027-01-01-group-setup/u11-cabut-dialog-1280.png) |
| organization AC14 | hr-web | U6: the structure and its rights are in PT Uji Dua after the copy | passed | [png](2027-01-01-group-setup/u6-copy-review-1280.png) |
| organization AC17 | hr-web | U8: the list of Sari shows Rina without a word about PT Uji Dua | passed | [png](2027-01-01-group-setup/u8-sari-people-1280.png) |
| organization AB8 | hr-web | U12: a link that was kept before a new right is refused like an unknown one; the old password works | passed | [png](2027-01-01-group-setup/u12-kept-submit-refused-1280.png) |
| FF08, DS-A07 | hr-web | U11: the question before removed rights; "Batal" keeps the draft and the focus is on the button | passed | [png](2027-01-01-group-setup/u11-cabut-dialog-1280.png) |
| BR22, BR25 of auth | hr-web | U15: the end of all access and the reset of the verification ask first and work | passed | [png](2027-01-01-group-setup/u15-reset-factor-dialog-1280.png) |
| DS-O04 | hr-web | U16: disabled while empty, wrong, and after the save; a double click sends one request on three forms | passed after the check of X-U16 | - |
| DS-M09 | hr-web | U17: the banner and the kept draft | passed | [png](2027-01-01-group-setup/u17-tabB-stale-1280.png) |
| FU10, FS14 | hr-web | U18, U19: Back shows no data; axe 4.14.1 (WCAG 2.2 AA) finds nothing on 14 screens; one `h1`, no console error, no sideways scroll | passed | [png](2027-01-01-group-setup/r1440-structure.png) |

Defects that the runner reported:

- X-U16 (low): no message at the field for a name of 101 characters → rejected: the message comes when the person leaves the field (DS-O04), and the runner stayed in it.
  The 7b run checks it with Tab.
- X-U19 (medium): the logo and the icon have an empty `alt` → rejected: both stand directly beside the name as text, so they are decorative (WCAG 1.1.1). axe agrees.
- O1 (low): "PT Uji Satu" and "PT Uji Dua" both have the initials "PU" → accepted: fixed in `e50d156`, "US" and "UD".
- O2: a person without a right reads "Nama pengguna atau kata sandi salah" → rejected: BR17 of `auth` gives one answer for each refusal.
- O3: a deactivated Company is "Halaman tidak ditemukan" → rejected: DS-HR06.

## 7b: exploratory run

Runner: claude:haiku, effort high, a new session without the code, the plan, or the reviews. Commit 19b23bf.

- Held: the message of a name with 101 characters after Tab (closes X-U16); the other tab goes to the sign-in page within a second without a click;
  the banner of a changed record without a save; AC9; AB1, AB3, AB5, and AB6 on the paths tried; a name with accents.
- X0 (high): the system administrator landed in a Company and found no Group mode → accepted: the owner changed BR34 on 2027-01-01. Fixed in `0f278a3`.
- X1 (low): the page of a foreign Company gives no reason → rejected: the 404 rule (S09) must not tell that the Company exists.
- X2 (medium): a searchable choice in a form does not open with the arrow keys → accepted: fixed in `bf37f34`.
- X3 (low): the code field keeps a refused code, and the message does not tell a used code from a wrong one → rejected: one answer for each refusal, and a typing error can be corrected.
- Not reached: the Group mode. The retest below covers it.

## Retest of the Group mode

Runner: claude:haiku, effort high, a new session. Commit d86ac32, database `hris_core_dev_uat_retest`, made from the seed. People: RUH, DEA, MAP, RIK, AGS, and a new person.

| Case | AC | Result | Screenshot |
|---|---|---|---|
| R1, R2: the Group mode opens in a new browser, then the last context; RIK gets a Company | auth AC60, AC47 | passed | - |
| R3: a choice in a form with Tab, the arrows, and Enter; no scroll | X2 | passed | [png](2027-01-01-group-setup/r3-keyboard-choice-1280.png) |
| R4: a Group admin gives a right with a reason; without the right the page is closed | organization AC18 | passed | - |
| R5: a right that the Group admin does not hold | organization AC19 | not tested: DEA holds each right. HTTP test only | - |
| R6: "Administrator Sistem" is not changed and not offered | AB5 | passed | - |
| R7: a link for a person with Company rights | AB7 | not tested: MAP has no right for links, so the button is hidden. HTTP test only | - |
| R8: a removed right closes the page at the next click | organization AC13 | passed | - |
| R9: a changed source asks for a new check, then the copy skips what exists | organization AC14 | passed | [png](2027-01-01-group-setup/r9-copy-stale-1280.png) |
| R10: a person with the right for people only | organization AC7 | passed | - |
| R11: the initials "CS", "CD", "ET" | O1 | passed | - |
| R12: Escape and "Batal" ask; the search text is gone after Back and a refresh | DS | passed, see F1 | - |

- F1 (medium): the search text of the people is not kept → rejected: it holds names, so it stays out of the URL (FS11, `ui.md` → List state).
- F2 (low): the field "Perusahaan" stays "Pilih perusahaan" after a choice → rejected: it adds one more Company, and each chosen one has its own block below.
- F3 (low): the link button is hidden without a reason → rejected: an action without its right is hidden.
- F4 (low): "Halaman tidak ditemukan" against "Anda tidak memiliki akses" → rejected: AGS lost the last right in the Company, so the Company is unknown to that person (S09).

## Run 4: the fixes of the QA findings

Runner: claude:haiku, effort high, a new session. Commit 2ac1642, ports 3230 and 3231, database `hris_core_dev_uat_retest`.

- Passed: AB7, a link for a person with Company rights is refused with its reason; the own Group role is text; each sheet and dialog that loads later opens on
  the first click with the focus inside and back; the copy steps; the toast after the first save; "PT Eks (Persero)" is "EK"; eight pages after a reload without an error.
- F5 (high): the upload of a logo failed → rejected as a defect: the local storage allows the origins of the ports 3201 and 3221 only, and this run used 3231. A
  preflight from each port proves it. The upload of this build is therefore not verified in the browser; the next run on 3221 MUST cover it.
- F6 (medium): no choices and no reason in a Group role → rejected: the person lacked "Atur hak akses", so the page is text. AC19 stays with its HTTP test.
- F7 (low): the first opening of "Tambah Jabatan" took 1.7 s once, then 0.5 s → accepted as known: the part loads on the first click.

## Runs

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1 (7a) | 19b23bf | 19 | 17 | 2, both rejected as defects | 0 |
| 2 (7b) | 19b23bf | exploratory | - | 2 findings fixed | - |
| 3 (retest) | d86ac32 | 12 | 10 | 0 | 2, HTTP tests only |
| 4 (QA fixes) | 2ac1642 | 16 | 14 | 0 | 2: the logo upload, AC19 |

## Evidence check

- [x] Each PNG was checked: no password, token, cookie, reset link, or real person is visible. The link in the dialog was hidden before the picture.
- [x] No trace, HTML report, or JSON file was committed or uploaded.
- Not verified in the browser: a storage that is down (company AC9), an answer that is lost, the refusal of AC19 (HTTP test exists), a phone, the provider IDCloudHost.
