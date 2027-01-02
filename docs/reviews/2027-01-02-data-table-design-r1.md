# DESIGN review, round 1: the shared data table

Commit: `825d128` · Date: 2027-01-02 · Reviewer: Codex CLI under Orca, `gpt-6-luna`, effort medium · Author: Claude Code

## Dispositions

| Id | Severity | Disposition |
|---|---|---|
| F1 | medium | accepted: BR2, AC2, and the copy table separate the report buttons from the toolbar |
| F2 | medium | accepted: plain link with `noopener`, "ready" before the data, a text without an answer. No text for a blocked pop-up: a plain link is not blocked (`print-report`) |
| F3 | medium | accepted: the list query marks what is implemented and what is planned |
| F4 | low | rejected: FA16 says "A heavy part (chart, editor) loads when it is needed" (`frontend-dev-flow/references/rules.md:32`) |

## Reply

Verdict: REVISE  
Summary: [Certain] Ada dua kontradiksi medium pada tampilan dan alur cetak, serta dokumentasi parameter paging yang masih menyebut cursor. Desain perlu memperjelas ketiganya sebelum disetujui.

Findings:
- id: F1
  severity: medium
  rule: DS-B02
  path: docs/plans/2027-01-02-data-table.md:177
  evidence: Baris salinan UI menyatakan toolbar tampil “always”, tetapi baris 168 menyatakan “CSV” dan “Cetak” tidak tampil tanpa hak ekspor. AC12 juga mensyaratkan keduanya tersembunyi.
  fix: Nyatakan toolbar selalu tampil, tetapi tombol ekspor hanya tampil saat hak ekspor tersedia; sesuaikan kriteria penerimaan dan salinan UI.

- id: F2
  severity: medium
  rule: FS01
  path: docs/plans/2027-01-02-data-table.md:169-170
  evidence: Alur cetak membuka tab baru lalu mengirim data melalui `BroadcastChannel`, tetapi tidak menetapkan `noopener` atau handshake “ready” sebelum mengirim. `print-report` mensyaratkan keduanya; tanpa handshake, data bisa terkirim sebelum tab cetak berlangganan.
  fix: Tetapkan tautan tab baru dengan `noopener`, handshake kesiapan sebelum mengirim payload, dan teks saat popup diblokir.

- id: F3
  severity: medium
  rule: D10
  path: docs/modules/company/api.md:66
  evidence: Bagian “List query” masih mendokumentasikan `cursor, limit`, sementara baris 42 menyatakan cursor keluar dan baris 38 menambahkan `page`, `limit`, dan `sort`.
  fix: Perbarui tabel “List query” agar parameter lama tidak bertentangan dengan kontrak bernomor yang direncanakan.

- id: F4
  severity: low
  rule: FA16
  path: docs/plans/2027-01-02-data-table.md:150
  evidence: “It loads when it opens” pada panel kolom dikutip sebagai FA16, tetapi katalog FA16 mengatur anggaran ukuran JavaScript route, bukan pemuatan saat panel dibuka.
  fix: Hapus rujukan FA16 atau ganti dengan aturan yang benar-benar mencakup pemuatan tertunda panel.

Coverage: AGENTS.md dan docs/product-context.md; seluruh plan dan ADR 0028; seluruh delta diff; seluruh docs/modules/company/{api,ui}.md dan docs/modules/organization/{api,ui}.md; implementasi DataTable, people repository/service, company repository, pagination, dan audit; aturan table-report, print-report, rbac, bagian Lists/Actions/Components di DESIGN.md, serta baris katalog backend dan frontend yang relevan.  
Limitations: Tidak menjalankan tes sesuai instruksi.
