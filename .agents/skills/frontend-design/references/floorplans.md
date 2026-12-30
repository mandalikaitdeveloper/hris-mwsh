# Floorplans: choose the page type

A floorplan fixes the regions of a page and their order. Choose it before any component work. Rules: DS-F01 to DS-F06.
The page types follow common enterprise patterns
(<https://www.sap.com/design-system/fiori-design-web/>). The rules of `docs/DESIGN.md` win.

## Decision

Ask these questions in order. Stop at the first "yes".

| # | Question | Floorplan |
|---|---|---|
| 1 | Is it a sign-in, or a page before the session exists? | Sign-in |
| 2 | Is the task long or unfamiliar, with 3 to 8 ordered steps? | Wizard |
| 3 | Does the task begin with the exact code of one known object? | Initial page |
| 4 | Does the user open, create, or edit one object? | Object page, or a sheet (`object-and-form.md`) |
| 5 | Does the user process a small, predefined queue? | Worklist |
| 6 | Does the user find objects in a large set and act on them? | List |
| 7 | Does a role need an entry with content from several modules? | Overview |

Choose from the task at entry, not from the title. A screen named "Persetujuan" can be a search page or a queue.
A page with linked charts and drill-down is not covered. Ask the user before you design one.

## List

```text
Title + description                     [primary action, optional]
Tabs (optional)
Filter row: search + filters            [reset]
Toolbar: title, selection count, [Aksi]      [reload][columns][CSV][Cetak][Lainnya]
Table: header, rows, footer of the loading mode
```

- The title is the plural object and equals its sidebar entry.
- Choose filters from how a user finds a record. An employee is found by name or number, and narrowed by division.
- Use tabs for predefined views, such as a status. Remove a filter that a tab already applies.
- The identifier of the row links to the object page.
- After an edit, a row that no longer matches the filter disappears.
- EMP: rows or cards in one column. Each shows the date or name, the status, and at most two more facts.

## Worklist

```text
Title + description
Tabs with counts
Table
```

- It has no filter row. If the user needs several filters, the screen is a list.
- Tabs are categories of one data set: "Menunggu", "Selesai", "Semua". Show a count only when the API returns it.
- Show the evidence that decides the next item. Show a due date only when the workflow has one.
- After an item is processed, return to the list. Remove the item or move it to its tab, and show a toast.

## Object page

```text
Back link
Name or code + status                         [actions, at most one primary]
Key facts (label and value)
Section navigation (more than two sections)
Sections: one form or one table each
Footer (create and edit): Batal + finishing action
```

- The header stays visible. A new object shows "<Objek> Baru" until it has a name.
- Lead with the fact that decides the next step.
- Use tabs for a section with a long table, otherwise anchors.
- Show up to 20 rows of a table in a section. Above that, show 10 and "Lihat Semua".
- Reading, editing, and creating share one layout. Only the fields change from text to inputs.
- Sensitive values, such as an identity number or a salary, are masked until the user asks to see one. Showing it can
  need its own key and an audit entry (`docs/conventions/privacy.md`).

## Wizard

- Use 3 to 8 steps. Two steps are one form. A daily task is a form, not a wizard.
- Keep one title in all steps. Show the steps with `Stepper`.
- Validate a step before the user leaves it, and everything again on submit.
- The last step is a read-only summary with an edit link per section. Submit only there.
- Keep valid entries when the user goes back. Warn before a change deletes data of later steps.
- An import is a wizard with its own steps and a stored state (`import-pipeline`).

## Overview

- Use it with 3 or more cards from 2 or more modules. Otherwise the list of the module is the entry page.
- Order the cards by importance for the role. A card is read-only and links to its list.
- Do not load a card that the user may not see. Rules for metrics: `dashboard.md`.
- HR: an overview belongs to one Company. A Group page shows setup progress only, never operational numbers.

## Initial page

- Show one input, focused on load. Render the found object below it.
- When nothing matches, keep the typed code and clear the previous result with its actions.
- If the search can return several objects, use a list.

## Not planned

Do not build these without an approved design: saved views, server drafts, a three-column master and detail layout, tabs
for several open objects.
