# <Module name> — UI

Design rules: `docs/DESIGN.md`. Feature code: `apps/<app>/src/features/<module>/`, with
`<app>` = `hr-web` or `employee-web`.

This file is written first on a change with screens (`feature-design` step 3). `api.md` lists the endpoints that the
`Elements` tables name. `data.md` holds the fields they show.

## Screen flow

One node per screen or dialog, one edge per action that moves the user. Mark the entry point per role. Keep it under
12 nodes; split a bigger flow by role. Draw one flow per app.

```mermaid
flowchart LR
  list["HR: list"] -->|"Tambah"| new["HR: new"]
  new -->|"save"| detail["HR: detail"]
  list -->|"row"| detail
  detail -->|"Arsipkan"| confirm{{"Archive dialog"}}
  confirm -->|"confirm"| list
```

## Screens

`App` is `hr-web` or `employee-web`. `Mode` is `company`, `group: <setup reason>`, or `own rows` (ADR 0005, 0008).
A route of `employee-web` is short and holds no Company.
`Floorplan` comes from `docs/DESIGN.md` and `frontend-design`.

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) | Status |
|---|---|---|---|---|---|---|---|
| `/c/$companyId/<module>` | hr-web | company | List | <floorplan> | `<read key>` | archive (`<action key>`) | planned |
| `/c/$companyId/<module>/new` | hr-web | company | Create | <floorplan> | `<write key>` | save | planned |
| `/<module>` | employee-web | own rows | Own records | <floorplan> | session only | – | planned |

## Elements

One table per screen or dialog. Write the data names and the action names. The DTO and the route file are the source
after the contract lock. A read may serve one screen; a write stays on the resource that owns the invariant (D12–D14,
S10).

### List `/c/$companyId/<module>`

```wireframe
Sidebar @sidebar | <Judul> | Tambah @primary
Cari | Status | Reset filter @muted
Table @table
Sebelumnya | Berikutnya @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Table row | `name`, `status`, `created_at` | open → the detail page | `<read key>` | AC1 |
| Cari, Status | – | filter → `GET /hr/<module>` | `<read key>` | AC2 |
| Tambah | – | → the new page | `<write key>` | – |
| Arsipkan (row menu) | – | `POST /hr/<module>/{id}/archive` | `<action key>` | AC4 |

### Copy of `<screen>`

The user reviews this table before the code (DS-W10). One row per text that the user can see, with the standard of
`frontend-design/references/ux-writing.md`. Leave out a row that does not exist on the screen. The code takes the texts from here.

| Place | Text | Shows when |
|---|---|---|
| Title, subtitle | "<Judul>" · "<satu kalimat>" | always |
| Main button | "Tambah <Objek>" | with the write right |
| Columns, field labels | "<…>", "<…>" | always |
| Help of `<field>` | "<cara mengisi, atau alasan data diminta>" | always |
| Message of `<field>` | "<Label> wajib diisi." | empty |
| Empty, first use | "Belum ada <objek>" · "<langkah berikutnya>" | no record |
| Empty, filter | "<Objek> tidak ditemukan" · "Ubah pencarian atau filter." | no match |
| Dialog `<action>` | "<Verba> <objek> <nama>?" · "<akibat; dapat dibatalkan atau tidak>" · [Batal] [<Verba>] | before the action |
| Success | "<Objek> disimpan" | after the answer |
| Error `<code>` | "<yang terjadi dan cara memperbaikinya>" | only when the shared text is not enough |
| Lost answer | shared text, or "<periksa daftar dulu>" for a save without a key | no answer |

New terms: <none, or the row for `docs/product-context.md`>.

## Permission matrix

`hr-web`: role × action. Every cell is `allow` or `deny`; an empty cell is a defect. Roles come from `README.md` →
Actors and permissions. `employee-web`: `own rows only`.

| Action (permission) | <Role A> | <Role B> |
|---|---|---|
| read list and detail (`<read key>`) | allow | allow |
| create and edit (`<write key>`) | allow | deny |
| archive (`<action key>`) | allow | deny |

## List loading mode (user decision, FD04)

Ask the user for every list screen: "Mode daftar untuk <screen>? 1 = paginasi (default), 2 = infinite scroll,
3 = infinite scroll + virtualisasi". Never pick silently.

| Screen | Mode (`paged`, `infinite`, `infinite-virtual`) | Page size | `maxPages` (infinite modes) | `staleTime` | Decided |
|---|---|---|---|---|---|
| list | paged | 20 | – | <seconds> | <date, by user> |

## List state in the URL (FD04)

Search text that can hold a name, an email, or an identity number never goes into the URL (FS11).

| URL param | Control | Default |
|---|---|---|
| `status` | select | all |

## Forms

| Form | Fields (names from the DTO) | Server errors mapped (FF06) | Status |
|---|---|---|---|
| create | `name` | 409 → `name`, 422 → fields | planned |

Map every 5xx to the shared generic text; never design a custom 5xx text (FS06). For a value with a time, name the source of its zone
(FD08). For a masked value, name its "Tampilkan" operation (FS16).

## Live updates (`live-updates`)

Every edit form has the changed-elsewhere banner (FD11); do not list it. Name only a screen that needs more.

| Screen | Channel | Reason |
|---|---|---|
| <import progress> | <polling or SSE> | <a job runs for minutes> |

## States

Loading, empty, error, and no-permission states for each screen. Note only a state that differs from the standard in
`docs/DESIGN.md`. For `employee-web`, also note what the screen shows without a connection. The service worker never
caches personal data or an authenticated answer.
