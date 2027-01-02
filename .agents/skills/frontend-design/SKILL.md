---
name: frontend-design
description: 'Project skill for screen design in hr-web and employee-web, distinct from a plugin skill with the same name: floorplan, sheet or page, action and message placement, states, Indonesian UI text. Use before frontend-ui for "desain halaman", "wireframe", "empty state".'
---

# Screen Design

This is the design skill of this repo. A plugin may offer a skill with the same name for free visual design. Do not load
that one here: the look is decided in `docs/DESIGN.md`.

This skill decides **which pattern** a screen uses. `frontend-ui` decides **how to build it**. Load this one first.

**Authority.** `docs/DESIGN.md` holds the binding rules (`DS-xxx`). This skill explains them. When the two differ,
`docs/DESIGN.md` is right; fix this skill in the same change.

**Scope.** Both web apps. A row marked **HR** holds for `apps/hr-web`, a row marked **EMP** for `apps/employee-web`.
The frame and the sign-in screens exist; a new screen follows them. Icons: DS-N06, and one action keeps its icon of
`docs/modules/auth/ui.md` → Icons. Business rules stay in the API.

## Steps

State each decision in one line in the module `ui.md` or the plan mini.

1. **Name the task.** One sentence: who does what to which object, how often, and on which device.
2. **Name the app and the context.** HR: `company` or `group` (ADR 0008). A `group` screen needs a setup reason. EMP:
   the own rows only.
3. **Choose the floorplan** (`references/floorplans.md`, DS-F01). One per screen.
4. **Sheet or page** for create and edit: the test in `references/object-and-form.md` (DS-F04).
5. **Lay out the regions** around the facts that the user needs for the next decision. For a list, ask the loading mode
   (`AGENTS.md` → Open decisions).
6. **Place the actions** and choose at most one primary action (DS-B01 to DS-B06).
7. **Define the states:** empty cases, loading, error, no permission, busy, confirmation, lost answer (DS-M01 to
   DS-M11). EMP: also no network and a new version (DS-EMP05, DS-EMP06).
8. **Write the copy table** of `ui.md` with `references/ux-writing.md`: every title, button, message, and state. The user reviews it
   before the code (DS-W10).
9. **Map each part to a component** (`references/component-map.md`). A missing one follows DS-N04.
10. **Record it** in `docs/modules/<module>/ui.md` with a `wireframe` block (`module-documentation`). Render options with
    `design-board` when the user must compare.

A Fast change skips step 10. It follows the other steps for the part it touches and states them in the plan mini.

## Checklist

- [ ] App, context, and one floorplan are named; the regions follow its order (DS-F01 to DS-F03).
- [ ] Create and edit use a sheet or a page by the test (DS-F04).
- [ ] At most one primary action per page and dialog; finishing actions in the footer (DS-B01, DS-B02).
- [ ] Identifier first, alignment by data type, row actions last (DS-G02 to DS-G04).
- [ ] Every data region has its empty, loading, error, and no-permission state (DS-G06, DS-M08).
- [ ] The message channel fits the case. A lost answer is shown as uncertain (DS-M01, DS-M07).
- [ ] The UI text uses the standard verbs (DS-W01 to DS-W10), and the copy table is reviewed.
- [ ] HR: the active Company or "Grup" is visible; a Group action names its Companies (DS-HR01, DS-HR05).
- [ ] EMP: touch targets, safe areas, no network, new version (DS-EMP01 to DS-EMP10).
- [ ] The owner named a model screen: each behavior has a row (place, pointer, wheel, keyboard) and a browser check (L007).
- [ ] No personal data in a URL (FS11).

## References

| File | Read when |
|---|---|
| `references/floorplans.md` | You choose the page type or lay out its regions |
| `references/list-and-table.md` | Filters, tabs, toolbar, row actions, selection, columns, empty states |
| `references/object-and-form.md` | Sheet or page, form structure, control choice, validation, save, delete |
| `references/actions-and-messages.md` | Action placement, emphasis, message channel, busy states, confirmation |
| `references/dashboard.md` | Metrics, card order, and links of an overview page |
| `references/ux-writing.md` | Any Indonesian UI text |
| `references/component-map.md` | You need the component for a design concept |
