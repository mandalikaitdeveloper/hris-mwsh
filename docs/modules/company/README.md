# Company

Status: implemented
Plans: [2026-12-31-group-setup](../../plans/2026-12-31-group-setup.md)
Design: [ui.md](ui.md), [api.md](api.md), [data.md](data.md), [flow.md](flow.md), [ADR 0024](../../architecture/0024-file-storage.md)
Code: `apps/api/internal/modules/company/`, `apps/api/internal/platform/filestore/`, `apps/hr-web/src/features/company/`
Apps: hr-web · Modes in hr-web: group (one place prepares every Company)

## Purpose

The Group and its Companies are the ground of every other module. This module lets HR management fill them in from the
Group mode of the HR app.

## Problem and impact

- **Problem:** after `cmd/bootstrap` on an empty database, the first person can open the Group mode but can do nothing there. A
  Company, a role, and an HR person exist only as invented data of `cmd/seed`.
- **Who has it:** the holder of the system role and the HR management of the Group.
- **Outcome:** a new installation is set up in the HR app, without SQL.
- **Success signal:** from an empty database, one person sets up two Companies in the HR app, without SQL. An HR person of one
  Company then signs in and cannot see the other.
- **Non-goals:** operational data in the Group mode (ADR 0008), several Groups in one installation (`docs/product-context.md`).
- **Affected:** `auth` (roles, rights, start page), `employee`, the shell of `hr-web`, `cmd/seed`.

## Codebase findings

- Exists: the context of a tab in the URL, `/group` and `/c/$companyId`, with its gates
  (`packages/web-core/src/active-context.ts:4`, `apps/hr-web/src/components/layout/context-gate.tsx:32`).
- Exists: row level security on Company data, and `db.InCompany` (ADR 0009).
- Exists: `companies` with `code`, `name`, `status`, `version`. `hris_app` may only read it
  (`apps/api/migrations/20261231040000_create_companies_employees.sql:6`).
- Exists: `roles` with a scope and a free name, `role_keys`, one role per Account and Company, one Group role
  (`apps/api/migrations/20261231040002_create_roles.sql`). The registry holds three keys
  (`apps/api/internal/platform/permission/permission.go`).
- Not found: an operation or a screen that writes a Company, a role, or a role of an Account; data of the Group; a Division; a
  Position.
