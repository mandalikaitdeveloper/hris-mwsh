# Employee

Status: planned
Plans: [2027-01-02-employee](../../plans/2027-01-02-employee.md)
Design: [ui.md](ui.md), [api.md](api.md), [data.md](data.md), [flow.md](flow.md), [ADR 0031](../../architecture/0031-employment-and-dated-roles.md)
Apps: hr-web · Modes in hr-web: company, and group (setup: import, add, and transfer for several Companies)

## Purpose

The record of each person who works in a Company: who the person is, on which terms, in which Jabatan, and at which Location.
Schedules, attendance, leave, and payroll build on it.

## Problem and impact

- **Problem:** the system knows an Employee only by number, name, phone, and status, and no screen can add one. A Jabatan belongs to
  an Account, so a person without an Account has none.
- **Who has it:** HR of each Company, and Group admins who prepare several Companies.
- **Outcome:** HR enters or imports every Employee with a Jabatan, a Location, and the terms of work. The person can sign in.
- **Success signal:** HR imports the Employees of two Companies, a transfer of a Jabatan starts on its date, and a person who left
  cannot sign in on the day after the last day.
- **Non-goals:** schedules, attendance, leave, salary, the calculation of THR and PPh 21, family members, documents, photos, the
  registration at BPJS, and a change of the own data by an Employee. A screen with the own data in `employee-web` is a later job.
- **Affected:** `auth` (binding, closing of an Account), `organization` (holder of a Jabatan, menu "Pengguna"), `location` (use of a
  Location), ADR 0016, ADR 0017, `cmd/seed`.

## Codebase findings

- Exists: `employees` with number, name, phone, and status. `hris_app` may only read it
  (`apps/api/migrations/20261231040000_create_companies_employees.sql`).
