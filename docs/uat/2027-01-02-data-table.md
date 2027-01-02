# UAT: the shared data table

Date: 2027-01-02 · Branch: `feature/data-table` · Plan: [2027-01-02-data-table](../plans/2027-01-02-data-table.md)
Apps: hr-web
Result: passed · Sign-off: Owner, 2027-01-02

## Environment

- Database: `hris_core_dev_uat_data_table` (name checked in the start script), 47 invented people and 3 Companies · Redis index 9
- API 3210, hr-web 3211, production builds
- Browser: live Orca browser. The print ran in Playwright Chromium 1208, headless, because the print dialog of the system stops the live tab
- Viewports: 1440x900, 1280x800, and 700x800 only to make the columns wider than the box. Touch: no (owner: hr-web on a desktop only)
- Runner: claude:haiku, effort high
- Real device: none
- Fixture accounts: Dewi (Group, all rights), Sari (PT Contoh Satu, may export), Agus (PT Contoh Satu, may not export), Maya (PT Contoh Dua and a Group role)

## 7a: scripted cases

The rows say 45 people. The fixture has 47 in the Group and 44 in PT Contoh Satu.

| AC | App | Case | Result | Screenshot |
|---|---|---|---|---|
| AC1 | hr-web | the rule script finds no `Table` part in a feature | passed (script) | - |
| AC2 | hr-web | the toolbar shows the total, reload, and "Kolom"; the username stands below the name; no sideways scroll of the page | passed | [1440](2027-01-02-data-table/n1-people-1440.png), [1280](2027-01-02-data-table/n1-people-1280.png) |
| AC3, AC4 | hr-web | a hidden column stays hidden after a reload; the reset shows it; "Nama" is fixed | passed | [png](2027-01-02-data-table/n5-hidden.png) |
| AC5 | hr-web | the arrow opens the page of the person; Back returns to the same page of the list | passed | [png](2027-01-02-data-table/ac5-detail.png) |
| AC6 | hr-web | the sort goes down over three pages | passed | [png](2027-01-02-data-table/n2-sort.png) |
| AC7 | API | an unknown sort key gives 422 | passed (HTTP test) | - |
| AC8, AC10 | hr-web | "Menampilkan 41-47 dari 47" and "3 / 3"; 50 rows show all people | passed | [png](2027-01-02-data-table/n3-last-page.png) |
| AC9 | hr-web | page 9 shows a text and the way to page 1 | passed | [png](2027-01-02-data-table/n3-page-gone.png) |
| AC11 | hr-web | the selection stays on page 2 and goes with a new filter | passed | [png](2027-01-02-data-table/n4-selected.png) |
| AC12 | hr-web | Agus sees no "CSV", "Cetak", or checkbox; the print page refuses him. 403: HTTP test | passed | [png](2027-01-02-data-table/ac12-no-export.png) |
| AC13 | hr-web | a CSV of all rows and of 2 rows; the username and the name are two columns | passed | - |
| AC14 | hr-web | one audit entry for each report with the count, without a name or a search text | passed (database) | - |
| AC15 | hr-web | 5 001 rows are refused with the count and the cap | passed | [png](2027-01-02-data-table/ac15-cap.png) |
| AC16, AB1 | hr-web | the Group CSV has 47 rows; Maya sees 2 people of her Company, and the address of the other one is not found | passed | [png](2027-01-02-data-table/ac16-other-company.png) |
| AB5 | hr-web | the 11th report in a minute is refused | passed | [png](2027-01-02-data-table/ab5-limit.png) |
| Print | hr-web | 44 rows on 3 pages of A4 landscape; the header repeats; no row is cut; `window.print` runs once; no name in the address | passed | [png](2027-01-02-data-table/pr1-print.png) |
| Print | hr-web | the filter in words; the selected rows; the columns and their order as on the screen | passed | [png](2027-01-02-data-table/pr3-filter.png) |
| Print | hr-web | without its list, the print tab shows a text and no data | passed | [png](2027-01-02-data-table/pr4-no-list.png) |
| T11 | hr-web | a header drag moves the other columns at once; both names stay readable | passed | [png](2027-01-02-data-table/n6-drag.png) |
| T11 | hr-web | the pin menu: left, right, off, and one place to a side | passed | [menu](2027-01-02-data-table/r7-pin-menu.png), [left](2027-01-02-data-table/n7-pin-left.png) |
| T11 | hr-web | the bar stands between the fixed columns; it takes the buttons, the keys, a drag, and the wheel; the mouse pulls the cells | passed | [png](2027-01-02-data-table/n8-bar.png) |
| Error | hr-web | a lost connection keeps the old rows and offers "Coba Lagi" | passed | [png](2027-01-02-data-table/er-error.png) |
| Keyboard, axe | hr-web | each control has a visible focus; the pin menu gives the focus back; axe 4.14.1 finds no violation at rest, with the menu, and with the bar | passed | - |
| Companies | hr-web | the same table with sort and detail | passed | [png](2027-01-02-data-table/n11-companies.png) |

