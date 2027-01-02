# L006 — The fixed header of a table covered an open filter

Date: 2027-01-02 · Area: code · Source: browser · Status: active
Keywords: sticky, z-index, popover, isolate, stacking, table, header, select, combobox

## Symptom

On `/group/accounts` a click on an option of the "Perusahaan" filter did nothing. `document.elementFromPoint` gave the header of the table.

## Cause

The fixed header has `z-20` and the popover `z-10`. Nothing closed the stacking of the table, so both numbers were compared in the page.

## Rule

Put `isolate` on a box whose inner parts are sticky, and hit-test each popover that opens over it.

## Guard

`packages/ui/src/components/table.tsx` has `isolate` on its scroll box. `docs/DESIGN.md` (Data table) and `frontend-ui` → `references/data-table.md` hold the rule.

## Evidence

1039 tests of `hr-web` passed with the fault, because the test DOM has no layout. Only the run in a real browser showed it.
