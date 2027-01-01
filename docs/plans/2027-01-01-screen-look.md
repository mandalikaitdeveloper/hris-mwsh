# Plan: the look of hr-web and the screens of the structure

Date: 2027-01-01 · Branch: `feature/group-company-setup` (flow §2.0) · Tier: Standard
Modules: [organization](../modules/organization/README.md), [company](../modules/company/README.md), [auth](../modules/auth/README.md) · Apps: `hr-web`

## Change brief

The owner wants another concept for the screens of `hr-web` (2027-01-01). The merge of the branch waits for it.

- The structure is an organization chart. Positions are a tab of the same page.
- A Division and a Jabatan open in a panel. The rights open in a large dialog.
- Page titles, the menu, list pages, and field labels get the look of the mock-up that the owner approves.
- Non-goals: the API, the rights rules, the switcher, `employee-web`, a sort of the lists (it needs an API change), a search of the menu.

## Design

| Id | Part | New behavior |
|---|---|---|
| L1 | Page title | uppercase, bold, a gradient from `primary` to `primary` at 80%; the last color keeps 3:1 on the canvas (large text). One shared component in `hr-web` |
| L2 | Menu | groups with a label. Group: UTAMA (Beranda, Perusahaan), ORGANISASI (Struktur Organisasi), AKSES (Pengguna). Company: UTAMA (Beranda, Profil Perusahaan), ORGANISASI, AKSES (Pengguna). A label without a visible entry hides. "Posisi" leaves the menu. The foot shows the name and the username |
| L3 | List page | one card: a filter panel, a line, the table, the pager. The username and the code are small code badges |
| L4 | Field label | 11 px, extra bold, uppercase, `muted-foreground`, the star in `destructive`. A token that `hr-web` sets; `employee-web` keeps its labels |
| L5 | Structure | tabs "Bagan" and "Posisi & Urutan". The tab, the open Division, and the open Jabatan are URL state (`tab`, `division`, `role`), so Back and a shared address work. The tab of the positions shows in the Group mode only |
| L6 | Chart | boxes with lines from the parent; a box has the name, the number of its own Jabatan, the sum of their `people_count`, and each Jabatan with its number of people. The sum counts the own Jabatan only, not the Divisions below, and the browser adds it up from the loaded structure. A folded box says how many Divisions it hides. "Lipat Semua", fold per box, zoom 50% to 150%, "Pas Layar", drag of the background. A search marks the hits and shows their parents |
| L7 | Chart, access | a nested `ul` of plain buttons, not an ARIA tree: Tab goes from a parent to its Jabatan and then to its children. A fold button has `aria-expanded`. The scroll region has a name and the focus, and the arrow keys scroll it; zoom has buttons, so no action needs a drag. A panel takes the focus and gives it back to the button that opened it. Below 768 px, and so at a browser zoom of 200% on 1280 px, the indented list of today replaces the chart; it works at 320 px without a sideways scroll |
| L8 | Division panel | name and parent in one form, the Jabatan of the Division, "Tambah Jabatan", "Tambah Sub-divisi", "Hapus Divisi" with the reason when it is not possible |
| L9 | Jabatan panel | Position, order, number of people; a summary of the rights; the first 20 holders; "Atur Hak Akses", "Salin dari Jabatan Lain", "Hapus Jabatan" |
| L10 | Rights dialog | a search, a module navigation with counts, per module the levels as one row of buttons and the extra rights as cards, a line "+n ditambahkan, −n dicabut", the reason, "Simpan Hak Akses". The same dialog serves a Group role, opened from its row |
| L11 | Copy in the dialog | "Salin dari Jabatan Lain" loads the rights of another Jabatan of the same Company into the draft. A right that the actor may not give stays as it is and is named. Nothing is saved before "Simpan Hak Akses". Sources: the Jabatan of the loaded structure, then `GET …/roles/{id}` of the mode; for a Group role `GET /hr/group/roles` and `GET /hr/group/roles/{id}`, never across the modes. Merge: a right that is `grantable` for the actor takes the value of the source; each other right keeps the value of the target. The own Jabatan, the own Group role, and the system role have no copy and no save. The save is the `PUT …/keys` of today with the reason, the version, and the question before removed rights |
| L12 | Positions | the order changes by drag, by keyboard, and with "Naik" and "Turun". It needs `@dnd-kit/core` and `@dnd-kit/sortable`, which load with the tab only. "Naik" and "Turun" stay, so a drag is never the only way (WCAG 2.5.7) |
| L13 | Chart of the Group | the Group mode shows one chart: the Group, each active Company, its Divisions, and their Jabatan (owner). The choice "Semua Perusahaan" is the default, and one Company filters the chart (`company` in the URL). Each Company loads with its own `GET /hr/group/companies/{company_id}/organization`, at most 4 at once; its box has a skeleton, and an error with "Coba Lagi" stays inside its box. With more than 10 Companies each starts folded and loads when it opens or when a search starts. A Company box opens a panel with "Tambah Divisi", "Salin dari Perusahaan Lain", and the way to its page |
| L14 | Group roles in the chart | the menu has no entry "Role Grup": an own entry raises a question that the chart answers (owner, 2027-01-01). The box of the Group lists its roles as a Division lists its Jabatan, each with its number of people. A role opens the rights dialog. The box opens the panel "Grup" with the roles, "Tambah Role Grup", "Ubah Nama", and "Hapus". The route `/group/roles` goes away. The page opens with the read right for the structure or for the Group roles, and shows only the part of the right that the person holds. The rights and the API do not change |