Pictures with the column "Nama Pengguna" come from run 1, before the owner asked for one column.

Defects that the runners reported:

- D1 (medium): the first print after a move in the panel "Kolom" has no data → rejected: it needs a click less than 50 ms after the drop. The drag library blocks
  clicks for that time. With a pause of 300 ms, 4 of 4 prints work.
- D2 (medium): the keys do not move a column in the panel → rejected: the script sent the keys without a pause. With 100 ms between them the column moves.
- D3 (low): the text for a refused pin names other pins when there are none → accepted: "Ruang tabel tidak cukup. Lebarkan jendela atau lepas pin lain."
- D4 (medium): a header name is hidden during a drag, and the bar is 8 px too wide → accepted: fixed in `98cb4b1`.

## 7b: exploratory run

Runner: claude:haiku, effort high, a new session without the code, the plan, or the reviews. Commit `98cb4b1`.

- Held: AC2 to AC6, AC8 to AC11, AC13, AC16, AB5, AB6. The interface has no way to try AC1, AC7, AC14, AC15, AB3, AB4, and AB7: HTTP tests cover them.
- X1 (medium): a reload drops the search text → rejected: it holds names, so it stays out of the URL (FS11).
- X2 (medium): "Reset ke Default" keeps the order of the columns → rejected: not repeated in the browser with the same steps. A test now holds the order and the pins.
- X3 (medium): the handle takes no key → rejected: Space lifts the column first, as its hint for a screen reader says. See D2.
- X4 (low): the not-found page answers 200 → not part of this change. Reported to the owner.
- X5, X10 (low): a Group administrator without a Jabatan opens no Company, and two people have no Company → rejected: ADR 0008 and the fixture.
- X6, X7 (low): page 1 000 000 goes to page 1, page 9 shows a text → rejected: the address allows a fixed range, and BR7 asks for the text.
- X8 (low): "development" and "Default" → rejected: the badge shows the environment only outside production; "Reset ke Default" is approved copy.
- X9 (low): the name and the arrow open the same page → rejected: the owner asked for the column "Detail" (DS-G04).

## Runs

| Run | Commit | Cases | Passed | Failed | Untraced |
|---|---|---|---|---|---|
| 1 | ba007c0 | 29 | 24 | 0 | 5 (print, no answer from the tab) |
| 2 | T11 before its commit | 8 | 6 | 2 (D4) | 0 |
| 3 | 98cb4b1 | 18 | 18 | 0 | 0 |

## Evidence check

- [x] Each PNG was checked: no password, token, cookie, reset link, or real person is visible.
- [x] No trace, HTML report, or JSON file was committed or uploaded.
- Not verified: the print dialog of the system, a screen reader, Safari, and Firefox. The console of the live browser recorded nothing, so "no console error"
  holds for the headless runs only. The text of D3 has a component test, not a picture.
