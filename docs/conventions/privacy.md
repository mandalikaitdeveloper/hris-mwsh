# Privacy

How this product treats the personal data of employees in Indonesia. **It is not legal advice.** A lawyer confirms each
row marked **[L]** before the first real employee is stored. Checked 2026-12-30.

## 1. Law

| Source | What it asks | State of our check |
|---|---|---|
| UU 27/2022 (UU PDP), Pasal 4 | *Specific* data: health, biometric, genetic, criminal record, children, personal finance. *General* data: name, gender, religion, marital status, and others | read in a transcription [1] |
| Pasal 20 | Each processing has a legal basis: consent, contract, legal duty, vital interest, public task, or a balanced legitimate interest | read [1] |
| Pasal 30, 32 | Correct data and give access within 3 × 24 hours after the request | read [1] |
| Pasal 31 | Keep a record of all processing | read [1] |
| Pasal 34 | An impact assessment before processing with a high risk, for example specific data, large scale, or systematic monitoring | read in part [1] **[L]** |
| Pasal 35, 36 | Protect the data by its risk, and keep it confidential | read [1] |
| Pasal 40 | Stop within 3 × 24 hours after a withdrawal of consent | read [1] |
| Pasal 42 to 44 | End the processing, delete, and destroy when the retention ends, the purpose is reached, or the person may ask it | read [1] |
| Pasal 46 | Report a failure of the protection in writing within 3 × 24 hours to the persons and to the agency: which data, when and how, what is done | read [1] |
| Pasal 53 | A data protection officer in some cases. A ruling of the Constitutional Court (151/PUU-XXII/2024) made one case enough | article read [1]; ruling from a law firm [2] **[L]** |
| Pasal 56 | Conditions for a transfer to another country | read [1] |
| PP 33/2026 | Implements UU PDP. Enacted 2026-07-16, **in force on 2027-01-16**. Details on the record of processing, the impact assessment, breach reports, transfers, and fines up to 2% of yearly revenue | two secondary sources agree on the dates [2] [3]; **the official text was not read** **[L]** |
| The agency for data protection | Receives reports and supervises | the press said in September 2026 that it did not exist yet [4]; check again |

Sources, all opened or found on 2026-12-30:

1. Wikisource, UU 27/2022: <https://id.wikisource.org/wiki/Undang-Undang_Republik_Indonesia_Nomor_27_Tahun_2022>.
   The official page is <https://jdih.komdigi.go.id/produk_hukum/view/id/832/t/undang-undang-nomor-27-tahun-2022>.
2. SIP Law Firm on PP 33/2026: <https://siplawfirm.id/resources/pp-33-2026-pelindungan-data-pribadi>
3. Katadata on the start date:
   <https://katadata.co.id/finansial/makro/6a9979b7c5745/pp-pelindungan-data-pribadi-berlaku-januari-2027-ini-aturan-baru-data-anak>
4. Bisnis.com, 2026-09-08:
   <https://teknologi.bisnis.com/read/20260908/84/2002386/uu-dan-pp-sudah-ada-pengamat-aturan-pdp-belum-efektif-tanpa-lembaga>

Read the article at an official source before a design depends on it. Labor, tax, and social security law can require that
some data is kept. That research belongs to the module that needs the data.

## 2. Classes

| Class | Examples | Rules |
|---|---|---|
| Specific data | health data, biometrics, salary, bank account, data of children, criminal record | own permission key, never in a list by default, masked until asked, the reading is audited when the owner decides so |
| Identity and contact | name, identity number (NIK), tax number, address, phone, email, birth date, religion, marital status, photo | no URL, no log (FS11, S03); shown only where the task needs it |
| Behavior and place | attendance times, location, device data | needs an owner decision before the first use (section 5) |
| Secret | password hash, session token, key | never in an answer, a log, or an export |
| Operational | ids, counts, status, times of the system | free inside the team |

Whether a photo is biometric data depends on its use, for example face matching **[L]**.

## 3. Rules for each design

1. **Purpose first.** Each field with personal data has a purpose in the `Personal data` table of the module README. No
   purpose, no field. "It could be useful" is not a purpose.
