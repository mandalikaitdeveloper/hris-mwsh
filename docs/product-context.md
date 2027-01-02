# HRIS Product Context

Read this before you design, plan, or build anything in the product domain. It owns the product identity, the
vocabulary, and the boundaries. It is not a backlog: the owner names the next module (`docs/prd/README.md`).

## Product

HRIS is a human resource information system. HR staff manage the employees of several companies in one group.
Employees use their own data in a separate app, attendance first.

The product has no built-in organization or brand. The name, logo, and legal data of a group or company are
data of the deployment. Never write them in code.

**State:** the sign-in of both apps, the setup of the Group and its Companies, and the organization with the rights and the HR people are built. No other module
is. The product is not released and no database holds data to keep. A schema change may
replace a table and reset the development database. This ends at the first release or the first deployment.

## Structure

```mermaid
flowchart TD
  G["Group (Grup): one deployment"] --> C1["Company A"]
  G --> C2["Company B"]
  C1 --> E1["Employees and operational data of A"]
  C2 --> E2["Employees and operational data of B"]
```

## Vocabulary

One term has one meaning. Code uses the English term. The UI uses the Indonesian term.

| Term (code) | UI | Meaning |
|---|---|---|
| Group | Grup | The whole deployment: the parent of all Companies. Also the name of the setup mode |
| Company | Perusahaan | A legal company in the Group, and the boundary of operational data |
| Active context | – | What a browser tab of the HR app works in: one Company, or the Group mode |
| Group mode | Grup | Setup work for several Companies at once. It holds no operational data |
| Account | Akun | A sign-in: credentials, status, and permissions |
| Employee | Karyawan | A person who works in one Company. An Employee can have an Account |
| HR app | Aplikasi HR | `apps/hr-web`, for HR management. Each operation needs a permission key |
| Employee app | Aplikasi Karyawan | `apps/employee-web`, a PWA where a person sees only the own data. Native Android, then iOS, come later (ADR 0005) |
| Sign-in name | Nama Pengguna | Three letters that sign an Account in, beside the email |
| Authenticator app | Aplikasi Autentikator | The app on a phone that shows the verification code |
| Verification code | Kode Verifikasi | Six digits of the authenticator app for the HR app |
| Recovery code | Kode Cadangan | A code that works once when the phone is gone |
| Trusted device | Perangkat Tepercaya | A browser that needs no verification code for 30 days |
| Permission key | Hak akses | The right to do one task (ADR 0011) |
| Division | Divisi | A part of one Company, in a tree |
| Position | Posisi | A level of the Group with a rank, for example Manager |
| Company role | Jabatan | One Division with one Position in one Company. It holds the rights there |
| Group role | Role Grup | A named set of setup rights for every Company |
| HR user | Pengguna | A person with a Jabatan or a Group role, in the HR app. In code an Account |
| Location | Lokasi | A place of one Company where people work: an office, an outlet, a warehouse, a factory, or another one. It has its own time zone |

Add a term in the change that designs its module. Do not add a term for a module that nobody asked for.

## Invariants

1. **Company isolation.** Operational data belongs to one Company. A request for data of another Company answers
   404 (S09, ADR 0009).
2. **Group mode is for setup.** Employee import, working hours, and settings are examples of setup work.
   Attendance, leave, overtime, and payroll are operational and exist only inside one Company (ADR 0008).
3. **Comparison stays inside a Company.** A duplicate or fraud check never compares employees of two Companies.
4. **An employee sees only the own rows** in the employee app. The API takes the person from the session, never
   from the request (S05).
5. **The server decides** status, money, balances, and owner fields. The client sends choices and text (S10).
6. **Every change has an actor.** Each mutation writes an audit entry in the same transaction (S02).
7. **Employee data is personal data.** Identity numbers, salary, health data, bank accounts, photos, and locations
   need a purpose, a permission, and a retention period (`docs/conventions/privacy.md`).

## Out of scope until the owner decides

- Several Groups in one installation.
- Reports of operational data across Companies.
- The start of the native apps, and a public API.

## Business rules

Labor law, tax, and social security rules change. A module design cites the current official source and its date.
The owner confirms each rule. Never write a rate, a quota, or a legal limit from memory.
