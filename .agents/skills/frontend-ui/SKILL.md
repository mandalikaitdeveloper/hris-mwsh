---
name: frontend-ui
description: 'Build UI with packages/ui: shadcn/ui on Radix, Tailwind 4 tokens, app shells of hr-web and employee-web, DataTable, sheets, dialogs, badges, toasts, states, responsive, a11y. Use to build or restyle a page, table, or dialog: "rapikan tampilan", "bikin tabel".'
---

# Frontend: UI and Components

`docs/DESIGN.md` owns every visual rule (`DS-xxx`) and token. Read it before UI work and cite its IDs. The project skill
`frontend-design` picks the floorplan, the place of an action, the message channel, and the text. This skill builds it.

## Order of work

1. Read the screen in `ui.md`. When it has no floorplan, load `frontend-design` first (DS-F01).
2. Look for the component: `packages/ui`, then `src/components/` of the app, then the closest feature.
3. Build the states with the screen: loading, empty, error, no permission (DS-M08). `employee-web`: also no network (DS-EMP05).
4. Look at it in the browser at the sizes of `docs/testing/browser-ui.md`, with the keyboard only, and with an axe check.

## Where a component goes

| Component | Place |
|---|---|
| Primitive (button, sheet) and form field | `packages/ui/src/components/`, added when its first screen needs it |
| Composite that knows no feature (`DataTable`, `StatusBadge`, `FormAlert`, `DiscardDialog`) | `packages/ui/src/components/` |
| Shell, navigation, route error page | `src/components/layout/` of the app |
| Feature component | `src/features/<feature>/components/` |

A pattern that appears a second time moves up. One use stays local. A change in `packages/ui` reaches both apps: look at both.

## Add a primitive (DS-N04, DS-N05)

1. Take the source from the shadcn/ui registry (<https://ui.shadcn.com/docs/components>). The import is
   `import { Dialog } from "radix-ui"`: one package for all Radix parts.
2. Replace its colors with tokens. Set `rounded-md`. Remove arbitrary px sizes, a second shadow, and every `dark:` class: the
   light theme is the only one to build.
3. Merge classes with `cn()`. Never build a class name from pieces: Tailwind cannot see it.
4. Keep the focus ring, the title of a dialog or sheet, and the `aria-label` of an icon button.
5. Run `verify-greps.ts`. It checks `packages/ui` too.

Tailwind 4 has no config file. `packages/ui/src/styles.css` holds the tokens in `:root` and maps them in `@theme inline`. Each
app imports it and names its own sources: `@import "@hris/ui/styles.css"; @source "./";`.

## Component rules

- React patterns: `../frontend-dev-flow/references/react.md`.
- A trigger that renders another component uses `asChild`, for example `<Button asChild><Link to="/">...</Link></Button>`.
- `Button` has `type="button"` as its default. The submit button says `type="submit"`.
- A handler passed as `ref` lives at module scope. An inline one runs again on each render and steals the focus.
- **Focus after a change** (DS-A07): Radix knows only its own trigger, so `useReturnFocus` in `overlay.tsx` remembers the opener (without it
  the focus fell to the page: tested). After a delete the row is gone: move the focus to the table title (`tabIndex={-1}`). After a navigation, focus the `h1`: the router leaves it on
  `body` (tested).
- **Combobox and date** (DS-A09): `role="combobox"` with `aria-expanded` and `aria-activedescendant` comes from `Command`. A date field is
  a text field `31/01/2027` with a `Calendar` button beside it, never the calendar alone.
- **Animation**: `motion-safe:` on each class that moves (DS-A06).
- `AlertDialog` for a decision: a click outside does not close it. `Sheet` for a form (DS-F04).

## Shell of `hr-web` (DS-HR01 to DS-HR06)

| Part | Build |
|---|---|
| Frame | `(app)/route.tsx`: sidebar from `lg`, else a left `Sheet`; top bar; `main` scrolls |
| Navigation | one list of groups and items. Each item names its operation; `can(rights, operation)` hides it (`rbac`) |
| Active item | `Link` with `activeProps`, and `aria-current="page"` |
| Company switcher | a combobox that navigates. It holds no state of its own |
| Collapsed sidebar | a cookie that the server reads, so the first HTML has the right width |
| Object page | back link, sticky header with name, status, and actions, then sections (DS-F03) |

## Shell of `employee-web` (DS-EMP01 to DS-EMP10)

- Phone first: a column of at most 640px, targets of 44px, safe areas, and `dvh`.
- Cards or rows, not a `DataTable`.
- The strips for "Tidak ada koneksi." and "Versi baru tersedia." sit above the page (`pwa.md`).
- The navigation is an open decision. The design of the first screen proposes it.

## Sensitive value (FS16)

The API sends "•••• 1234". `SensitiveValue` of `packages/ui` shows it with "Tampilkan" and takes an `onReveal` callback. The callback calls
a POST server function for its own operation, and the API writes who looked, not the value. The value sits in `useState`
only: no query, no toast, no tab message. It goes away on "Sembunyikan", on `visibilitychange`, and on unmount. A print and an
export show the masked form, unless their own operation allows more. No web page can stop a screenshot: do not promise it.

## Data table

`references/data-table.md`. In short: one shared `DataTable` wraps TanStack Table 9. A feature gives columns, rows, and the
list state. The API sorts, filters, and pages (FU06). An app never uses the `Table` parts (grep 6y).

## Split a large component (FA08)

Split by responsibility, not by line count: a section with its own data, a repeated row, a dialog. Move logic that needs no
markup into a `.ts` file and test it there.

## Check

- [ ] `verify-greps.ts` has no hit.
- [ ] One primary action; "Batal" left of it; no error in a toast.
- [ ] The focus goes into a dialog and returns to the place that opened it.
- [ ] Long names, an empty list, and one row look right. Nothing scrolls sideways.