2. **Smallest set.** Ask, show, export, and return only what the task needs (FD02).
3. **Permission.** The table names the key that opens the data. An employee sees the own data in `employee-web`.
4. **Company.** Data stays inside its Company (S09). The Group mode never shows operational data of employees (ADR 0008).
5. **Receiver.** The table names every receiver outside the Company, also a mail, storage, or map service.
6. **Retention.** The table names how long, from when, and who decided it. Without an owner decision it says `open`, and
   the module cannot go live.
7. **Audit without values.** An audit row holds ids, field names, and the outcome, never the value (S28). A log line and an
   error report hold neither.
8. **Client storage.** No personal data in `localStorage`, IndexedDB, a cookie, or a service worker cache. A native app
   keeps its token in the secure storage of the platform.
9. **Test data is invented.** Never copy a real employee into a fixture, a screenshot, a prompt, or a bug report.
10. **Automated decisions.** The product never judges a person alone. A score, a duplicate warning, or a fraud signal goes
    to a person who decides.

## 4. Register

Each module README names its rows; this table collects them. A table with personal data without a row here fails the
design review.

| Data | Module | Purpose | Legal basis [L] | Key | Kept | Receivers |
|---|---|---|---|---|---|---|
| Name and email of an HR user | organization | sign-in and recognition | open **[L]** | `account:read`, `account_setup:read` | open, the owner decides before the release | – |

**Retention:** the owner decided no period yet. Do not copy one from an example or a law article into code. A period that
the owner decides is a setting with a job that carries it out (`backend-jobs`).

## 5. Location, photo, biometrics, device

These wait for an owner decision before any use, also as a test on real employees (`AGENTS.md` → Open decisions). The
question to the owner holds:

- the purpose, and why a weaker means is not enough;
- what is stored: the place, or only the answer "inside the area"; the photo, or only the result;
- how long, who sees it, and what happens when the employee refuses or the phone cannot do it;
- the legal basis. Consent of an employee may not be free, because the employer has power over the person **[L]**;
- whether an impact assessment is needed first (Pasal 34) **[L]**.

Facts that hold for each choice: the device sends a claim, not a proof. The server time decides. The app asks for a
permission of the phone only at the action that needs it (DS-EMP08). No tracking in the background.

Decided (owner, 2027-01-02): an HR person who sets up a workplace can press "Lokasi Saat Ini". The page reads the position of that device once and stores
only the point of the workplace (ADR 0029). This decision covers no employee.

## 6. Requests of a person

An employee can ask to see, correct, or delete the own data. The clock of 3 × 24 hours starts with the request.

- `employee-web` shows the own data, so most requests to see need no staff.
- HR needs a way to find all data of one person inside a Company, export it, and correct it. The first module with
  employee data plans it.
- A delete request meets data that another law can require. A person decides, with the reason **[L]**.
- Each step writes an audit row without values.

## 7. When data leaks

A leak is also a loss of access or a wrong change. Start when somebody suspects it, not when it is proven.

1. **Hour 0.** Write down the time and who found it. One person leads. Tell the owner.
2. **Stop it.** Revoke the sessions, the key, or the access. Do not delete a log.
3. **Keep the evidence.** Copy the request log, the audit rows, and the database log to another place.
4. **Measure.** Which Companies, which persons, which fields, since when. The request id joins logs and audit.
5. **Before hour 72.** Tell the persons and the agency (Pasal 46). A lawyer reads the text first; a late lawyer does not
   stop the clock.
6. **After.** Write the cause and the fix. The rule goes to `docs/lessons/`.

## 8. Open, for the owner and a lawyer

- Is each Company its own controller, or are the Companies of the Group joint controllers? Who is the processor?
- Which legal basis holds for each kind of employee data?
- Who is the data protection officer, and is one required?
- In which country is the data hosted, and which outside services receive it?
- How long is each kind of data kept: after employment ends, in the audit log, in request logs, in backups?
- Is an impact assessment needed before the first Company starts?
- What does the official text of PP 33/2026 add for an employer?

## 9. Before the first real employee

- [ ] A lawyer read each row marked **[L]** and the official text of PP 33/2026.
- [ ] Each question of section 8 has an answer in this file.
- [ ] The register has a row for each kind of stored personal data, and none says `open`.
- [ ] The lead, the deputy, the lawyer, the contact of the agency, and the text of a breach notice are written down.