- Practice: a client-sent tenant id is a selector only, and the server checks it on each request (OWASP Multi Tenant Security
  Cheat Sheet, <https://cheatsheetseries.owasp.org/cheatsheets/Multi_Tenant_Security_Cheat_Sheet.html>, checked 2026-12-31).
  ADR 0008 and 0009 already do this.
- Practice: a person gets a role per Company. A delegated admin manages access in named Companies, but cannot add a Company or
  change the Group (Mekari Talenta, "How to Manage Multi Company Settings",
  <https://help-center.talenta.co/hc/en-us/articles/29517391531545-How-to-Manage-Multi-Company-Settings>, checked 2026-12-31).
- Practice: a department belongs to a Company by default, and its parent must be of the same Company. A job name is unique per
  department and Company (Odoo 18 source, <https://github.com/odoo/odoo/blob/18.0/addons/hr/models/hr_department.py>,
  <https://github.com/odoo/odoo/blob/18.0/addons/hr/models/hr_job.py>, checked 2026-12-31).
- Practice: rights belong to the position ("the chair"), not to the person. The next holder gets them, and a person who moves
  loses them (Workday, "Role-Based Security",
  <https://doc.workday.com/workday-education/en-us/course-manuals/security-for-administrators/role-based-security.html>,
  checked 2026-12-31).
- Practice: too many fine roles are a known failure of this model, "role explosion" (NIST, "Adding Attributes to Role-Based
  Access Control", <https://csrc.nist.gov/pubs/journal/2010/06/adding-attributes-to-rolebased-access-control/final>, checked
  2026-12-31).
- Practice: least privilege, deny by default, and a check on every request (OWASP Authorization Cheat Sheet,
  <https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html>, checked 2026-12-31).
- Practice: a signed upload address is a bearer key. It works until it expires, also more than once, and an upload to an existing
  key replaces the object (AWS, "Download and upload objects with presigned URLs",
  <https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html>, checked 2026-12-31).
- Practice: a signed POST limits the size with `content-length-range` (AWS, "POST Policy",
  <https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-HTTPPOSTConstructPolicy.html>, checked 2026-12-31).
  Cloudflare R2 and Backblaze B2 do not offer it (Files SDK, "Troubleshooting", <https://files-sdk.dev/docs/troubleshooting>,
  checked 2026-12-31; a secondary source, so a probe confirms it) [Likely].
- Practice: check the bytes of a file, give it a generated name, and decode and encode an image again (OWASP File Upload Cheat
  Sheet, <https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html>, checked 2026-12-31).
- Recommendation for files: the browser sends the file straight to a temporary key with a signed PUT of a few minutes. The size and
  the kind are part of the signature. Then the API reads the object, checks and cleans it, and writes it to its final key. Only then
  the record names it. A rule removes old temporary objects. The bucket is private.
- Practice: IDCloudHost lets the customer set the CORS rules and stores in Indonesia (IDCloudHost guides,
  <https://idcloudhost.com/panduan/cara-konfigurasi-cors-pada-layanan-is3-idcloudhost-dengan-s3-browser/> and
  <https://idcloudhost.com/panduan/membuat-bucket-di-object-storage-idcloudhost/>, checked 2026-12-31). At Sumopod a change of
  CORS needs a support ticket (<https://docs.sumopod.com/troubleshoot/object-storage/cors>, checked 2026-12-31). A transfer from the
  browser needs CORS.

## Actors and permissions

| Actor | App | Mode | Can | Permission key | References (S27) | Row scope (S05) | Status |
|---|---|---|---|---|---|---|---|
| Group admin | hr-web | group: one place prepares every Company | List and read each Company, the name of the Group | `company_setup:read` | – | every Company | implemented |
| Group admin | hr-web | group | Add and change a Company, its logo, the name of the Group | `company_setup:write` | – | every Company | implemented |
| Group admin | hr-web | group | Deactivate and activate a Company | `company_setup:change_status` | – | every Company | implemented |
| Group admin | hr-web | group | Download and print the list of the Companies (ADR 0028) | `company_setup:export` | – | every Company | implemented |
| Company admin | hr-web | company | Read the profile | `company:read` | – | the active Company | implemented |
| Company admin | hr-web | company | Change the profile and the logo, not the code | `company:write` | – | the active Company | implemented |

A write key and the status key need the read key of their mode.

## Personal data

None. Address, phone, and email are of the Company, not of a person.

## Scope

In scope: the name of the Group, the Companies, the logo, and the storage part that later modules reuse.

Out of scope: the tax number and the legal name (the owner did not choose them), a delete of a Company, employee data.

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | The Group has one name of 1 to 200 characters. Without one, the app shows "Grup" | service | implemented |
| BR2 | A Company has a code, a name, and optionally an address, a phone, and an email. The code is unique in the Group, without a difference of capitals | service, DB constraint | implemented |
| BR3 | Only a Group right adds a Company, or changes its code or its status | service | implemented |
| BR4 | A Company right changes the name, the address, the contact, and the logo of the own Company only | service | implemented |
| BR5 | An inactive Company is closed to everybody in both apps. Its data stays. The Group mode still lists it and can activate it. Both changes need a reason | service | implemented |
| BR6 | A Company is never deleted | service | implemented |
| BR7 | A new Company opens for the system role only, until somebody holds a Jabatan in it. A Group right sets it up from the Group mode at once | service | implemented |
| BR8 | A logo is a JPEG or PNG of at most 2 MB. The server checks and rewrites it before anybody sees it. Without a logo, the app shows the initials, from letters and digits and without the legal form: "PT Uji Satu" is "US", "PT Contoh (Persero)" is "CO" | service | implemented |
| BR10 | The installation holds at most 100 Companies, inactive ones included | service | implemented |
| BR9 | A failed logo upload never blocks a Company or changes its current logo | service, hr-web | implemented |

## Acceptance criteria

PT A and PT B are Companies of one Group. Rina is a Group admin. Sari is the admin of PT A.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given an empty installation, when Rina types the name of the Group, then the context switcher shows it | group | UAT |
| AC2 | BR2 | Given a Company with the code `PTA`, when Rina adds one with `pta`, then the field says that the code is taken, and nothing is saved | group | HTTP test |
| AC3 | BR3 | Given Sari, when she tries to add a Company or to deactivate PT A, then 403 | - | HTTP test |
| AC4 | BR4 | Given Sari, when she changes the address of PT A, then it is saved; the same request for PT B is 404 | company | HTTP test |
| AC5 | BR5 | Given PT B with a signed-in HR person and Employee, when Rina deactivates it with a reason, then the next request of both is refused; after the activation both can work again | group | HTTP test |
| AC6 | BR6 | Given a Company, then no operation deletes it | - | contract check |
| AC7 | BR7 | Given Rina adds PT C, then she can fill its Divisions at once; its daily work is 404 for her | group | HTTP test |
| AC8 | BR8 | Given a text file named `logo.png`, when it is uploaded, then it is refused and the old logo stays | company | HTTP test |
| AC10 | BR10 | Given 100 Companies, when Rina adds one more, then it is refused with the reason | group | HTTP test |
| AC9 | BR9 | Given the storage is down, when Rina adds a Company with a logo, then the Company exists with its initials, and the page offers a retry | group | service test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Status |
|---|---|---|---|---|---|
| AB1 | Other Company | Sari completes an upload that somebody started for PT B | 404 | S09 | implemented |
| AB2 | Reused address | A signed upload address is used again after the completion | The shown logo does not change | BR8 | implemented |
| AB3 | False size | The browser sends more bytes than it announced | The storage or the API refuses it | S22 | implemented |
| AB4 | Race | Two people change one Company at the same version | One is saved, the other is 409 `stale_version` | D12 | implemented |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| D10, FD04 | The list of Companies is `paged` | user |
| D11 | Never delete a Company | BR6 |
| S11 | No `Idempotency-Key` for adding a Company | the unique code refuses a repeat |
| S11 | No `Idempotency-Key` for the start of an upload | a repeat makes one more temporary row that a job removes; the completion has one effect |
| S14 | The status has its own key and a reason code | a deactivation stops every person of a Company |
| S19 | A logo shows inline from a signed address, not as an attachment | it is an image that the server wrote itself (ADR 0024) |
| D09, T09 | Exception: `GET /hr/group/setup` reads each active Company in turn, at most 100 | approved in ADR 0025: row level security has no bypass, so no single statement can read all |

## Weak points of the request

1. Two big topics are in one request: the Group with its Companies, and the organization with the rights. Together they are at
   least two modules, with one contract each.
2. A role made of a Division and a Position replaces the free role name of ADR 0022. The tables and `cmd/seed` change. No
   released data exists, so the cost is code only.
3. Rights on each pair of Division and Position can grow into many near-equal sets. Few keys per module (ADR 0011) limit this.
4. A new Company has no HR person. Until somebody gets a role in it, only the system role opens it (BR11 and BR26 of `auth`).

## Clarifications

### Session 2026-12-31

- Q: which contexts exist → A: only Group and Company (user)
- Q: what is in this job → A: the data of the Group and the Companies. Rights follow the organization: Division, with a simpler
  set of keys (user)
- Q: who may create and change a Company → A: the holder of a permission key; no fixed person (user)
- Q: how does the job run → A: pipeline with several agents (user)
- Q: one job or two → A: in parallel (user). Reading: one job, one design and one contract, then parallel tracks for the two
  modules, the Group with its Companies and the organization with the rights
- Q: who owns a Division → A: one Company. It is managed in the Group mode and inside the Company (user)
- Q: where do the rights belong → A: to the Jabatan, the pair of one Division and one Position (user)
- Q: how does a person choose rights → A: a level per module, "Tidak ada", "Lihat", or "Kelola". A sensitive action has its own
  tick. A hard delete is always its own right (user)
- Q: what when feature A needs data of feature B → A: the right for A is enough. Nobody has to turn on B (user). ADR 0011
  already decides this with references
- Q: roster → A: contract, both API tracks, and hr-web by claude:opus; every review by codex:gpt-6-luna, effort medium (user)
- Q: how does central HR reach the daily work of several Companies → A: a Jabatan in each Company. The Group mode gives one
  person access in several Companies at once. A new Company does not open by itself (user). BR11 of `auth` stays
- Q: who owns a Position → A: the Group. One ranked list for every Company, changed only in the Group mode (user)
- Q: does this job add HR people → A: yes, the basic form: name, optional email, a Jabatan per Company, and the activation link.
  The full employee data is another module (user)
- Q: which data has a Company, besides code and name → A: address and contact, and a logo (user)
- Finding: an inactive Company is closed to everybody, the system role included, and its Employees cannot use the employee app
  (`apps/api/internal/modules/auth/service_authenticate.go:69`, `:129`). The data stays
- Q: where is the logo stored → A: in S3 storage, with signed addresses and a direct transfer from the browser (user)
- Q: who works in the Group mode → A: an HR admin of the Group sets up every Company. Each Company can also set up itself (user).
  Reading: a Group role with setup keys, beside the Jabatan of a Company. BR11 of `auth` stays: no daily work through it
- Q: who enters the HR app → A: an Account whose Jabatan or Group role holds at least one right (user). It changes BR10 of `auth`
- Q: which data has the Group → A: its name, typed in the setup screen (user). It is data of the deployment, never in code or docs
- Q: which storage does the owner have → A: IDCloudHost and Sumopod (user)
- Q: how does the Group mode fill Divisions → A: it opens one Company, and copies Divisions and Jabatan from another one (user).
  The rules are in `../organization/README.md`
- ASSUMPTION: a Company is never deleted (BR6) → a wrong one becomes inactive
- ASSUMPTION: the limit of 2 MB and the kinds of BR8 → no source, a proposal
- ASSUMPTION: a deactivation needs a reason (BR5) → S14 treats it as a sensitive action
- Q: which storage does this product use → A: IDCloudHost, with an own bucket and own keys (user). A probe of the signed PUT
  comes first in the plan

- ASSUMPTION: at most 100 Companies (BR10), from the code review: the session and the setup summary read all of them, so the number needs a bound
- Q: which storage for local tests → A: MinIO on the own machine (user). The probe against IDCloudHost moves before the first deploy

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | Problem and impact; user |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | BR1 to BR10, AC1 to AC10 |
| CV5 | Data, lifecycle, delete strategy | Clear | BR5, BR6 |
| CV6 | States and transitions | Clear | active and inactive (BR5) |
| CV7 | UX flow and list mode | Clear | The list of Companies is `paged`, the default |
| CV8 | Edge, failure, and abuse cases | Clear | BR9, AB1 to AB4 |
| CV9 | Integrations and background work | Clear | Storage at IDCloudHost; its failure: BR9 |
| CV10 | Non-functional, privacy, compliance | N/A | No personal data; the limits are in BR8 |
| CV11 | Impact on modules and the contract | Clear | Problem and impact → Affected |
| CV12 | Terminology | Clear | `docs/product-context.md` |
| CV13 | Completion signal | Clear | Acceptance criteria |

## Ready

Ready: 2026-12-31, user — the Definition of Ready holds (`feature-discovery` step 7).