What stays: each rule of `docs/modules/organization/README.md`; the reason; the question before removed rights; the own Jabatan as text; the banner of a changed
record; the copy wizard; the draft question; DS-O04. The pages `/…/organization/roles/$roleId`, `/group/roles/$roleId`, and `/group/positions` go away without a redirect: the branch was never merged or released. Their address shows the not-found page. A reload, Back, and a copied address of an open panel work through the URL state.
A link to a holder opens the page of the person.

T1 replaces these rules of `docs/DESIGN.md`: DS-W02 (title case) for page titles and field labels, which use CSS `uppercase` so that the text itself stays in title
case for a screen reader; the row "Field label" of Typography; the floorplan of a list (one card); DS-L06 (menu groups); and the floorplan of the rights (dialog, not a page).

Accessibility wins over the look: borders of fields keep 3:1, no text is below 11 px, and a target has at least 24 px. A test calculates the contrast of the label and of both ends of the title gradient.

Coverage: CV7 Clear (mock-up, owner), CV4 and CV8 Clear (rules unchanged), CV9 N/A, CV10 N/A.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | docs | docs | `docs/DESIGN.md`, `docs/modules/organization/README.md`, `docs/modules/organization/ui.md`, `docs/modules/company/ui.md`, `docs/modules/auth/ui.md` | `module-documentation`, `frontend-design` | DS-F01, DS-W10 | `bun run check:refs` | – |
| T2 | fe-a | shared components | `packages/ui/src/`, `packages/ui/test/`: label token, tabs, level buttons, large dialog, code badge, wide sheet | `frontend-ui`, `frontend-testing` | FU01, FU02, FU05, FU10 | `bun run --cwd packages/ui test`: names, keys, and contrast (fails first) | T1 |
| T3 | fe-a | shell and lists | `apps/hr-web/src/components/layout/`, features `company` and `account` | `frontend-ui`, `frontend-design`, `frontend-testing` | FU04, FU11, DS-HR01 to DS-HR05 | `bun run --cwd apps/hr-web test src/components src/features/company src/features/account`: an empty group hides (fails first); every existing test of access links, the end of access, the reset of the verification, and the status stays green; `visual: lists` | T2 |
| T4 | fe-b | chart, panels, positions | feature `organization` and its routes, `apps/hr-web/package.json` | `frontend-route`, `frontend-ui`, `frontend-forms`, `frontend-testing` | FD04, FD11, FF08, FU05, FA16 | `bun run --cwd apps/hr-web test src/features/organization`: fold, search, sums, URL state with Back and reload, focus into and out of a panel, order of Tab, `aria-expanded`, the arrow keys in the region, a Company that fails alone, the limit of 4 requests, the copy wizard, the move of a Position without a drag (fails first); in the browser: 320 px and a zoom of 200% without a sideways scroll of the page; `visual: structure` | T2 |
| T5 | fe-b | rights dialog | feature `organization`: rights of a Jabatan and of a Group role, copy into the draft | `frontend-forms`, `rbac`, `frontend-testing` | FS09, FS12, FD11, FU05 | the same tests: levels; a right that cannot be given keeps its value after a copy; own and system role without a save; the reason; the question before removed rights; counts; lost answer (fails first); `visual: rights` | T4 |

Notes:

