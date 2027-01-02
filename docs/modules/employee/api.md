# Employee — API

Status of every operation: planned. After the contract lock, `apps/api/openapi.json` is the source of truth.

Company mode: base `/hr/employees`. Group mode: base `/hr/group/companies/{company_id}/employees`; its setup reason is that one place prepares the
people of every Company. A Company that the actor may not use answers 404. Each operation also answers 401, 403, 404, 422, and 504.

## Company mode

| Method | Path below the base | Purpose | Permission | Success | More errors |
|---|---|---|---|---|---|
| POST | `/search` | Numbered list | `employee:read` | 200 | – |
| POST | `/export`, `/print` | CSV, or JSON for the print page | `employee:export` | 200 | 409, 429, 503 |
| GET | `/guests` | People of another Company with an access Jabatan here | `employee:read` | 200 | – |
| GET | `/number-format` | Format and next number | `employee:write` | 200 | – |
| PUT | `/number-format` | Change the format | `employee:write` | 200 | 409 |
| POST | `/terms/check` | Warnings of the legal limits; stores nothing | `employee:write` | 200 | – |
| POST | – | Add, with Account, Jabatan, and Location | `employee:write` | 201 | 409 |
| GET | `/{employee_id}` | Name, work, superiors, and what is missing | `employee:read` | 200 | – |
| PATCH | `/{employee_id}` | Name, number, phone | `employee:write` | 200 | 409 |
| GET | `/{employee_id}/history` | Each dated row | `employee:read` | 200 | – |
| POST | `/{employee_id}/roles` | New Jabatan from a date | `employee:write` | 201 | 409 |
| PUT, DELETE | `/{employee_id}/roles/{assignment_id}` | Correct a row; take back one that has not started | `employee:write` | 200, 204 | 409 |
| POST | `/{employee_id}/locations` | New main or additional Location from a date | `employee:write` | 201 | 409 |
| PUT, DELETE | `/{employee_id}/locations/{assignment_id}` | Correct a row; take back one that has not started | `employee:write` | 200, 204 | 409 |
| POST | `/{employee_id}/terms` | New terms, or an extension | `employee:write` | 201 | 409 |
| PUT | `/{employee_id}/terms/{terms_id}` | Correct a row | `employee:write` | 200 | 409 |
| POST | `/{employee_id}/end` | Last day and reason; `close_now` | `employee:end` | 200 | 409 |
| DELETE | `/{employee_id}/end` | Take back an end that has not passed | `employee:end` | 204 | 409 |
| POST | `/{employee_id}/return` | New employment period | `employee:end` | 201 | 409 |
| GET, PUT | `/{employee_id}/personal` | Personal data | `employee:personal` | 200 | 409 |
| PUT | `/{employee_id}/personal/ptkp/{year}` | PTKP of one tax year | `employee:personal` | 200 | 409 |
| GET, PUT | `/{employee_id}/identity` | Masked numbers; change NIK, passport number, or NPWP with a reason | `employee:identity` | 200 | 409 |
| POST | `/{employee_id}/identity/reveal` | One full number: `nik`, `passport`, `npwp`, or `bank_account` | `employee:identity` | 200 | 429, 503 |
| GET | `/{employee_id}/bank-account` | The masked bank account and the open proposal | `employee:bank_propose` | 200 | – |
| POST | `/{employee_id}/bank-changes` | Propose a bank account | `employee:bank_propose` | 201 | 409 |
| POST | `/bank-changes/{change_id}/withdraw` | Take back the own proposal | `employee:bank_propose` | 200 | 409 |
| GET | `/bank-changes`, `/bank-changes/{change_id}` | Open proposals; one of them, masked | `employee:bank_approve` | 200 | – |
| POST | `/bank-changes/{change_id}/reveal` | The full new number | `employee:bank_approve` | 200 | 429, 503 |
| POST | `/bank-changes/{change_id}/approve`, `/bank-changes/{change_id}/reject` | Decide | `employee:bank_approve` | 200 | 409 |

## Group mode

| Method | Path below the base | Purpose | Permission | Success | More errors |
|---|---|---|---|---|---|
| POST | `/search` | Numbered list | `employee_setup:read` | 200 | – |
| GET | `/{employee_id}` | Name, work, access in other Companies | `employee_setup:read` | 200 | – |
| GET | `/number-format` | Next number | `employee_setup:write` | 200 | – |
| POST | `/terms/check` | Warnings of the legal limits | `employee_setup:write` | 200 | – |
| POST | – | Add | `employee_setup:write` | 201 | 409 |
| POST, DELETE | `/{employee_id}/transfer` | Move to another Company from a date; take back a move that has not started | `employee_setup:transfer` | 201, 204 | 409 |
| PUT, DELETE | `/{employee_id}/access/{target_company_id}` | Give, replace, or take a Jabatan for access in another Company | `employee_setup:assign` | 200, 204 | 409 |

## Import

Bases `/hr/employees/imports` (`employee:import`) and `/hr/group/employees/imports` (`employee_setup:import`). The six operations equal the import of the
module `location`. Differences:

