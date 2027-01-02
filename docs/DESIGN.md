---
name: HRIS Operational UI
description: >-
  Visual language of the HRIS web apps: operational blue, dense, flat, clear borders, on shadcn/ui.
  The tokens below mirror packages/ui/src/styles.css (light theme).
colors:
  background: "#F5F8FA"
  foreground: "#19293B"
  card: "#FFFFFF"
  card-foreground: "#19293B"
  popover: "#FFFFFF"
  popover-foreground: "#19293B"
  primary: "#416E8B"
  primary-foreground: "#FFFFFF"
  secondary: "#CBDAE6"
  secondary-foreground: "#19293B"
  muted: "#E8F0F5"
  muted-foreground: "#526B7C"
  accent: "#CBDAE6"
  accent-foreground: "#253E51"
  destructive: "#C0392B"
  destructive-foreground: "#FFFFFF"
  border: "#CBDAE6"
  input: "#608DAA"
  ring: "#608DAA"
  sidebar: "#19293B"
  sidebar-foreground: "#EDF4F8"
  sidebar-muted: "#A3ADB6"
  sidebar-accent: "#6F9FBC"
  success: "#167249"
  success-foreground: "#FFFFFF"
  warning: "#8A5900"
  warning-foreground: "#FFFFFF"
  info: "#416E8B"
  info-foreground: "#FFFFFF"
typography:
  fontFamily: Poppins
rounded:
  sm: 4px
  md: 6px
  lg: 8px
  full: 9999px
spacing:
  control-small: 32px
  control-filter: 36px
  control-default: 40px
  control-touch: 44px
  topbar: 56px
  sidebar: 256px
  sidebar-collapsed: 64px
---

# HRIS Design System

This file owns every UI rule and visual token of the web apps. `packages/ui`, `apps/hr-web`, and
`apps/employee-web` hold the parts that a screen needed so far. `packages/ui/src/styles.css` owns the token values; the front matter mirrors it. Change both in one commit.

Each rule has a stable ID (`DS-xxx`) that plans and reviews cite. **MUST** blocks a review. **SHOULD** needs a reason
to deviate. **[GATED]** marks a rule that `verify-greps.ts` checks. The skill `frontend-design` explains how to apply
the screen rules. The skill `frontend-ui` explains how to build them.

| Part | Applies to |
|---|---|
| Colors to Writing, Themes, Accessibility, Print | both apps, through `packages/ui` |
| Shell of `hr-web` (DS-HR) | `apps/hr-web`: full sidebar, for the desktop. The narrow layout stays simple and gets no QA run (owner, 2026-12-31) |
| Shell of `employee-web` (DS-EMP) | `apps/employee-web`: mobile-first PWA |

## Overview

The product is a daily work tool: tables, forms, and status. It is not a landing page.

- Operational blue for structure and the main action. Green, amber, and red carry status only.
- Dense: compact tables and forms, small bold labels, tabular digits. `employee-web` is roomier (DS-EMP03).
- Flat: borders and surfaces make the hierarchy, not shadows.
- Mobile-first styles and full width.
- One component layer: shadcn/ui on Radix, in `packages/ui`.
- The brand name and the logo are data of the deployment (DS-C03).

## Colors

| Role | Utility | Value |
|---|---|---|
| Canvas | `bg-background`, `text-foreground` | `#F5F8FA`, `#19293B` |
| Card, popover | `bg-card`, `bg-popover` | `#FFFFFF` |
| Main action | `bg-primary`, `text-primary-foreground` | `#416E8B`, `#FFFFFF` |
| Soft surface | `bg-secondary`, `bg-accent` | `#CBDAE6` |
| Text on accent | `text-accent-foreground` | `#253E51` |
| Quiet surface | `bg-muted`, `text-muted-foreground` | `#E8F0F5`, `#526B7C` |
| Border | `border-border` | `#CBDAE6` |
| Control border | `border-input` | `#608DAA` |
| Focus | `ring-ring`, `border-primary` | `#608DAA` |
| Band of the brand frame | `bg-band`, `text-band-foreground`, `text-band-muted` | `#253E51`, `#FFFFFF`, `#CBDAE6` |
| Behind a sheet or dialog | `bg-foreground/50` | `#19293B` at 50% |
| Sidebar | `bg-sidebar`, `text-sidebar-foreground` | `#19293B`, `#EDF4F8` |
| Sidebar, idle item and group label | `text-sidebar-muted` | `#A3ADB6` |
| Sidebar, active mark | `text-sidebar-accent`, `bg-sidebar-accent/15` | `#6F9FBC` |
| Success | `bg-success`, `text-success` | `#167249` |
| Warning | `bg-warning`, `text-warning` | `#8A5900` |
| Information | `bg-info`, `text-info` | `#416E8B` |
| Danger | `bg-destructive`, `text-destructive` | `#C0392B` |

