# UAT: the look of hr-web, the chart, and the rights dialog

Date: 2027-01-01 · Branch: `feature/group-company-setup` · Plan: [2027-01-01-screen-look](../plans/2027-01-01-screen-look.md)
Apps: hr-web
Result: passed, waits for the owner · Sign-off: pending

## Environment

- Database: `hris_core_dev_uat_look`, made from the seed · Redis index 8 · API 3230, hr-web 3201, production builds · MinIO 9000, bucket `hris-core-uat`
- Browser: live Orca browser · Viewports: 1440x900, 1280x800, 1280x600, 768x900, 390x800, 640x400
- Runner: claude:haiku, effort high, a new session for each run
- People of the seed: RUH (system administrator), MAP (Group role, HR of PT Contoh Dua), SAW and AGS (HR of PT Contoh Satu)

## 7a: scripted cases

| AC | App | Case | Result | Screenshot |
|---|---|---|---|---|
| auth AC60, L2, L14 | hr-web | F1: four menu entries, no "Role Grup"; the box of the Group lists its roles | passed | [png](2027-01-01-screen-look/c1-1440x900-bagan.png) |
| organization AC8, AC9, L10, L11 | hr-web | F2: search, counts, levels, a copy that changes the draft only, the question on Escape | passed | [png](2027-01-01-screen-look/F2f-copied-draft.png) |
| organization AC11, AC15, AB5 | hr-web | F3: add, rename, delete a Group role; one with people cannot be deleted; the system role has no action | passed | [png](2027-01-01-screen-look/F3a-panel.png) |
| organization AC5, AC13 | hr-web | F4, recheck 4: a right of a Jabatan is given and taken, with the question before the loss; the dialog closes after the save | passed | [png](2027-01-01-screen-look/c4-jabatan-panel-after.png) |
| organization AC19 | hr-web | F5: a Group admin cannot give a right that this person does not hold; the own role is text; without the right for the structure only the box of the Group shows | passed | [png](2027-01-01-screen-look/F5c-map-final-batas.png) |
| organization AC11, AC8 | hr-web | F6: Sari sees the own structure only | passed | [png](2027-01-01-screen-look/F6a-saw-structure.png) |
| company AC8 | hr-web | F7: upload of a logo; it shows on the page, in the list, and in the switcher (320 px); delete asks first | passed | [png](2027-01-01-screen-look/F7c-list.png) |
| organization AC3, L12 | hr-web | F8: order by button and by mouse, the message, the same order after a reload | passed | [png](2027-01-01-screen-look/F8b-saved.png) |
| L6 | hr-web | F9, recheck 5: search by real keys, totals stay, "n hasil" in a box with a hit | passed after the check of X3 | [png](2027-01-01-screen-look/c5-search-manager.png) |
| organization AC1, AC4, L8 | hr-web | F10: sub-division, Jabatan, rename, move, delete in the panel | passed | [png](2027-01-01-screen-look/F10b-sub-divisi.png) |
| L7, WCAG 1.4.10 | hr-web | F11, recheck 1, 3, 7: 1280, 768, 390 px, and 640x400 (a zoom of 200%) without a sideways scroll | passed after the fix of X6 | [png](2027-01-01-screen-look/c3-1280x600-dialog.png) |
| WCAG 2.1.1, 2.4.3 | hr-web | F12: chart, panel, and dialog with the keyboard; the focus comes back | passed | - |
| organization AC13 | hr-web | F13: a removed right closes the page at the next click | passed | [png](2027-01-01-screen-look/F13b-ags-no-access.png) |
| organization AC16 | hr-web | F14, recheck 6: a person with a Jabatan and a Group role in one sheet; the link shows once | passed | [png](2027-01-01-screen-look/c6-company-chosen.png) |
| FU10 | hr-web | F15: axe (WCAG 2.2 AA) finds nothing on six screens; no console error | passed | - |

Findings:

- X1: an extra right stays ticked with the level "Lihat" → rejected: an extra right needs "Lihat" only.
- X2 (low): "1 orang" broke into two lines → accepted: `695c1ca`.
- X3: no "n hasil" for the search "Satu" → rejected: the name of the Company is the hit, and it is marked. The search "Manager" shows the number.
- X4 (low): the chart is wider than 1280 px at 100% → rejected: "Pas Layar" and the scroll region.
- X5 (low): the rights dialog stayed open after a save → accepted: `f938f3e`.
- X6 (medium): the rights dialog had 80 px of content at 640x400 → accepted: `6aab324`, `1fca24f`; the recheck reaches everything.
- X7: "Halaman tidak ditemukan" after the last right is gone → rejected: S09.
- X8 (medium): the choice of a Company looked lost after a choice → accepted: `1081090`.
- X9: the page scrolls at 1280x800 and 1280x600 → rejected: the chart keeps at least 420 px.
- X10 (low): "Nama wajib diisi." shows when a person leaves the empty name for the Company → rejected: DS-O04, the field was left.
- From the check of the chart before: totals during a search, an empty Division, the hint of a parent, the sheet of a sub-division → accepted: `1a52288`, `8ea8a76`, `474a91b`, `ddfb089`. A jump to the tab of the positions, seen once, did not come back with real keys.

## Runs

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1 (lists) | 4424513 | 7 | 7 | 0, two findings fixed | 0 |
| 2 (chart) | b9a9432 | 7 of 11 | 7 | 0 | 4, moved to run 3 |
| 3 (all) | 934847a | 15 | 13 | 2 (X3, X6) | 0 |
| 4 (recheck) | 9397404 | 8 | 6 | 2, both rejected (X3, X9) | 0 |

## Evidence check

- [x] Each PNG of this folder was checked: no password, token, link, or real person.
- A one-time link and a used recovery code of invented people came into the tool output of a runner. The database is thrown away after the sign-off.
- Not verified in the browser: a real browser zoom (the size was emulated), a storage that is down, more than 10 Companies (component tests only), a phone.
