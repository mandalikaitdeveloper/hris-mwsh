# Review: API foundation and sign-in, DESIGN, round 1

- Reviewed commit: `63c6719`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Four medium, two low

```text
Verdict: REVISE  
Summary: Enam celah desain: empat medium, dua low. HEAD cocok dengan commit yang diminta; belum ada kode aplikasi.

Findings:
- id: F1
  severity: medium
  rule: S01
  path: docs/architecture/0022-sign-in-and-rights.md:29-30
  evidence: ADR memberi route own-account `x-permission: session`, sedangkan desain menyebut route itu tanpa key (`docs/modules/auth/README.md:175-176`). Guard rujukan memanggil `a.Require("session")` untuk setiap key HR (`.agents/skills/backend-dev-flow/references/platform-request.md:235-242`). Sesi HR valid tanpa key `session` akan mendapat 403.
  fix: Tetapkan `session` sebagai akses khusus yang lolos hanya dengan sesi HR valid, atau dokumentasikan dan jamin pseudo-key itu bagi setiap akun HR.

- id: F2
  severity: medium
  rule: D16
  path: docs/architecture/0015-company-of-an-employee-session.md:41-45
  evidence: README mensyaratkan dua policy untuk `account_company_roles` (`docs/modules/auth/README.md:175`), tetapi ADR 0015 hanya memberi SQL untuk `account_employees` lalu menyebut model policy hak HR sebagai keputusan terpisah. Tabel role Company sudah dibutuhkan untuk otorisasi (`docs/modules/auth/data.md:40`). Saat Authenticator membaca hak sebelum Company diketahui, akses RLS tabel role belum terdefinisi.
  fix: Definisikan dan uji policy `account_company_roles` untuk konteks Account dan Company, termasuk operasi baca/tulis serta grant yang diperlukan.

- id: F3
  severity: medium
  rule: D13
  path: docs/modules/auth/data.md:47
  evidence: Indeks unik menganggap link masih terbuka selama `used_at` dan `voided_at` null. Flow menyatakan link menjadi expired setelah batas waktu dan mengakhiri status itu (`docs/modules/auth/flow.md:76-86`). Link expired disimpan 30 hari (`docs/modules/auth/data.md:72`), sehingga pembuatan link baru dalam periode itu tetap melanggar indeks jika link lama belum di-void.
  fix: Definisikan transisi atomik yang menandai link expired sebagai void sebelum penerbitan baru, atau ubah model agar expired link tidak menghalangi link baru.

- id: F4
  severity: medium
  rule: S02
  path: docs/modules/auth/flow.md:31-37
  evidence: Flow membuat sesi saat sign-in dan memperbarui state faktor/trusted device, tetapi tidak menetapkan audit side effect. API juga memiliki sign-out, handoff, penghapusan trusted device, dan penggantian recovery codes (`docs/modules/auth/api.md:18-27`). Jika operasi berhasil, desain belum memenuhi kewajiban audit untuk setiap mutasi.
  fix: Cantumkan audit dalam transaksi untuk setiap perubahan state autentikasi; simpan ID dan hasil saja, tanpa token atau nilai personal.

- id: F5
  severity: low
  rule: -
  path: docs/modules/auth/data.md:36
  evidence: `accounts.display_name` menyimpan nama akun tanpa Employee (`docs/modules/auth/data.md:59`), tetapi tabel Personal data README hanya mencatat nama Employee, email, dan username (`docs/modules/auth/README.md:64-69`). Tujuan, akses, penerima, dan retensi `display_name` tidak ditetapkan; aturan privasi meminta tujuan per field (`docs/conventions/privacy.md:51-58`).
  fix: Tambahkan baris Personal data untuk `display_name` dengan tujuan, akses, penerima, dan retensi, atau hapus field bila tidak diperlukan.

- id: F6
  severity: low
  rule: BR3
  path: docs/modules/auth/README.md:92,123
  evidence: BR3 mensyaratkan email unik tanpa membedakan huruf besar-kecil, tetapi AC3 hanya menguji kapitalisasi username. Tidak ada contoh yang memastikan email kapital diterima atau variasi kapitalisasi duplikat ditolak.
  fix: Tambahkan AC untuk sign-in email dengan kapitalisasi berbeda dan penolakan email duplikat yang hanya berbeda kapitalisasi.

Coverage: Dibaca sampai akhir: `AGENTS.md`; `docs/product-context.md`; `docs/modules/auth/README.md`, `data.md`, `flow.md`, `api.md`; ADR `0022-sign-in-and-rights.md`, `0015-company-of-an-employee-session.md`, `0010-sessions.md`, `0009-row-level-security.md`, `0008-company-context.md`, `0011-one-key-one-task.md`, `0019-session-end-with-an-open-form.md`; `.agents/skills/backend-auth/SKILL.md`, `.agents/skills/backend-auth/references/implementation.md`, `.agents/skills/backend-dev-flow/references/rules.md`, `.agents/skills/backend-dev-flow/references/platform-request.md`, `.agents/skills/backend-dev-flow/references/rules/security.md`; `docs/conventions/privacy.md`.

Limitations: Review statis dokumen. Tidak ada kode aplikasi untuk diperiksa; tidak menjalankan tes atau runtime.
```

Dispositions: all accepted.

- F1: ADR 0022 defines an own route group whose guard never calls `Require`. `session` is no key.
- F2: ADR 0022 holds the two policies and the grants of `account_company_roles`, with a policy test.
- F3: the issue of a link voids each open link first, an expired one included, under the lock of the Account row.
- F4: `flow.md` → Audit lists the entry of each change.
- F5: `display_name` has its row in the personal data table.
- F6: AC36.

Found by the author while fixing: the policy hides the roles of a target in other Companies, so the check of AB4 could not work.
`flow.md` → Rights of a target now has the order of locks and settings. New owner decisions of the same day: BR7 (12 hours, sliding employee
session) and BR25.