The canvas has a faint blue glow at the top, from two radial gradients of `#6F9FBC` (14%) and `#416E8B` (8%).
`--shadow-card` and `--shadow-elevated` use `#19293B`:

```css
--shadow-card-value: 0 1px 2px rgba(25, 41, 59, 0.04), 0 4px 16px -8px rgba(25, 41, 59, 0.10);
--shadow-elevated-value: 0 2px 4px rgba(25, 41, 59, 0.06), 0 16px 40px -16px rgba(25, 41, 59, 0.22);
```

Contrast, calculated on 2026-12-30: each text and surface pair of the table is at least 4.5:1. The lowest is
`muted-foreground` on `muted`, 4.85:1. A status text on its own 10% tint over a card is at least 4.69:1. A test in
`packages/ui` MUST repeat this check.

- **DS-C01 [GATED]** MUST NOT use a named Tailwind palette (`slate-*`, `blue-*`, `red-*`, and so on).
- **DS-C02 [GATED]** MUST NOT write a color literal (hex, `rgb()`, `hsl()`, `oklch()`) in a component. Add a token to
  `styles.css` first.
- **DS-C03** MUST NOT put the name of a customer, Group, or Company in a token, a component name, or fixed text. The
  brand name and logo come from the deployment.
- **DS-C04** MUST pair a solid semantic surface with its own foreground: `bg-success text-success-foreground`.
- **DS-C05** Status meaning wins over brand color.
- **DS-C06 [GATED]** MUST NOT use `bg-black`. SHOULD NOT use `bg-white` or `text-white`: they block a later dark theme.
- **DS-C07** A tint uses the opacity of a token (`bg-primary/10`, `border-info/25`).
- **DS-C08** One semantic color has one meaning: negative `destructive`, critical `warning`, positive `success`,
  information `info`, neutral `muted`. One state per element. Never decorate with a status color.
- **DS-C10 [GATED]** MUST NOT put an opacity on a text color (`text-foreground/60`). Use `text-muted-foreground`, or
  `text-sidebar-muted` in the sidebar.

## Typography

Poppins is the font of all text, served from the app itself as WOFF2 with `font-display: swap`. Preload only the weight of body
text. Poppins has no digits of one width, so `tabular-nums` changes nothing in it. `font-mono` therefore maps to **Inter for the ten
digits** (`unicode-range: U+30-39`), then Poppins (ADR 0021).

The size of a text is a token, because the two apps are read at a different distance: a desk and a hand (owner, 2026-12-31). `packages/ui` uses the utility; the
`styles.css` of `employee-web` sets the larger values.

| Use | Utility | `hr-web` | `employee-web` |
|---|---|---|---|
| Page title | `text-2xl font-bold tracking-tight`; `hr-web` adds DS-T09 | 24px | 24px |
| Dialog, sheet, and card title | `text-title font-bold` | 16px | 18px |
| Body, button, alert, menu item, choice | `text-body` | 14px | 16px |
| Text in a field | `text-field` | 14px, 16px below `md` | 16px |
| Form label | `text-label font-medium text-foreground` | 13px, as written | 14px, as written |
| Help and message of a field, secondary line | `text-help` | 12px | 14px |
| List of the password rules under its field (owner, 2026-12-31) | `text-xs text-muted-foreground` | 12px | 12px |

| Use in a table or an overview (`hr-web`) | Class |
|---|---|
| Object page title | `text-lg font-bold md:text-2xl` |
| Main cell, other cell | `text-sm font-bold text-foreground`, `text-xs` |
| Table metadata | `text-[0.6875rem] text-muted-foreground` |
| KPI label, value | `text-[0.6875rem] font-black uppercase tracking-widest`, `text-2xl font-bold font-mono tabular-nums` |
| Status badge, table header | `text-[0.6875rem] font-black uppercase tracking-wider` |
| Sidebar item, group label | `text-[0.8125rem]`, `text-[0.6875rem] font-bold uppercase tracking-[0.2em]` |
| Number, code, money | `font-mono tabular-nums` |

