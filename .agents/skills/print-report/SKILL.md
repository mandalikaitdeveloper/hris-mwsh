---
name: print-report
description: 'Print or save as PDF, API and web apps: print data, print route, A4 layout, repeated headers, signature block, selected rows. Use for a print button, a list report, a letter, or a document of one record: "cetak", "print PDF", "laporan cetak", "tanda tangan di print".'
---

# Print and Report Output

A print is a normal page of the web app that the browser prints or saves as PDF. The API returns data, never HTML and never a
PDF. Rules: S01, S02, S09, S18, FS03, FS11, DS-P01, DS-P02.

**State on 2027-01-02:** the table report is built for the people and the Companies. `apps/hr-web/src/components/print/` holds the page, the channel, and the
buttons, `PrintTable` of `packages/ui` the table, and `src/app/(print)/` the routes. Copy from there. No document of one record exists yet. Fix this skill when the code differs.

## Two shapes

| Shape | Use for | Data |
|---|---|---|
| Table report | a list: all rows of the filter, or selected rows | `POST <base>/print` with the shared request (`../export-csv/references/table-report.md`) |
| Document | one record, for example a letter | the detail operation, or `GET <base>/{id}/print` when it needs its own fields or key |

A PDF that must be the same file for ever, that is signed digitally, or that is sent by mail needs a renderer on the server. That is a
new decision: ask the user.

## API

- A document that shows more than the detail page has its own key, `<module>:print`.
- The answer holds checked values only, for example the names of the signers. The browser never supplies them (FS09).
- Scope to the Company (S09), and to the own rows for `/me/*` (S05).
- Write an audit entry for a report with personal data (S02), without values (S28).

## Web app

- `hr-web`: a route `/c/$companyId/print/<what>`, or `/group/print/<what>`, in the group `(print)`: no sidebar, no top bar. The active Company is in the URL, so the
  header shows the right one.
- Open it from the click itself, before any `await`, or the browser blocks it. Say it when it was blocked:
  "Izinkan pop-up untuk mencetak."
- Open it with `noopener`. A page that shares its process with the opener can freeze the opener while the print dialog is open.
- Then `window.open` returns `null` in every case, so it does not tell you whether the tab opened. A plain link with
  `target="_blank"` avoids the question; prefer it when the request fits into the URL.
- A selection does not go into the URL. Send the `ids` over a `BroadcastChannel` with a random name in the URL hash, after the
  print tab says that it is ready. Never put them into `localStorage`. The print tab checks the request with a Zod schema. After 5 s without an answer it shows a text.
- Read the rows with a mutation, not a query: each call is a report with an audit entry, so nothing may repeat it by itself.
- The page loads its data, waits for `document.fonts.ready` and the images, then calls `window.print()` once. A visible "Cetak"
  button repeats it and is hidden in print.
- React escapes the text. Never build an HTML string (FS03).
- `employee-web`: printing from an installed phone app is weak. Offer "Bagikan" or a download, and design it with the user.

## Layout (DS-P01, DS-P02)

- `@page { size: A4; margin: 12mm }`. A list in landscape, a letter in portrait. Bind a named page to the root,
  `html:has(.print-sheet) { page: report }`. On an inner element the browser adds an empty page (tested).
- Grayscale: `@media print` sets the color variables to gray. `thead { display: table-header-group }` and `tr { break-inside: avoid }`. Zebra rows and strong borders.
- Header of a report: name and logo of the Company from data, title, filter in words, print time, and who printed it. A list has no work location, so its time is WIB (ADR 0014).
- Page number: `@page { @bottom-right { content: counter(page) " / " counter(pages) } }`. Chrome and Edge print it from version 131
  (<https://developer.chrome.com/blog/print-margins>). Another browser can leave it out, so the header also holds the title and the
  time.
- Numbers right, with tabular digits, never wrapped. An empty value is "—".
- A signature block stays on one page. The module design names its signers.
- Mask an identity number or a bank account unless the document needs it in full.

## Tests

- [ ] 1 row, one full page, several pages. The header repeats, and no row is cut.
- [ ] A long name wraps and moves no column off the page.
- [ ] Zero rows: "Tidak ada data untuk dicetak." Over the cap: the text of the table report.
- [ ] 401, 403, another Company. The page waits for its data before it prints.
- [ ] The report holds the rows of the filter, not one page, and the selection only when rows are selected.
- [ ] The Company in the header equals the Company of the data, with two tabs open for two Companies.
- [ ] A browser test replaces `window.print`, because the dialog blocks the tab.