- N1: T2 merges first. Then T3 and T4 run in two worktrees. T4 owns the feature `organization`, T3 everything else in `hr-web`.
- N2: T3 changes the menu. T4 changes the routes, and it removes the entry "Posisi" with its route.
- N3: Every page stays below 300 KB (FA16). The chart, the panels, the dialog, and the drag load when they are needed.
- N4: An existing test changes only where the element that it finds moved. Each rule that a removed page tested has a test in the new place.

## Execution Context

- Plan approved: user, 2027-01-01 ("sudah sesuai, lanjut kerjakan"; the chart of the Group in one piece by the dialog after it)
- Execution mode: 1 ("lanjut kerjakan")
- Session environment: `Env: local-dev · Harness: orca · Session: claude:opus-5.6`
- Transport: orca
- Orchestrator: claude:opus-5.6 (this session)
- Doc author: claude:opus-5.6
- Main executor: claude:sonnet (T2, T3)
- Parallel executors: claude:sonnet (T4, T5)
- Doc reviewer: codex:gpt-6-luna medium
- Code reviewer: codex:gpt-6-luna medium
- Browser: claude:haiku high, live Orca browser
- Review cap: 5
- Finish: local merge after the user's `ya`
- GitHub tracking: no

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN+PLAN | – | codex:gpt-6-luna | – | r1, r2 | 0 | REVISE twice, each finding closed (`docs/reviews/2027-01-01-screen-look-designplan-r1.md`, `-r2.md`) |
| build | T1 | claude:opus-5.6 | d0ca733 → 497c074 | docs checks | 0 | `DESIGN.md`, README and `ui.md` of `organization` |
| build | T2 | claude:sonnet | 497c074 → d8ad8c9 | tests, lint, checks, builds, bundle | 0 | ui 167, hr-web 892, employee-web 218 tests. The wide sheet was not needed |
| build | T3 | claude:sonnet | cc95d16 → 05e5f2b, 4424513 → 9a3aba3 | tests, lint, check, build, bundle, greps | 0 | grouped menu, list cards, titles, two columns; visual check r1: matches, two findings fixed |
| build | T4 | claude:sonnet | cc95d16 → 72e6d97 | the same | 0 | hr-web 927, ui 168. The chart shows at most 20 Companies, the limit of the choice in the API: accepted, the choice finds the others |
| build | T5 | claude:sonnet | b9a9432 → e2b8907 | lint, check, test, build, bundle, greps | 0 | hr-web 954, ui 170 tests; the rights pages are gone |
| check | T4 | claude:haiku high | b9a9432 | live Orca browser, `hris_core_dev_uat_look` | 0 | the first seven cases pass; five low findings; the other four move to the UAT |

| test | auth BR2, BR10 | claude:opus | b9a9432 → 7df3c5a | six HTTP tests: a Group manager who is an Employee of one Company; `-race`, lint | 0 | asked by the owner; each test was seen red with its rule broken |
| review-CODE | T2 to T5 | codex:gpt-6-luna | 497c074..7d20f15 | three slices | 0 | APPROVED, no finding |
| build | L14, findings of the chart check | claude:sonnet | af71b33 → ddfb089 | lint, check, test, build, bundle, greps | 0 | hr-web 975 tests; five rules of the rights dialog broken on purpose, each one red |
| gate | backend | claude:opus-5.6 | 7df3c5a | `auth` with `-race`, lint, fmt | 0 | the only change of `apps/api` since the full run on d86ac32 is this test file |
| fix | UAT findings | claude:sonnet | eb30e28 → c195ac1, 857fe82 → 1fca24f | lint, check, test, build, bundle, greps | 0 | eight small findings |
| review-CODE | r2, r3 | codex:gpt-6-luna | 7d20f15..1fca24f | – | 0 | r2 APPROVED; r3 one medium, rejected with its proof |
| gate | frontend | claude:opus-5.6 | 9397404 | the full web gate | 0 | 1533 tests, largest page 275 KB |
| UAT 7a | all | claude:haiku high | 934847a, 9397404 | 15 cases and a recheck of 8 | 0 | `docs/uat/2027-01-01-screen-look.md` |
| review-CODE | final | codex:gpt-6-luna | main..85c27bb | – | 0 | the code confirmed; one sentence of a review record corrected |

## Record

UAT: `docs/uat/2027-01-01-screen-look.md`, sign-off Owner, 2027-01-01

Lessons: L004