- **DS-T01** MUST NOT use another font than Poppins for text and Inter for digits in a column (ADR 0021).
- **DS-T02** Numbers that the user compares in a column MUST be `font-mono tabular-nums` and right-aligned.
- **DS-T03** Dates, times, numbers, and money use the shared formatters of `packages/web-core` (FD08). A time of record shows its
  zone: "08.30 WITA".
- **DS-T04 [GATED]** MUST NOT set text below 11px in `hr-web` and `packages/ui`, or below 12px in `employee-web`, and MUST NOT use an `em` text size.

## Layout

- Page root: `flex w-full flex-col gap-5`.
- Main region: `flex-1 overflow-auto p-4 md:p-6`.
- Filter row: `flex flex-col gap-4 rounded-md border border-border bg-muted/50 p-4 md:flex-row md:items-center
  md:justify-between`. Controls: `h-9 text-xs bg-card`. The reset button shows only while a filter is active.
- Pages outside the shell (sign-in, code, setup, access link, no access, not found, error, change between the apps) use the brand frame `BrandFrame`
  (owner, 2026-12-31): a band in `bg-band` holds the logo, the page title, and one line below it; a white surface holds the content. On a phone the band
  is at the top and the surface has a rounded top edge. `hr-web` from `lg`: the band is the left panel and stays in place, the form is on the right, at
  most 420px wide. The sign-in page of `hr-web` greets in this panel. Each other page there puts its title and line directly above its content on the right, and the
  panel shows the logo with the name of the app, so a title is never far from its content. One `h1`, no icon tile beside it, no card around the form. The logo stands
  on the band without a frame of its own.

- **DS-L01** MUST NOT limit the page width (`max-w-* mx-auto` on the page root). Only dialogs, sheets, popovers, their
  forms, and the form of the brand frame have a limit. `employee-web`: DS-EMP02.
- **DS-L02** Mobile-first: base style for a small screen, then `sm`, `md`, `lg`, `xl`.
- **DS-L03** The mobile sidebar MUST be a `Sheet` with an `sr-only` title.
- **DS-L04** A top bar element that is not essential hides on a small screen. The active Company is essential.
- **DS-L05** The page MUST NOT scroll sideways. A wide table scrolls in its own container.
- **DS-L06** Sidebar groups follow the order of the work. At most one level below a group label. A group name is a word
  the user knows, not "Core" or "System". Own-account pages sit in the account menu.
- **DS-L07** Breakpoints: `md` from 768px, `lg` from 1024px, `xl` from 1280px. Form columns: 1 at base, up to 2 from
  `md`, up to 3 from `lg`. Page padding belongs to the shell.

## Elevation and shape

- **DS-E01** Flat by default: `border border-border` and a surface step (`bg-background` → `bg-card` → `bg-muted`).
- **DS-E02** Only `shadow-card` and `shadow-elevated`. MUST NOT write a literal shadow. The active sidebar item may use
  `shadow-[inset_2px_0_0_var(--sidebar-accent)]`.
- **DS-E03** Layers follow the primitives. MUST NOT raise a z-index by hand.
- **DS-E04** Elevation follows the container. Page content and tables are flat. A card that must lift uses
  `shadow-card`. Menus, popovers, toasts, dialogs, and sheets use `shadow-elevated` inside their primitive.
- **DS-S01 [GATED]** Radius comes from `--radius` (`hr-web` 6px, `employee-web` 12px): `rounded-md` for cards, inputs, and buttons, `rounded-full` for
  a badge, `rounded-t-sheet` (28px) only for the surface of the brand frame on a phone. MUST NOT use `rounded-xl` and up, or an arbitrary radius.

## Components

`packages/ui/src/components/` holds only the components that a screen uses. Add one when its first screen needs it.

| Need | Use |
|---|---|
| Button, link that acts | `Button` with `variant` and `size` |
| Text, number, long text | `Input`, `Textarea`; in a form their field wrappers |
| One of a few options | `RadioGroup`, `Select`; many options: combobox (`Popover` + `Command`) |
| On or off | `Checkbox` in a form, `Switch` when it applies at once |
| Date, range, month | `Calendar` in a `Popover` |
| Create or edit | `Sheet` |
| Decision | `AlertDialog` |
| Row menu | `DropdownMenu` |
| Data table | the shared `DataTable`: the form `list` for records, the form `plain` for a small fixed table. An app never uses the `Table` parts |
| Tabs | `Tabs`: an arrow key selects at once |
| Level of access | `LevelButtons`: one row, one Tab stop |
| Large form | `LargeDialog` (DS-F09) |
| Username, code | `CodeBadge`, `rounded-sm`: the exception to DS-S01 |
| Page title, list card | `PageTitle` (DS-T09), `ListCard` (DS-F07), both in the layout of `hr-web` |
| Status | `StatusBadge` |
| Key facts | `Card`, `InfoField` |
| Expand, steps, measured progress | `Collapsible`, `Stepper`, `Progress` |
| Result message | `toast.success` of `@hris/ui/toaster` |
| Loading | `Skeleton` |

