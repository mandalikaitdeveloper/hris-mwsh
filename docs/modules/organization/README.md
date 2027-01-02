# Organization

Status: implemented
Plans: [2026-12-31-group-setup](../../plans/2026-12-31-group-setup.md)
Design: [ui.md](ui.md), [api.md](api.md), [data.md](data.md), [flow.md](flow.md), [ADR 0025](../../architecture/0025-company-roles-and-group-roles.md)
Code: `apps/api/internal/modules/organization/`; the people in `apps/api/internal/modules/auth/`; `apps/hr-web/src/features/organization/` and `account/`
Apps: hr-web · Modes in hr-web: company, and group (one place prepares the structure of every Company)

## Purpose

HR builds the structure of each Company and decides what each Jabatan may do. A person gets the rights from the Jabatan, not
from a personal list.

## Problem and impact

- **Problem:** roles, their rights, and the first HR people exist only as invented data of `cmd/seed`. Nobody can give a person
  access in the app.
- **Who has it:** Group admins and Company admins.
- **Outcome:** an admin builds Divisions and Jabatan, sets their rights, and gives a person access by a link.
- **Success signal:** a person who may do task A finishes it, also when the form needs a choice of feature B, while B stays closed.
- **Non-goals:** approval by rank, act-as, the full employee record, a second holder of the system role (BR30 of `auth`).
- **Affected:** `auth` (role tables, BR10, the account operations), `cmd/seed`, the skill `rbac`, ADR 0022.

## Codebase findings

The research and its sources are in `../company/README.md` → Codebase findings.

- Reuse: the key registry with references (`apps/api/internal/platform/permission/permission.go`). No module uses a reference yet.
- Reuse: access links, usernames, and the rights check on each request (`docs/modules/auth/README.md`).
- Affected: `roles` has a free name and no Company (`apps/api/migrations/20261231040002_create_roles.sql`). A Jabatan belongs to a
  Company, so the table changes.

## Actors and permissions

| Actor | App | Mode | Can | Permission key | References (S27) | Status |
|---|---|---|---|---|---|---|
| Group admin | hr-web | group: one place prepares the structure of each Company | Read; change with the Positions and the copy; delete; give Company rights | `organization_setup:read`, `:write`, `:delete`, `:grant` | company | implemented |
| Group admin | hr-web | group: rights of the setup work | Read, change, delete Group roles; give Group rights | `group_role:read`, `:write`, `:delete`, `:grant` | – | implemented |
| Group admin | hr-web | group: access in several Companies | Read and change people of every Company | `account_setup:read`, `:write`; download and print the list: `account_setup:export` | company, company role, group role | implemented |
| Company admin | hr-web | company | Read, change, delete the own structure; give rights | `organization:read`, `:write`, `:delete`, `:grant` | – | implemented |
| Company admin | hr-web | company | Read and change the people of the own Company | `account:read`, `:write`; download and print the list: `account:export` | company role | implemented |

The row scope is the active Company in the Company mode, and every active Company in the Group mode. In the editor, `read` is "Lihat", `write` is "Kelola", and each other
key is an own tick. The existing `account:access`, `account_setup:access`, and `account_setup:reset_factor` become ticks of "Pengguna".

## Personal data