- `start` takes no `existing`. It is 409 `invalid_state` while the run or a run of its batch has a wrong row (BR26).
- A row whose number and NIK (or passport number) belong to the same stored Employee counts as `existing` and is skipped. When only one of both
  matches, or they match two people, the row is wrong.
- The wrong rows hold the line, the column, and the reason. No value of the file is stored or returned.
- An empty number takes the next one of the format, in the order of the file, when the worker writes.

| Column | Required | Rule |
|---|---|---|
| Kode Perusahaan | Group only | code of an active Company |
| Nama, Tanggal Mulai, Jenis Kerja | yes | as in the form; a date is `31/01/2027` |
| Nomor Karyawan | no | empty: the next one |
| Kewarganegaraan | no | WNI or WNA; empty: WNI |
| NIK, Nomor Paspor | one of both | NIK of 16 digits; `3,2E+15` is wrong |
| Divisi, Posisi | yes | names; together one Jabatan. The same name below two parents needs "Divisi Induk" |
| Divisi Induk | no | name of the parent |
| Kode Lokasi | yes | code of an active Location |
| Tanggal Akhir | for Kontrak and Magang | – |
| Akhir Masa Percobaan, Nama Vendor | by kind | as in the form |
| Telepon, Jenis Kelamin, Tempat Lahir, Tanggal Lahir, Alamat, Status Perkawinan, Agama, PTKP, NPWP | no | as in the form; PTKP is for the current tax year |
| Bank, Nomor Rekening, Nama Pemilik Rekening | all or none | as in the form |
| Nama Kontak, Hubungan, Telepon Kontak | all or none | as in the form |

## Options endpoints

| Path | Used by task | Fields behind the label |
|---|---|---|
| `/hr/locations/options`, `/hr/group/companies/{company_id}/locations/options` (module `location`) | `employee:read`, `employee:write`; `employee_setup:read`, `employee_setup:write`, `employee_setup:transfer` | name; the hint is the code; active ones only |
| `/hr/organization/roles/options` and its Group twin, which exist | `employee:write`, `employee:end`; `employee_setup:write`, `employee_setup:transfer`, `employee_setup:assign` | "Division · Position" |
| `/hr/organization/divisions/options` (module `organization`) | `employee:read` | name; the hint is the parent |
| `/hr/group/companies/options`, which exists | each key of `employee_setup` | name and code |
| `/hr/banks/options` | `employee:write`, `employee:bank_propose`; `employee_setup:write` | name of the bank |

## Request rules

- Each change sends the `version` of the Employee. Each one raises it (D12).
- `valid_from` of a Jabatan or a Location lies in an employment period, and after the start of the row that it follows. The new row ends the one before.
- An answer never holds a full number, except the two `reveal` operations. They answer with `Cache-Control: no-store`.
- Every change of the own record is 403.
- The filter of a Division includes the Divisions below it. `terms/check` and a new row of terms take an optional `extends_id`.
- A person is complete with a phone, sex, birth place and date, address, marital status, religion, emergency contact, a PTKP of any year, and a bank account. Outsourcing needs no PTKP and no bank account.
- `reveal`: 30 per hour per Account, for both operations together (S15). Each call writes one audit entry before the answer.
- Adding: the same limit as for a person today, 30 per minute per Account.
- `warnings` has a code, the limit, and the article. A warning never stops a save (BR14).
- `state` is `upcoming`, `active`, `leaving`, or `left`. The server computes it from the employment period.
- The Group mode takes the personal data, the numbers, and the bank account of a new Employee, and never returns them (BR27).
- A move copies them on the server. The request does not hold them.

## Error codes

| Code | Status | Meaning |
|---|---|---|
| `number_taken` | 409 | The number exists or existed in the Company |
| `identity_taken` | 409 | NIK or passport number of another Employee of this Company; the detail has the number of that Employee |
| `bank_account_taken` | 409 | The bank account belongs to another Employee of this Company, or to an open proposal (BR34) |
| `period_overlap` | 409 | The dates overlap another row |
| `outside_employment` | 409 | The date lies outside the employment |
| `change_open` | 409 | An open proposal exists |
| `invalid_state` | 409 | A decided proposal, an ended employment, a move that has started |
| `stale_version` | 409 | Somebody changed the Employee in between |
| `permission_denied` | 403 | Also: a Jabatan that the actor may not give, the own Jabatan, the own bank account, the own proposal |

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2027-01-02 | New operations and references | no |
| 2027-01-02 | The operations of `/hr/accounts` in the Company mode for list, report, add, detail, change, and Jabatan go away. Link, sessions, and access state stay. `hr-web` is the only caller and changes too | **yes** |
| 2027-01-02 | `/hr/group/accounts` lists the holders of a Group role only, and adds a person with a Group role only. `PUT` and `DELETE …/companies/{company_id}/role` go away: `…/access/…` replaces them | **yes** |
| 2027-01-02 | The keys `account:read`, `account:write`, and `account:export` go away. `account:access` moves to the module "Karyawan" of the rights editor | **yes** |