`Button` sizes: `xs` 28px, `sm` 32px, `default` 40px, `lg` 44px, `icon` 32 × 32px. Variants: `default`, `outline`,
`secondary`, `ghost`, `link`, `success`, `info`, `warning`, `destructive`. A form field is 36px high; a stand-alone
`Input` is 40px. On a phone the text of a field is 16px, because iOS zooms into smaller text.

- **DS-N01** MUST NOT render a raw interactive element (`<button>`, `<input>`, `<select>`) in a feature or a route. It
  may appear only in a primitive of `packages/ui`.
- **DS-N02 [GATED]** MUST NOT use a native select, dialog, date, checkbox, radio, or range control, `<details>`,
  `<progress>`, `alert()`, `confirm()`, `prompt()`, a raw `<table>`, or `title=` as a tooltip. A form sets `noValidate`.
- **DS-N03** A file input is the one exception. Hide it and open it from a `Button` or a drop zone.
- **DS-N04** A component is missing: search `packages/ui`, then add it from the shadcn/ui registry and tune it to the
  tokens, then compose it from existing primitives. MUST NOT add another UI kit.
- **DS-N05** A new primitive uses semantic tokens, works with the keyboard, shows a focus ring, passes `className`
  through `cn()`, and holds no business logic.
- **DS-N06** Icons help the eye to find things (owner, 2026-12-31). They come from Lucide only, 16px in a control, 20px in a tile, with the color of the text beside
  them. Use one in: a sign-in or access field (at its start), each main and each secondary button (before the text; an arrow for "Lanjut" after it), a menu item, an `Alert`
  (by its tone), the title of a card, sheet, or dialog (in a tile of `bg-primary/10 text-primary`; not in the brand frame, where the logo has this place), and an empty state. One action has one icon in both apps. An icon beside a
  text is `aria-hidden`. A button has only an icon when the action is well known (DS-B05), for example the eye of a password. MUST NOT use an icon as the only sign of a state.

Shared patterns:

- Card: `rounded-md border border-border bg-card p-4`. The icon of a KPI sits on `bg-primary/10 text-primary`.
- Data table: header `sticky top-0 bg-muted text-muted-foreground px-4 py-3`, cells `px-4 py-3`, a border on each row
  and column, row hover `bg-background`, selected row `bg-muted`, a sort button in the header. A fixed cell needs an opaque background. The scroll
  box is at most `min(600px, 100dvh - 14rem)` high. The header stays visible in it. The box is `isolate`, so its fixed parts never cover a popover.
- Badge: `rounded-full border px-2 py-0.5` plus `border-success/25 bg-success/10 text-success` or the matching state of
  DS-C08. Neutral: `border-border bg-muted text-muted-foreground`.
- Sheet and dialog header: an icon in `rounded-md bg-primary/10 p-2.5 text-primary`, the title, and one line of help.
- Sheet: full width on a phone, 480 to 640px from `md`. Its body scrolls; header and footer stay.
- Dialog: `rounded-lg p-6`, at most 448px wide for a confirmation, with 16px free space at each side on a phone.

## Shell of `hr-web`

```text
┌───────────────┬──────────────────────────────────────────────────┐
│ logo  Brand   │ [≡] PT Contoh › Karyawan        [env] [account]  │ 56px
│ [Company   ▾] ├──────────────────────────────────────────────────┤
│ [Cari Menu  ] │ h1 Karyawan                   [+ Tambah Karyawan]│
│ GROUP LABEL   │ card: filter panel                               │
│ ▌ Karyawan    │ card: table, pager                               │
│   Divisi      │                                                  │
│ ───────────── │                                                  │
│ (AB) Account ▾│                                                  │
└───────────────┴──────────────────────────────────────────────────┘
```

- Frame: `flex h-dvh w-full overflow-hidden bg-background`. Sidebar `hidden shrink-0 lg:block`, `w-64`, or `w-16` when
  collapsed. ⌘B or Ctrl+B toggles it; the width changes in 200ms. The choice is a cookie, so the server renders the
  right width.
- Sidebar, top to bottom: brand row (`h-14`, logo 32px), Company switcher, menu search, groups (`overflow-y-auto`),
  account block with a border above it. Below `lg` the same sidebar opens in a left `Sheet`, 288px wide.