| Data | Purpose | Permission to see it | Kept for | Who receives it |
|---|---|---|---|---|
| Name and email of an HR person | Sign-in and recognition | the right for HR people | open: the owner decides before the release | nobody outside |

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | A Division belongs to one Company. It has no parent, or one parent of the same Company. The tree has no cycle and at most 10 levels | service, DB constraint | implemented |
| BR2 | A Division name is unique among the Divisions with the same parent, without a difference of capitals | DB constraint | implemented |
| BR3 | A Position belongs to the Group. The Positions are one ranked list, changed only in the Group mode | service | implemented |
| BR4 | A Jabatan is one Division with one Position, once per pair. Its name is "Division · Position" | DB constraint | implemented |
| BR5 | The rights belong to the Jabatan. Each module has a level: "Tidak ada", "Lihat", or "Kelola". "Kelola" includes "Lihat" | service | implemented |
| BR6 | A sensitive action is a separate right. A permanent delete is always one, never a part of "Kelola" | permission registry | implemented |
| BR7 | The right for feature A is enough to finish A. A choice from feature B shows only an id, a name, and one hint, and B stays closed | service | implemented |
| BR8 | Nobody changes the own rights: not the own Jabatan, not the own Group role, and not the rights inside them | service | implemented |
| BR9 | A Company admin gives and removes only rights that the admin holds in that Company | service | implemented |
| BR19 | A Group admin gives and removes only Group rights that the admin holds (S14) | service | implemented |
| BR18 | A Group admin with the own right "Atur hak akses Company" gives and removes each Company right in each Company. Every such change needs a reason and is in the audit log. The delete of a Jabatan that nobody holds needs none: it takes a right from no person. BR8 still holds | service | implemented |
| BR10 | A person has at most one Jabatan in each Company, and at most one Group role beside them | DB constraint | implemented |
| BR11 | A Group role has a free name and holds setup rights only. It works for every Company, also a later one. It never opens daily work | service | implemented |
| BR12 | The HR app opens only when a Jabatan or the Group role holds at least one right | service | implemented |
| BR13 | A change of rights works on the next request of each holder | service | implemented |
| BR14 | A copy takes Divisions and Jabatan of one Company to another. An existing one is skipped, never changed. The rights go along only after the admin saw and confirmed them | service | implemented |
| BR15 | A Division with a sub-Division or a Jabatan, a Jabatan with a person, and a Position with a Jabatan cannot be deleted | DB constraint, service | implemented |
| BR16 | An admin adds an HR person with a name, an optional email, and a Jabatan. The person gets one access link. The Group mode can give a Jabatan in several Companies at once | service | implemented |
| BR17 | A Company admin sees only the people with a Jabatan in the own Company, and never learns of their access elsewhere | service | implemented |

## Acceptance criteria

PT A and PT B are Companies of one Group. Rina is a Group admin. Sari is the admin of PT A. Budi works in PT A.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given Operasional below Direksi in PT A, when Sari moves Direksi below Operasional, then it is refused and nothing changes; a parent of PT B is refused too | company | HTTP test |
| AC2 | BR2 | Given "Keuangan" in PT A, when Sari adds "keuangan" beside it, then the name is taken; the same name in PT B works | company | HTTP test |
| AC3 | BR3 | Given Sari, when she tries to rename a Position, then 403 | - | HTTP test |
| AC4 | BR4 | Given "HR · Manager" in PT A, when it is added again, then it is refused | company | HTTP test |
| AC5 | BR5 | Given "Kelola" for Divisions, then its holder can read and change them | company | HTTP test |
| AC6 | BR6 | Given "Kelola" without the delete right, when the holder deletes a Division, then 403 | company | HTTP test |
| AC7 | BR7 | Given a person with the right for HR people only, when the person adds somebody, then the form offers each Jabatan whose rights the person may give (BR9), and saves; the page of the structure is 403 | company | HTTP test, UAT |
| AC8 | BR8 | Given Sari, when she changes the rights of her own Jabatan, then 403 | company | HTTP test |
| AC9 | BR9 | Given Sari without the delete right, when she gives it to another Jabatan, then 403 and nothing changes | company | HTTP test |
| AC18 | BR18 | Given Rina with "Atur hak akses Company" and no daily right, when she gives "HR · Manager" of PT A a right with a reason, then it is saved and audited; without the reason 422; without that Group right 403 | group | HTTP test |
| AC19 | BR19 | Given Rina without "Atur Ulang Verifikasi", when she gives it to a Group role, then 403 | group | HTTP test |
| AC10 | BR10 | Given Budi with a Jabatan in PT A, when he gets another there, then it replaces the first; one in PT B is added beside it | group | HTTP test |
| AC11 | BR11 | Given Rina without a Jabatan in PT A, when she opens the Company context of PT A, then 404 | - | HTTP test |
| AC12 | BR12 | Given a Jabatan "Gudang · Staff" without a right, when its holder signs in to the HR app, then no session opens; the employee app works for an active Employee | - | HTTP test |
| AC13 | BR13 | Given a signed-in holder, when a right is removed, then the next request that needs it is 403 | - | HTTP test |
| AC14 | BR14 | Given PT A with 3 Divisions and PT B with one of the same name, when Rina copies, then PT B has 3 and its own one is unchanged | group | HTTP test |
| AC15 | BR15 | Given a Jabatan with one person, when it is deleted, then it is refused with the reason; after the person moves, it works | company | HTTP test |
| AC16 | BR16 | Given Rina adds a person with a Jabatan in PT A and PT B, then one Account and one link exist, and both Companies open after the sign-in | group | HTTP test, UAT |
| AC17 | BR17 | Given a person with a Jabatan in PT A and PT B, when Sari opens the person, then nothing names PT B | company | HTTP test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Status |
|---|---|---|---|---|---|
| AB1 | Other Company | Sari sends the id of a Division, Jabatan, or person of PT B | 404 | S09 | implemented |
| AB2 | Race | Two moves that together form a cycle run at once | One is refused | D14 | implemented |
| AB3 | Self service | Sari gives her own Jabatan a right through a copy | 403 | BR8 | implemented |
| AB4 | Detour | Sari deletes a right that she does not hold by removing its Jabatan | 403 | BR9 | implemented |
| AB6 | Take over an Account | HR of PT A issues a link for an Employee of PT B who holds a Jabatan in PT A, and so opens the employee app of PT B | 403, and no link exists | S09, S14 | implemented |
| AB7 | Link as a way to rights | A Group actor with the link right alone issues a link for "HR · Manager" of PT A and opens it | 403, and no link exists | S14 | implemented |
| AB8 | Link kept for later | A Group actor with the link right alone keeps a link of a person without a right, and opens it after the person got one | 404, and the password stays | S14 | implemented |
| AB5 | System role | A request changes the system role or gives it to somebody | refused, also by the database | BR26 of `auth` | implemented |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| D10 | The tree, the Positions, and the Group roles have no pages, with the limits of `data.md` | a tree and a ranked list need all rows |
| D11 | Hard delete of an unused row | BR15; the audit log keeps the ids |
| S05, S09 | The people of a Company are the Accounts with a Jabatan there | BR17 |
| S11 | No `Idempotency-Key` for a new person | nothing is sent outside; the page says to check the list first |
| S14 | One exception: `organization_setup:grant` gives Company rights that the actor does not hold | user, BR18 |
| S27 | One exception: "Kelola Pengguna" gives only a Jabatan whose rights the actor may give | BR9, BR18. The editor says so |
| T09 | The detail of a person in the Group mode reads each Company of that person in turn | row level security has no bypass (ADR 0025) |