- Exists: the module `employee` with two reads for `auth` (`apps/api/internal/modules/employee/queries.sql`).
- Reuse: `auth.CloseAccount` was made for this module (`apps/api/internal/modules/auth/service_close.go:24`).
- Affected: a Jabatan belongs to an Account (`account_company_roles`, `docs/modules/organization/data.md`). It has no date.
- Affected: `accounts.display_name` is a stored copy of the name. This module writes both in one transaction (same file).
- Constraint: one Account has one Employee, and one Employee has one Company (ADR 0015, BR2 of `auth`).
- Constraint: the table of Locations is on `feature/work-location`, not in `dev` (2027-01-02). The migration of this module waits for it.
- Not found: encryption of a column, a log of reads, an import, and a history with dates.
- Practice: SAP separates the person from the employment and recommends a new employment for a rehire
  (<https://userapps.support.sap.com/sap/support/knowledge/en/2493579>, search extract, 2027-01-02).
- Practice: Odoo keeps one employee record per company
  (<https://raw.githubusercontent.com/odoo/odoo/19.0/addons/hr/models/hr_employee.py>, read 2027-01-02).
- Practice: Odoo keeps dated versions of department, job, work location, and contract dates, also for the future
  (<https://www.odoo.com/documentation/20.0/developer/reference/standard_modules/hr/hr_version.html>, read 2027-01-02).
- Practice: Mekari Talenta builds the number from a format with a counter
  (<https://help-center.talenta.co/hc/id/articles/11159379435161>, search extract, 2027-01-02).
- Practice: Workday derives the manager from the organization; Odoo, BambooHR, and Talenta store one per person
  (<https://doc.workday.com/workday-education/en-us/course-manuals/hcm-core-for-administrators/organizations-and-hierarchies.html>,
  search extract, 2027-01-02).
- Practice: fraud examiners compare bank accounts and identity numbers for duplicates, and separate hiring from payroll
  (<https://cms.acfe.com/-/media/files/acfe/word-documents/otherpeoplesmoney2026excerptredactedsecure.pdf>, search extract, 2027-01-02).
- Practice: stolen sign-ins are used to change bank details (<https://www.ic3.gov/PSA/2018/PSA180918>, read 2027-01-02).

## Weak points of the request

1. The identity data brings encryption, a key, and a log of reads into the first version. A lost key is lost data.
2. The Jabatan moves from the Account to the Employee. This changes a built module and the rights check of each request.
3. A first bank account needs no approval (owner). So one HR person can add a false Employee with a new bank account. BR34 refuses an account that a
   colleague already has. Against the rest helps only the audit log, and a check by payroll before the first payment.
4. Two Companies are never compared (product invariant 3). So the same NIK can be active in PT A and PT B without a warning.
5. An outsourced worker is no Employee of the Company by law. The record needs a clear mark, or reports count the person wrongly.

## Actors and permissions

The matrix with each key is in [ui.md](ui.md#permission-matrix). Each action key needs the read key of its mode, and no other key.

| Actor | App | Mode | Can | Permission key | References (S27) | Row scope (S05) | Status |
|---|---|---|---|---|---|---|---|
| Company HR | hr-web | company | Read, add, and change Employees and their dated work data | `employee:read`, `employee:write` | company role, location, bank | the active Company | planned |
| Company HR | hr-web | company | End an employment, take a person back | `employee:end` | company role, location | the active Company | planned |
| Company HR | hr-web | company | Read and change personal data; see and open numbers | `employee:personal`; `employee:identity` | – | the active Company | planned |
| Company HR | hr-web | company | Propose a bank account; import; download and print | `employee:bank_propose`; `employee:import`; `employee:export` | bank | the active Company | planned |
| Any Jabatan with the right | hr-web | company | Decide on a bank account | `employee:bank_approve` | – | the active Company | planned |
| Company HR | hr-web | company | Access link and sessions of an Employee | `account:access`, which exists | – | the active Company | planned |
| Group admin | hr-web | group: prepares the people of several Companies | Read the work data, add, import | `employee_setup:read`, `:write`, `:import` | company, company role, location, bank | each Company | planned |
| Group admin | hr-web | group: the only place that sees two Companies | Move a person; give access in another Company | `employee_setup:transfer`; `employee_setup:assign` | company, company role, location | each Company | planned |
| Employee without a right | employee-web | own rows | Sign in | session only | – | own rows | implemented in `auth` |

## Personal data

Retention of each row: 10 years after the end of the last employment period (owner, 2027-01-02), as a setting. Nobody outside receives it,
except the phone number: WhatsApp, when HR sends the access link.

| Data | Purpose | Permission to see it |
|---|---|---|
| Name, number, phone | Recognition, access link | `employee:read`; the phone also `account:access` |
| Sex, birth place, birth date, address | Content of the written agreement, BPJS | `employee:personal` |
| NIK or passport number | Identity, BPJS, tax, one record per person | masked; full with `employee:identity` |
| NPWP | Tax of a person whose NIK is not the tax number | masked; full with `employee:identity` |
| Bank account: bank, number, holder | Payment of the salary | masked; full with `employee:identity` |
| Marital status, PTKP per tax year | PPh 21, BPJS | `employee:personal` |
| Religion | The holiday of the THR | `employee:personal` |
| Emergency contact: name, relation, phone | A call after an accident | `employee:personal` |

## Legal sources

All read on 2027-01-02. "Official" is a text on a government site. This is no legal advice; the privacy rows need a lawyer.

| Rule | Source | Confirmed by the owner |
|---|---|---|
| BR14: PKWT at most 2 years, then at most two extensions of at most 1 year each | UU 27/2026 Pasal 82, <https://jdih.kemnaker.go.id/peraturan/baca_digital/3126>, official. The law revokes UU 13/2003 (Pasal 311) | 2027-01-02 |
| BR15: no probation in a PKWT; at most 3 months in a PKWTT | UU 27/2026 Pasal 83 to 86 (PKWT) and 92 to 93 (PKWTT), same page | 2027-01-02 |
| BR14: an internship takes at most 6 months | UU 27/2026 Pasal 36 to 38, same page | 2027-01-02 |
| BR13: registration of a PKWT within 3 working days | UU 27/2026 Pasal 87, same page | 2027-01-02 |
| BR23: reasons of the end | UU 27/2026 Pasal 81, 231, same page | 2027-01-02 |
| BR3, BR8: sex, age, address, position, and workplace in the written agreement | UU 27/2026 Pasal 77, same page | 2027-01-02 |
| BR30: PTKP follows the situation at the start of the year | PMK 168/2023 Pasal 9, <https://peraturan.go.id/files/permenkeu-no-168-tahun-2023.pdf>, official | 2027-01-02 |
| BR29: the THR follows the holiday of the religion | Permenaker 6/2016 Pasal 5, <https://peraturan.go.id/files/bn375-2016.pdf>, official | 2027-01-02 |
| BR31: bookkeeping is kept 10 years | UU KUP Pasal 28 ayat (11), <https://www.pajak.go.id/sites/default/files/2021-11/SDSN%20UU%20KUP%20stdtd%20UU%20HPP.pdf>, official. That it covers this record is [Likely] | 2027-01-02 |
| BR31: erase when the retention ends | UU 27/2022 Pasal 42 to 44, <https://peraturan.bpk.go.id/Download/224884/UU%20Nomor%2027%20Tahun%202022.pdf>, official | 2027-01-02 |

Not clear: how a PKWT from before 2026-10-28 is treated. New implementing rules are due within one year (Pasal 312). So the limits are data
with a start date, and the system warns only.

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | An Employee belongs to one Company and has one record there, with one or more employment periods | DB constraint | planned |
| BR2 | The number is unique in the Company without a difference of capitals, and is never used again. The server proposes the next one from the format of the Company; HR can change it | service, DB constraint | planned |
| BR3 | A new Employee needs a name, a number, a start date, a kind of employment, a Jabatan, a main Location, and an identity number | service, form | planned |
| BR4 | A WNI has a NIK of 16 digits. A WNA has a passport number | service | planned |
| BR5 | A NIK or passport number exists once per Company. Two Companies are never compared | DB constraint | planned |
| BR6 | NIK, passport number, NPWP, and bank account number are stored encrypted and shown masked | service | planned |
| BR7 | Opening a full number needs an own right. Each opening writes one audit entry with the person and the field, without the number | service | planned |
| BR8 | Personal data needs an own right. The right to read Employees does not show it | service | planned |
| BR9 | A bank account given at creation or import applies at once. Each later change is a proposal with a reason, and the old account stays valid until the approval | service | planned |
| BR10 | The person who approves or rejects has the right for it, and is not the person who proposed. Nobody proposes or approves for the own bank account | service | planned |
| BR11 | An Employee has at most one open proposal. The proposer can withdraw it; a rejection needs a reason | service, DB constraint | planned |
| BR12 | The kind is Tetap, Kontrak, Harian, Magang, or Outsourcing. Outsourcing needs the name of the vendor and is marked as no employee of the Company | service, DB constraint | planned |
| BR13 | Kontrak and Magang need an end date. A Kontrak keeps its extensions, each with dates, and the optional date and number of its registration | service, DB constraint | planned |
| BR14 | Terms over a legal limit give a warning with the article. HR can save them | service, form | planned |
| BR15 | Only Tetap has a probation with an end date. Over 3 months gives the warning of BR14 | service | planned |
| BR16 | An Employee has exactly one Jabatan on each day of the employment. A change has a start date, also in the future, and the old one stays in the history | DB constraint, service | planned |
| BR17 | An Employee has exactly one main Location on each day of the employment, and can have additional ones with dates. An inactive Location cannot be chosen | DB constraint, service | planned |
| BR18 | The rights in the HR app follow the Jabatan that is valid today. They change on the start date without an action | service | planned |
| BR19 | HR gives only a Jabatan whose rights HR may give (BR9, BR18 of `organization`). Nobody changes the own Jabatan. An import follows the same rule | service | planned |
| BR20 | Only the Group mode gives a person of another Company a Jabatan for access. The Company shows the person as "Dari PT lain", not as its Employee | service | planned |
| BR21 | The superior is computed: every holder of the next higher Position in the same Division; without one, the next Position, then the Division above | service | planned |
| BR22 | Each new Employee gets an Account without a password. HR sends the access link separately | service | planned |
| BR23 | The end of an employment has a last day and a reason from a fixed list, also in the future. Both apps close after that day; "Tutup sekarang" closes them at once | service | planned |
| BR24 | A person who comes back to the same Company gets a new employment period on the same record with the same number. Periods never overlap | DB constraint, service | planned |
| BR25 | A move to another Company is done in the Group mode. The period in the old Company ends on the day before, the new Company gets a new record with a new number, and the Account goes along | service | planned |
| BR26 | An import only adds Employees. A preview shows each error by row, and the import cannot start while one row is wrong. A row whose number and identity number belong to the same stored Employee is skipped | service | planned |
| BR27 | The Group mode shows no contract, no personal data, and no number of an Employee after the save | service | planned |
| BR28 | In the Company mode the menu "Karyawan" replaces "Pengguna". The "Pengguna" of the Group mode lists the holders of a Group role | hr-web, service | planned |
| BR29 | The religion gives the holiday for the THR. Payroll calculates the THR | service | planned |
| BR30 | The PTKP status is stored per tax year | DB constraint | planned |
| BR31 | 10 years after the end of the last period, a job erases every personal value except the name and the number. The work history without personal data stays. The period is a setting | job | planned |
| BR32 | The list marks an Employee whose personal data is not complete | service | planned |
| BR33 | An Employee is never deleted. A person who never started ends with the reason "Batal masuk" | DB grant, service | planned |
| BR34 | A bank account belongs to at most one Employee of a Company, people who left and open proposals included | DB constraint, service | planned |

## Acceptance criteria

PT A and PT B are Companies of one Group. Rina is a Group admin. Sari is HR and an Employee of PT A. Budi is an Employee of PT A.
Tono works in Finance of PT A. All dates use the zone of the main Location.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1 | Given Budi in PT A, when somebody of PT B opens his id, then 404 | - | HTTP test |
| AC2 | BR2 | Given the format `FLA-` with 4 digits and the last number `FLA-0007`, when Sari opens the form, then it proposes `FLA-0008`; `fla-0007` is refused, also after that person left | company | HTTP test |
| AC3 | BR3 | Given a form without a main Location, when Sari saves, then the field says that it is required, and no Employee and no Account exist | company | HTTP test |
| AC4 | BR4 | Given a WNI with a NIK of 15 digits, then 422; given a WNA with a passport number and no NIK, then saved | company | HTTP test |
| AC5 | BR5 | Given Budi's NIK in PT A, when Sari adds it again, then refused with his number; Rina can add it in PT B without a warning | both | HTTP test |
| AC6 | BR6 | Given a saved NIK, then the database holds the sealed value and its digest, a search of all columns for the 16 digits finds nothing, and the API answers only the last 4 digits | company | DB test, HTTP test |
| AC7 | BR7 | Given Sari with the right, when she opens Budi's NIK twice, then two audit entries name Budi and the field, and none holds the NIK; without the right 403 and no number | company | HTTP test |
| AC8 | BR8 | Given a person with the right to read Employees only, then the answer of the API holds no religion, address, or birth date | company | HTTP test |
| AC9 | BR9 | Given Budi with an account at bank X, when Sari proposes one at bank Y with a reason, then X stays valid; after Tono approves, Y is valid; without a reason 422 | company | HTTP test |
| AC10 | BR9 | Given a new Employee with a bank account, when Sari saves, then it is valid at once; the same in an import | company | HTTP test |
| AC11 | BR10 | Given Sari with both rights, when she approves her own proposal, then 403; given a proposal for Tono's account, when Tono approves, then 403 | company | HTTP test |
| AC12 | BR11 | Given an open proposal for Budi, when a second one is sent, then 409 | company | HTTP test |
| AC13 | BR12 | Given the kind Outsourcing without a vendor, then 422; with one, the list shows the mark "Outsourcing" | company | HTTP test |
| AC14 | BR13 | Given a Kontrak without an end date, then 422 | company | HTTP test |
| AC15 | BR14 | Given a Kontrak from 2027-01-04, when it ends on 2029-01-03, then no warning; on 2029-01-04 a warning names Pasal 82, and the save works | company | service test |
| AC16 | BR14 | Given a Magang from 2027-01-04, when it ends on 2027-07-03, then no warning; on 2027-07-04 a warning | company | service test |
| AC17 | BR15 | Given a Kontrak with a probation date, then 422; given Tetap from 2027-01-04 with a probation until 2027-04-04, then a warning; until 2027-04-03 none | company | service test |
| AC18 | BR16 | Given Budi as "Gudang · Staff", when Sari sets "Gudang · Supervisor" from 2027-02-01, then on 2027-01-31 he is Staff and on 2027-02-01 Supervisor, and the history shows both | company | HTTP test |
| AC19 | BR17 | Given an inactive Location, when Sari chooses it, then refused; given a second main Location on the same day, then the database refuses it | company | HTTP test, DB test |
| AC20 | BR18 | Given "Gudang · Supervisor" with a right in the HR app from 2027-02-01, when Budi opens the HR app on 2027-01-31, then refused; on 2027-02-01 it opens | - | HTTP test |
| AC21 | BR19 | Given a Jabatan with a right that Sari lacks, when she gives it to Budi or imports a row with it, then refused; her own Jabatan gives 403 | company | HTTP test |
| AC22 | BR20 | Given Sari of PT A, when Rina gives her an access Jabatan in PT B, then PT B shows her as "Dari PT lain" and its count of Employees stays the same | group | HTTP test |
| AC23 | BR21 | Given a Staff in Gudang with two Supervisors, then both are the superiors; given no Supervisor and no higher Position in Gudang, then the holder in the Division above | company | service test |
| AC24 | BR22 | Given a new Employee, then an Account without a password exists, and no sign-in works before the access link | company | HTTP test |
| AC25 | BR23 | Given the last day 2027-01-31, then Budi signs in on that day, and on 2027-02-01 his session and a new sign-in are refused; with "Tutup sekarang" the next request is refused | company | HTTP test |
| AC26 | BR24 | Given Budi left on 2027-01-31, when Sari takes him back from 2027-06-01, then the number is the same and two periods exist; from 2027-01-15 it is refused | company | HTTP test |
| AC27 | BR25 | Given Rina moves Budi to PT B from 2027-03-01, then PT A ends on 2027-02-28, PT B has a new number, and the same sign-in opens PT B on 2027-03-01; Sari gets 403 for a move | group | HTTP test |
| AC28 | BR26 | Given a file with 10 rows and a bad NIK in row 4, then the preview names row 4, a start is refused, and nothing is saved; after the fix 10 Employees exist; the same file again skips 10 and adds nobody | both | HTTP test, UAT |
| AC29 | BR27 | Given Rina added an Employee, when she reads the person in the Group mode, then the answer holds no NIK, bank account, or contract, also not masked | group | HTTP test |
| AC30 | BR28 | Given Sari, then her menu shows "Karyawan" and no "Pengguna"; given Rina, then "Pengguna" lists Group role holders only | both | UI test, UAT |
| AC31 | BR29 | Given the religion Islam, then the holiday is Idulfitri; Kristen and Katolik give Natal | company | service test |
| AC32 | BR30 | Given TK/0 for 2027, when Sari sets K/0 for 2028, then 2027 stays TK/0 | company | HTTP test |
| AC33 | BR31 | Given Budi left on 2027-01-31 and did not come back, when the job runs on 2037-01-31, then nothing changes; on 2037-02-01 his phone and each row in the five tables of `data.md` → Erasure are gone, and his name, number, periods, terms, Jabatan, and Locations stay | - | job test |
| AC34 | BR32 | Given an Employee without a bank account, then the list marks the person as not complete; an Outsourcing person without one is not marked | company | HTTP test |
| AC35 | BR33 | Given any Employee, when the role of the app deletes the row, then the database refuses it | - | DB test |
| AC36 | BR34 | Given Budi's bank account in PT A, when Sari adds or proposes it for another Employee of PT A, then it is refused with his number; PT B can use it | company | HTTP test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Status |
|---|---|---|---|---|---|
| AB1 | Other Company | Sari sends the id of an Employee, a Jabatan, or a Location of PT B | 404 | S09 | planned |
| AB2 | Stolen salary | Sari proposes an account, and approves it with a second request at the same time | 403; the old account stays valid | BR10 | planned |
| AB3 | Race | Two people decide on one proposal at once | One decision; the other 409 | D12 | planned |
| AB4 | Race | Two saves propose the same next number | Two different numbers, or one 409 | D14 | planned |
| AB5 | Copied value | An encrypted NIK is copied to another row | It does not open | ADR 0016 | planned |
| AB6 | Harvest | A person opens the full numbers of many Employees | A limit answers 429, and the audit log names each opening | BR7, S15 | planned |
| AB7 | Rights by date | Sari sets a future Jabatan that gets more rights before its date | The rights at the start are checked again, or the change of rights is refused | BR19 | planned |
| AB8 | Import as a detour | A row holds the Jabatan of an administrator | The preview refuses the row | BR19 | planned |
| AB9 | Formula in a file | A name starts with `=` and the list is downloaded | The cell is text | `export-csv` | planned |
| AB10 | Repeat | The same import is sent twice | The second one adds nobody | S11 | planned |
| AB11 | Take over by a move | Rina moves herself, or a person with more rights than she may give | 403 | S14, BR19 | planned |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| D10, FD04 | The list is `paged` | user |
| D11 | Employees never; numbers and personal data hard, by a job after 10 years | user, BR31 |
| D18, D19 | Each dated row stores its days and its instants, with the zone of the main Location | ADR 0031 |
| S05 | The own record is read only for Jabatan, numbers, and bank account | BR10, BR19 |
| S11 | No `Idempotency-Key` for an add, a proposal, a decision, an end, or a move | the unique number, the identity number, the one open proposal, the one planned move, and the version refuse a repeat. Nothing is paid or sent |
| S14 | An end, a change of a number, a proposal, a rejection, and an access in another Company need a reason | sensitive actions |
| DS-M07 | A lost answer offers "Periksa Data" and no "Kirim Ulang" for an add, a proposal, a decision, an end, and a move | these operations have no `Idempotency-Key` (S11); a repeat is refused, so a check of the data gives the true state |
| S29 | The numbers have their own operations and key, and each opening is in the audit log | ADR 0016, ADR 0017 |
| S27 | `employee:bank_approve` opens the new number of a proposal without `employee:identity` | one key finishes the task |
| J02 | A start on a date is no job; the close of an Account and the change of a binding are | ADR 0031 |
| H06 | Breaking: the Company mode of `/hr/accounts` and three keys go away | user, BR28; `hr-web` is the only caller |
| DS-F04 | Create is a page, a dated change is a sheet | the number of fields |

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | user; Problem and impact |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | BR1 to BR34, AC1 to AC36 |
| CV5 | Data, lifecycle, delete strategy | Clear | BR24, BR31, BR33 |
| CV6 | States and transitions | Clear | BR11, BR23, BR24 |
| CV7 | UX flow and list mode | Clear | The list is `paged` (user) |
| CV8 | Edge, failure, and abuse cases | Clear | AB1 to AB11 |
| CV9 | Integrations and background work | Clear | No outside service; jobs: BR23, BR31 |
| CV10 | Non-functional, privacy, compliance | Clear | Personal data; Legal sources |
| CV11 | Impact on modules and the contract | Clear | Problem and impact → Affected |
| CV12 | Terminology | Clear | Employee exists; the design adds the new terms |
| CV13 | Completion signal | Clear | Acceptance criteria |

## Clarifications

### Session 2027-01-02

- Q: how wide is the first version → A: the basic data, the placement, and NIK, NPWP, and bank account (user)
- Q: what happens when a person moves to another Company → A: a new record there, the same Account (user)
- Q: has each Employee one Jabatan that gives the rights → A: yes. Most people outside HR have no right in the HR app and only read the own data in
  the employee app (user)
- Q: are NIK, NPWP, and bank account encrypted → A: yes, all three (user). This answers question 1 of ADR 0016, except the salary
- Q: is the opening of such a number recorded → A: yes, each one (user). This answers question 1 of ADR 0017 for these data
- Q: how is the number made → A: automatic, and HR can change it (user)
- Q: where do people without an employee record get access → A: "Pengguna" of the Group mode is only for holders of a Group role. "Karyawan" holds
  everybody with a Jabatan (user). This answers Q4 of `docs/qa/2027-01-01-screen-look.md`
- Q: is there an import → A: yes, new Employees only (user)
- Q: how is a returning person recorded → A: the same record, a new period (user)
- Q: where does the superior come from → A: from the structure (user). Two holders: both. None: one level up (user)
- Q: who changes a bank account → A: a person with the right and a reason, and somebody with the right to approve confirms it (user)
- Q: does a first bank account need an approval → A: no, not at creation and not in an import; only a change (user). Weak point 3 stays
- Q: who approves when a Company has one HR person → A: anybody with the right, for example Finance. No way through the Group (user)
- Q: which kinds of employment → A: all, with Outsourcing (user)
- Q: terms over a legal limit → A: a warning, the save works (user)
- Q: which personal data → A: sex, birth, address, marital status, PTKP, religion, and emergency contact. The holiday follows the religion, and
  payroll calculates the THR (user)
- Q: when does the access end → A: after the last day, and at once with a button (user)
- Q: have changes of Jabatan and Location a date → A: yes, also in the future (user)
- Q: which fields are required → A: the core and the NIK (user). A WNA gives a passport number (user)
- Q: when does the Account exist → A: with the Employee (user)
- Q: what does the Group mode do → A: import, add, and move to another Company (user)
- Q: how long is the data kept → A: 10 years after the end, then erased (user)
- Q: how does HR of PT A work in PT B → A: with a Jabatan for access, given by the Group (user)
- Q: who sees personal data → A: an own right; the numbers need one more (user)
- Q: how does the list load → A: numbered pages (user)
- ASSUMPTION: filling an empty bank account after the creation is a change, so it needs an approval → the owner named only creation and import as free
- ASSUMPTION: an Outsourcing person has no bank account, NPWP, or PTKP here → the vendor pays
- Q: what happens with the right rows of a file with a wrong one → A: the import cannot start until every row is right (user). Other imports of the product store the right
  rows; here a person who is left out could not sign in or clock in
- Q: what is a row of an Employee who exists → A: skipped, not wrong (user)
- Q: how is the page of an Employee built → A: one page with five tabs (user)
- Q: two Employees with one bank account → A: refused (user). It adds BR34 and AC36
- Q: how many Employees has the largest Company → A: 500 to 2 000 (user). One import takes at most 2 000 rows per Company
- ASSUMPTION: an import takes the Jabatan and the Location of today, not the old history → nobody asked for it
- ASSUMPTION: a move copies the personal data, the NIK, and the bank account to the new Company → the same person keeps them
- ASSUMPTION: the NIK has 16 digits → [Likely], no official text read
- ASSUMPTION: the key of the encryption comes from the environment. Who keeps it and its copy stays open, and blocks the first deploy (ADR 0016)
- ASSUMPTION: the employment goes on when a contract ends without an action. The list warns from 30 days before → an automatic end would lock out a person by mistake
- ASSUMPTION: before the first day a person can set the password, but not open the employee app → the employment has not started
- ASSUMPTION: a person who comes back needs a new access link → the old password ended with the Account
- ASSUMPTION: the log of readings has a limit of 30 openings per hour and person → no source, a proposal
- ASSUMPTION: the age of a record for BR34 does not matter: also the bank account of a person who left stays taken → it is the sign of a false record
- ASSUMPTION: no screen for the log of readings yet → the question of ADR 0017 who may read it stays open

## Open questions

- Who keeps the encryption key and its copy (at least two people)? — owner: user, blocks: the first deploy
- Who may read the log of readings, and how long is it kept? — owner: user, blocks: the first deploy
- Which legal form has a move between Companies of the Group? — owner: user and a lawyer, blocks: the first real move

## Ready

Ready: 2027-01-02, user — the Definition of Ready holds (`feature-discovery` step 7). The user accepted the ASSUMPTION rows and confirmed the legal
sources.