- Item: `flex items-center gap-3 rounded-md px-3 py-2 text-[13px]` with a 16px icon. Idle: `text-sidebar-muted
  hover:bg-sidebar-foreground/5 hover:text-sidebar-foreground`. Active: `bg-sidebar-accent/15
  text-sidebar-foreground font-semibold`, the icon in `text-sidebar-accent`, the inset line of DS-E02, and
  `aria-current="page"`.
- A collapsed sidebar shows icons with a `Tooltip`. A branch opens a flyout.
- Menu search opens with ⌘K or Ctrl+K. It lists only the pages that the user may open.
- Top bar: `h-14 border-b border-border bg-background/80 backdrop-blur-sm px-4 md:px-6`. Left: menu button, then the
  breadcrumb. Right: a badge of the environment outside production, then the account menu.

- **DS-HR01** The active context MUST stay visible on every page: the switcher in the sidebar and the first part of the
  breadcrumb. It shows the name of the Company, or "Grup".
- **DS-HR02** The switcher is a combobox with the Companies that the Account may use. "Grup" is a separate entry above
  the list, and shows only when the Account may use the Group mode. With one entry it is plain text, not a menu.
- **DS-HR03** The context lives in the URL: `/c/$companyId/...` or `/group/...` (ADR 0008). A switch is a navigation, so
  Back returns to the earlier Company, and two tabs can show two Companies. MUST NOT keep it in a store or a cookie that
  another tab reads. A cookie may remember the last context for the start page only.
- **DS-HR04** A switch opens the same list screen in the new context. It drops the object id, filters, search, sort, and
  page. When the target context has no such screen, it opens the first page that the user may open. An open form with
  changes asks first (DS-O05).
- **DS-HR05** In the Group mode the sidebar shows setup screens only, and the page shows a badge "Grup" beside its title.
  A Group action MUST name the Companies that it changes and their count before it runs.
- **DS-HR06** A Company in the URL that the Account may not use shows the not-found page with the switcher. It MUST NOT
  say whether the Company exists.

## Shell of `employee-web`

The app is a PWA for a phone, with attendance as its first purpose. It uses the same tokens and components. The Company
is not in the URL and has no switcher: the Employee of the session fixes it.

**Open: the exact navigation** (bottom bar, home screen, or both). The design of the first employee screen proposes it
with wireframes, and the user decides. The rules below hold for each choice.

- **DS-EMP01** Design at 360 × 800px first, then 390px, then wider. The main task of a screen MUST be reachable with one
  thumb and without sideways scroll.
- **DS-EMP02** The content column is at most 640px wide and centered on a larger screen. This is the exception to DS-L01.
- **DS-EMP03** A field and a main or secondary button are 52px high (`--control-touch`). Any other touch target is at least 44 × 44px, with 8px between two targets. Text is at least 12px, body text and
  fields 16px. A list uses cards or rows, not a `DataTable`.
- **DS-EMP04** The page sets `viewport-fit=cover`. A fixed header, bar, or button adds `env(safe-area-inset-*)`. Use
  `dvh`, not `vh`. The keyboard MUST NOT hide the field in use or the save button.
- **DS-EMP05** Without a network the app MUST say so in a lasting strip: "Tidak ada koneksi." An action that needs the
  server is not offered as if it worked. Nothing shows "tersimpan" before the server answers. Offline work, such as a
  stored clock-in, is an open decision.
- **DS-EMP06** A new version shows a strip: "Versi baru tersedia." with "Muat Ulang", also in `hr-web` (FA15). The app MUST NOT
  reload by itself, and never while a form has changes.
- **DS-EMP07** The install prompt SHOULD come after the first finished task, not on the first visit. It can be dismissed
  and stays available in the account page. iOS has no prompt, so show the steps "Bagikan" and "Tambah ke Layar Utama".
- **DS-EMP08** Ask for a device permission (location, camera, notification) only at the action that needs it, after one
  line that says why. A refusal has its own state with the next step. Which data the app may use is an open decision
  (`docs/conventions/privacy.md`).
- **DS-EMP09** Show the server time for anything that counts as a time of record. The clock of the phone is never shown
  as the recorded time.
- **DS-EMP10** The screen stays usable with a slow phone and network: a skeleton at once, no layout jump, and no
  decorative animation.

## Screens

- **DS-F01** Every screen MUST name one floorplan in the module `ui.md`: list, worklist, object page, wizard, overview,
  initial page, or sign-in. A Fast change states it in its plan mini.