## Clarifications

### Session 2026-12-31

The questions and answers of the owner are in `../company/README.md` → Clarifications.

- ASSUMPTION: at most 10 levels of Divisions (BR1) → no source, a proposal
- ASSUMPTION: a Company admin does not learn of access in other Companies (BR17) → follows S09
- ASSUMPTION: the Jabatan belongs to the Account in this job → the employee module decides how an Employee without one gets it
- Q: what happens to the menu "Pengguna" when the employee module comes → A: in the Company mode "Karyawan" takes its place. The
  Group mode keeps a small list of the people with a Group role, also open from the box of the Group, because such a person can have no employee record
  (owner, 2027-01-01). The design of the employee module settles the screens
- Q: which rights may a Group admin give to a Jabatan → A: every Company right, through an own Group right, never to the own
  Account, with a reason and an audit entry (user). The rest risk is accepted: the admin can give rights to the Account of
  somebody else

- Q: how does the structure show → A: first a tree list (user, 2026-12-31); since 2027-01-01 an organization chart, in the Group mode one chart from the Group
  over every Company to its Jabatan (user)
- Q: what is on the start page of the Group mode → A: the setup steps with their state (user)
- Q: the name of the people menu → A: "Pengguna" (user)
- Q: list mode of Companies and people → A: paged (user)
- Q: who in the Group mode may issue a link for a person with Company rights → A: a holder of the link right who also holds "Atur hak akses Company" (user)
- Q: what happens with an unused link when the person gains a right → A: it ends (user, 2027-01-01)
- BR19 writes down S14 for Group roles. It is no new decision

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | Problem and impact; user |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | BR1 to BR19, AC1 to AC19 |
| CV5 | Data, lifecycle, delete strategy | Clear | BR1, BR3, BR4, BR15 |
| CV6 | States and transitions | N/A | No entity here has a status; an Account keeps the ones of `auth` |
| CV7 | UX flow and list mode | Clear | The structure is a chart without pages; the list of people is `paged`, the default |
| CV8 | Edge, failure, and abuse cases | Clear | AB1 to AB8 |
| CV9 | Integrations and background work | N/A | HR sends the link by hand, as in `auth` |
| CV10 | Non-functional, privacy, compliance | Clear | Personal data; the retention stays open until the release (`docs/conventions/privacy.md` rule 6) |
| CV11 | Impact on modules and the contract | Clear | Problem and impact → Affected |
| CV12 | Terminology | Clear | Division, Position, Jabatan: chosen by the user; added to the vocabulary with the design |
| CV13 | Completion signal | Clear | Acceptance criteria |

## Ready

Ready: 2026-12-31, user — the Definition of Ready holds (`feature-discovery` step 7).
