# Project adapter: HRIS web apps

This file is local to this repo (`SOURCE.md`). It wins over the upstream text of this skill.

Stack: TanStack Start, React 19, shadcn/ui on Radix, Tailwind 4. Shared UI: `packages/ui` (planned).

## 1. Who decides

1. `docs/DESIGN.md` (`DS-xxx`) wins on every point that it covers.
2. `frontend-design` picks the floorplan, the place of an action, the message channel, and the wording.
3. This skill answers what those two leave open. Typical cases: the parts of a floorplan, selection behavior, edit
   flows, unsaved data, long text, and keyboard details.
4. A conflict that §3 does not list is a question for the user. Then add the answer to `docs/DESIGN.md` or to §3.

Do not load this skill when `docs/DESIGN.md` and `frontend-design` answer the question. Terms come from
`docs/product-context.md`. Never copy a purchasing example or its English text into the product.

## 2. What to use and what to skip

| Upstream part | In this repo |
|---|---|
| `references/blueprints/`, `floorplans-and-layouts.md`, `page-catalog.md` | Use. Pick one floorplan of DS-F01 |
| `patterns-and-states.md`, `input-and-saving.md`, `accessibility-and-devices.md` | Use with §3 |
| `ux-writing.md`, `shared/ux-writing.md` | Background only. `frontend-design` owns the Indonesian text |
| `audit.md`, `checklist.md`, `ai-defaults.md` | Use for a UI review. Report the `DS-xxx` id when one exists |
| `web/responsive.md`, `mobile/layouts.md`, `mobile/actions.md` | Use for phone and tablet layouts: `employee-web` first, also `hr-web` |
| `mobile/guide.md` and the native Android checks | Later. Use them when the owner starts the native Android app (ADR 0005) |
| `stack-mapping.md`, `assets/shadcn/` | Read for the idea only. Build in `packages/ui` with the tokens of this repo |
| `css-kit.md`, `assets/*.css`, `assets/fiori-kit.js`, the Horizon theme | Skip. Never copy a theme or a CSS file into an app |
| `scripts/` | Skip. Do not run them. The browser checks are in `docs/testing/browser-ui.md` |
| `shared/workflow.md`, mockup steps, `workflow/lessons.md` | Skip. The flow, `design-board`, and `lessons-learned` own the process |
| Links to `references/docs/` and `references/mobile/docs/` | Not installed (`SOURCE.md`). Use the written guidance, or open the public SAP page of that topic |

## 3. Approved differences

`docs/DESIGN.md` decides these rows. Do not ask about them again.

| This skill says | This repo does |
|---|---|
| Horizon colors and the SAP font | The tokens of `docs/DESIGN.md` and Poppins (DS-T01) |
| Save first, Cancel last in the footer | "Batal", then the primary at the right (DS-B02) |
| Save is the emphasized button | Save uses the `success` variant and counts as the primary action (DS-B01) |
| Delete is never red | `destructive` for a destructive action, always behind `AlertDialog` (DS-B03, DS-O06) |
| Status is colored text with an icon, not a pill | A tinted badge that always has text (DS-C08, DS-A05) |
| No sheet for the details of an object | Create and edit use a right `Sheet` up to 8 fields; reading uses an object page (DS-F04) |
| One row action, no row menu | At most two buttons in a row, the rest in a menu (DS-G04) |
| Letterboxing when there is little content | Full width in `hr-web` (DS-L01); one column in `employee-web` (DS-EMP02) |
| Title case in English | The Indonesian case rules of DS-W02 |
| Message popover with a counter in the footer | The message at the field, plus an `Alert` above the save button (DS-O04) |
| A filter on a phone waits for "apply" | A filter applies at once and lives in the URL (DS-G01) |
| Layout ranges 600 and 1024 px | Tailwind `sm`, `md`, `lg`, `xl` (DS-L02) and the viewports of `docs/testing/browser-ui.md` |

## 4. Plan and report

- A UI task names `sap-fiori` in `REQUIRED SKILL` only when it needs an answer from this skill.
- The task report then ends with `Fiori differences: <new ones> | none`. The rows of §3 are not new.