- **DS-F02** A list shows, top to bottom: title with the create button at its right, optional tabs, filter row, table. A
  worklist has tabs with counts and no filter row.
- **DS-F03** An object page keeps one layout for reading, editing, and creating. Its header shows a back link, the name,
  the status, and the actions. It stays visible during scroll. A key-fact group shows at most 5 pairs.
- **DS-F04** Create and edit use a right `Sheet` when the form has at most 8 fields, one group, and no line items.
  Otherwise use an object page. A dialog is for a decision, not for a form.
- **DS-F05** A wizard has 3 to 8 steps and ends with a read-only summary. The user submits only there. An import confirms
  in its check step (`import-pipeline`).
- **DS-F06** Every page has one `h1`.
- **DS-F07** `hr-web`: a list is one card: the filter panel (`rounded-md border bg-muted/50 p-4`), a line, the toolbar, the table, and the pager. Tabs stand above the
  card (owner, 2027-01-01).
- **DS-F08** `hr-web`: a structure with parents is an organization chart with a panel per box. The chart is a nested `ul` of buttons. It has fold buttons with
  `aria-expanded`, zoom buttons, and a named scroll region that takes the arrow keys. A drag is never the only way. Below `md` an indented list
  replaces it (owner, 2027-01-01).
- **DS-F09** `hr-web`: the rights of a role open in a large dialog (at most 1024px wide, 90dvh high): a search, a module navigation, one row of level buttons
  per module, the extra rights as cards, and a line with the number of added and removed rights above the footer (owner, 2027-01-01).
- **DS-T09** `hr-web`: the page title is uppercase by CSS, with a gradient from `primary` to `primary` at 80%. Both ends keep 3:1 on the canvas (large text).
  A field label is `text-[0.6875rem] font-extrabold uppercase tracking-wide text-muted-foreground`. The text in the code stays in title case, so a
  screen reader reads words. `employee-web` keeps the plain title and label (owner, 2027-01-01).

### Lists

- **DS-G01** A filter applies at once. Filters, tab, sort, page, and rows per page live in the URL (FD04). A search text that can hold
  a name or an identity number does not (FS11). A list with many filters may group them in a dialog behind one button
  "Filter" with the count of active filters. That dialog applies on "Terapkan".
- **DS-G02** The identifier is the first data column, or the second one after a code. It is bold, always visible, and a link in `text-primary` when the
  record has a page.
- **DS-G03** Text, codes, and status align left. Numbers align right. A header aligns like its cells.
- **DS-G04** The last column of a list of records is "Detail": one arrow button with the name "Buka detail Budi Santoso" (owner, 2027-01-02). It opens the
  page of the record, or a sheet when the record has no page. The actions of the record are on that page. A list without a detail has an action column
  instead. Several actions go into one `DropdownMenu`, the main one first. A row shows at most two buttons. A destructive item is last, after a
  separator. Hide an action that the user cannot use. Exception: a list that the person puts in order shows "Naik" and "Turun" beside the menu. The columns use "Geser Kiri" and "Geser Kanan" in their header.
- **DS-G05** MUST NOT disable a row checkbox. Disable a bulk action when no selected row qualifies. A partial run warns
  first with the counts.
- **DS-G06** Each empty case has its own text: no record yet, no match, load failed, filter needed.

A `paged` list has a total and page numbers (ADR 0028, owner, 2027-01-02). The title of its toolbar holds the total: "Pengguna (45)". Its footer shows
"Menampilkan 1-20 dari 45", the rows per page (10, 20, 50, 100), "1 / 3", and four buttons: first, previous, next, last. Back in the browser returns to the page
before. An infinite list shows the loaded count only (ADR 0004).

The person arranges the columns in the header of the table: a drag moves a column, and its pin button offers "Pin Kiri", "Pin Kanan", "Lepas Pin",
"Geser Kiri", and "Geser Kanan". "Kolom" holds the order and the visibility. The checkbox, the columns up to the identifier, and "Detail" stay in place,
and a line in `primary` marks the edge of the fixed columns. During the drag the other columns make room.
A bar in the frame of the table scrolls the columns between the fixed ones, and the mouse can pull their cells. A value stays on one line (owner, 2027-01-02).

### Forms

- **DS-O01** The label sits above the field. The field component adds the required mark. One column on a phone and in a
  sheet.
- **DS-O02** Control by option count: radio up to 8, select 2 to 12, combobox above 12, server search above about 200. A
  switch applies at once; a checkbox saves with the form.
- **DS-O03** Hide a control the user can never use. Show a fixed value as text. Disable a control only when the way to
  enable it is clear.
- **DS-O04** The submit button MUST be disabled in four cases (owner, 2026-12-31): a required field is empty or a field has an error, an edit
  form has no change, the request runs, and the save succeeded and nothing changed since. The page always says why. A field shows its message when the
  person leaves it, and the message says how to fix it. One line above the button names the empty fields, "Lengkapi: Nama, Kode.", and the wrong ones,
  "Perbaiki: Email." An error from the
  server never locks the form: the change of that field opens the button again. The server still checks everything.
  Exception: the pages of the brand frame, such as the sign-in, disable the button only while the request runs and after the success. A
  browser can fill a password without telling the page. DS-M07 owns a lost answer.
- **DS-O05** A changed sheet or page form asks "Buang perubahan?" before it closes, with "Buang" and "Batal". No question
  when nothing changed.
- **DS-O06** A delete or an action that ends access goes through `AlertDialog` and names the object. MUST NOT promise an
  undo.

### Actions

- **DS-B01** At most one primary action per page and per dialog. The save button uses the `success` variant and counts as
  that action.
- **DS-B02** Finishing actions sit in the footer: "Batal", then the primary at the right. Page actions sit in the header
  at the right. Table actions sit in one toolbar above the table: title, selection count with "Batalkan Pilihan", and the menu "Aksi" for the
  selected rows at the left; reload, "Kolom", "CSV", "Cetak", and "Lainnya" at the right, in that order.
- **DS-B03** The variants `success`, `destructive`, and `warning` keep their meaning. A pair such as "Setujui" and "Tolak"
  has no other primary action beside it.
- **DS-B04** When space runs out, secondary actions move into a menu named "Lainnya".
- **DS-B05** An icon-only button serves only a well-known action. It has an `aria-label` and a `Tooltip`.
- **DS-B06** A view of deleted records offers only actions for deleted records: "Pulihkan" and, when the module allows
  it, "Hapus Permanen". It hides create, import, and export.

### Messages and states

- **DS-M01 [GATED]** Choose the channel by the case. Success: `toast.success`. Nothing changed: `toast.info`. A field
  problem: at the field. A failed save: an `Alert` directly above the submit button, which gets the focus. A page state:
  an `Alert` under the header. A decision: `AlertDialog`. MUST NOT use a toast for an error or a warning.
- **DS-M02** MUST NOT confirm a success with a dialog. Exception: a value shown once, such as recovery codes.
- **DS-M03** Confirm only what destroys saved data, ends access, or drops unsaved work.
- **DS-M04** A busy state covers only the region that waits. A skeleton shows at the first load. Later reads keep the old
  rows, dimmed. Never block the shell.
- **DS-M05** Work that can take more than 10 seconds runs in the worker. The page shows its progress, and the user may
  leave.
- **DS-M06** A field has one validation state at a time. A read-only field has none.
- **DS-M07** A save whose answer was lost shows an uncertain outcome, never a failure: "Status penyimpanan belum pasti",
  with "Kirim Ulang" (same `Idempotency-Key`) and "Periksa Data". The fields stay read-only until the answer is known.
- **DS-M08** Every data view handles loading (skeleton), empty (DS-G06), error (with "Coba Lagi"), and no permission.
- **DS-M09** When the record of an open form changed elsewhere, an `Alert` (`info`) shows above the form: "Data ini sudah
  berubah." with the button "Muat Ulang". It names no person, takes no focus, and is announced politely
  (`role="status"`). The draft stays until the user presses the button.
- **DS-M10** A failure in one section keeps the rest of the page: each section with its own data has its own error state, and each
  route has the error page inside the shell.
- **DS-M11** A bulk or import result names both counts, then lists each failed row with its reason and the next step. The rows that
  succeeded are not sent again.

### Writing

The standard with examples for each kind of screen: `frontend-design/references/ux-writing.md`.

- **DS-W01** One verb, one meaning: Buat (a document or process), Tambah (a master record or an item), Simpan (a change),
  Terapkan (settings, filters), Ajukan (start an approval), Hapus (a saved object), Keluarkan (a link or an unsaved
  line), Buang (unsaved changes), Batal (stop a dialog), Tutup (dismiss).
- **DS-W02** Title case for titles, tabs, menu items, buttons, labels, and column headers. Sentence case for messages,
  help, placeholders, empty states, and questions. An ellipsis marks wait text only.
- **DS-W03** An error says what happened and what to do. No code and no field name of the API; the start of the request id is allowed
  as "Kode bantuan". A toast names the object and the result, without "berhasil": "Divisi disimpan".
- **DS-W04** A confirmation asks the action as a question: "Hapus divisi Keuangan?" Its buttons are the verb and "Batal".
  The text below names the effect. An action that nobody can reverse ends with "Tindakan ini tidak dapat dibatalkan."
  A business cancellation uses "Batalkan <objek>" and "Kembali". MUST NOT use "Ya", "Tidak", "OK", or "Apakah Anda
  yakin". **[GATED]**
- **DS-W05** An empty state has a headline that names the object, one line, and an action when the user may act.
- **DS-W06** Formal, plain Indonesian in the spelling of EYD V. Address the person as "Anda". Use an Indonesian business word when
  one exists; the accepted loan words are a closed list. MUST NOT show a word of the technology: sesi, token, server, payload,
  null, sinkronisasi, "tidak valid", error 500. **[GATED]** in part.
- **DS-W07** One concept has one term, on every screen, in both apps, in an export, and in a print. It comes from
  `docs/product-context.md`.
- **DS-W08** Say the scope in words: the name of the Company, or "Grup" with the count of its Companies. A color or a place on the
  page is not enough.
- **DS-W09** Promise only what the system does. No "akan segera", no duration, and no "tersimpan" that the API did not confirm.
- **DS-W10** The user reviews the copy table of `ui.md` before the code. A changed sentence changes the table.

## Themes

The light theme is decided and is the only one to build. A dark theme is planned, not approved.

- No component names a theme, and no code adds a `dark` class or a theme switch before the owner approves it.
- DS-C01, DS-C02, DS-C04, and DS-C06 keep it cheap: a dark theme then only defines the same variables again.
- `color-scheme` is `light`. Print is always light.

## Accessibility

- **DS-A01** Text contrast is at least 4.5:1 (large text 3:1). The boundary of a control MUST reach 3:1. The `input`
  color has 3.57:1 on a card, 3.34:1 on the page, and 3.09:1 on `muted`. A field still has a visible label, and its
  error never depends on the border.
- **DS-A02** Every control works with the keyboard and shows a focus ring. The ring color has at least 3:1 on each surface (3.57 on a
  card, 3.09 on `muted`, 4.14 on the sidebar, 3.12 on the band). A focused field also changes its border to `primary`.
- **DS-A03** An icon button has an `aria-label`. A decorative icon is `aria-hidden`.
- **DS-A04** A dialog and a sheet have a title. It may be `sr-only`.
- **DS-A05** Color is never the only sign of a state. There is always a text.
- **DS-A06** Motion takes 100 to 200ms for a small interaction and at most 500ms for a panel. It respects
  `prefers-reduced-motion`.
- **DS-A07** The focus has a place after each change: a page → its `h1`; a closed sheet or dialog → the control that opened it; a
  deleted row → the table title; a failed save → the first wrong field, or the `Alert`.
- **DS-A08** Text at 200% and a width of 320px lose no content and no action (WCAG 1.4.4, 1.4.10). A sticky header or footer
  MUST NOT hide the focused field (2.4.11). Only a data table may scroll sideways.
- **DS-A09** A combobox and a date field work without a pointer: type to filter, arrows, Enter, Escape. A date can always be typed
  as `31/01/2027`.

## Print

- **DS-P01** A print layout is grayscale on A4: strong borders, a repeated table header, page numbers. A list prints in
  landscape with zebra rows. Literal black and white are allowed only in `packages/ui/src/components/print/` and
  `@media print`.
- **DS-P02** A signature block stays on one page. The module design names its signers; a component holds no job title.

## Checklist for a UI change

- [ ] The floorplan is in `ui.md`, with the app and, for `hr-web`, the context: `company` or `group`.
- [ ] Only semantic tokens; no native control.
- [ ] Loading, empty, error, and no-permission states exist.
- [ ] The copy table of `ui.md` is reviewed and equals the screen (DS-W10).
- [ ] `hr-web`: checked on a desktop only, at 1280px and 1440px, with the keyboard (owner, 2026-12-31).
- [ ] `employee-web`: checked at 360px and 390px, with touch, without a network, and with large text.

## Change a rule

1. Change the token in `styles.css` and in the front matter in one commit.
2. Give a new rule a new ID. Never use an old ID for another meaning.
3. Grep the ID and its key phrase in `.agents/` and `docs/`, and fix every hit in the same commit.
4. Write **[GATED]** only when a check enforces the rule.
