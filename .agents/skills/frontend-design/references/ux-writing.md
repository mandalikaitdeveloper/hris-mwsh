# UX writing: Indonesian UI text

Rules: DS-W01 to DS-W10, FU08, FU11, FU12. Goal: a person who opens the screen for the first time knows what it shows, what a button
does, and what to do after a problem. Terms come from `docs/product-context.md`.

**Where a text lives.** A sentence or toast → `<feature>.labels.ts`; a sentence of both apps → `UI_TEXT`; a text per API code →
`ERROR_TEXT` (both in `@hris/web-core/messages`); a form message → the Zod schema; a button, label, or column → the component.

## Voice

- "Anda", active, one idea per sentence, at most about 15 words. No "kami", slang, joke, or exclamation mark.
- No "Mohon", "Silakan", or "Maaf": they add no information. Never blame: not "Anda salah mengisi".
- Name the object: "karyawan", "divisi". Never "data" or "item" alone when the screen knows the object.
- Say "pilih", not "klik": a phone has no click.
- HR writes about people. State the fact: "Kontrak berakhir 31 Januari 2027", not "Karyawan habis".
- EMP: no word that only HR staff know. Spell out an abbreviation at its first use.
- One full string per message. A variable holds only a name, a code, or a number, so the sentence stays right for each value.

## Words

| Not | Write |
|---|---|
| sesi berakhir, session expired | Waktu masuk Anda sudah berakhir |
| server, sistem error, error 500 | Terjadi kendala di sistem |
| tidak valid, invalid, format salah | the rule: "Isi tanggal seperti 31/01/2027." |
| sinkronisasi, sync, refresh | Muat Ulang; memperbarui data |
| submit, edit, delete, save | Kirim or Ajukan, Ubah, Hapus, Simpan |
| download, upload, file, link | Unduh, Unggah, berkas, tautan |
| password, username, login, logout | kata sandi, email, Masuk, Keluar |
| search, loading, next, back | Cari, Memuat, Berikutnya, Kembali |
| user, employee, company, role | the term of `docs/product-context.md` |
| admin, administrator, tim IT | "HR perusahaan Anda": the person whom each user contacts, in both apps (owner, 2026-12-31) |
| null, N/A, kosong | "—" in a table; "Belum diisi" on an object page |

**Accepted loan words** (closed list): email, filter, status, CSV, PDF, aplikasi, HR, WhatsApp, QR, and each term of `docs/product-context.md`. Add
one only with the yes of the user.

## Spelling and case

- Title Case for a title, tab, menu, button, label, and column: "Tambah Karyawan". Keep di, ke, dari, dan, atau, yang, untuk, pada,
  and dengan in lower case inside. Both parts of a repeated word get a capital: "Hari-Hari".
- Sentence case for a message, help, placeholder, empty state, headline of a state, and question. Full sentences end with a period;
  titles, labels, buttons, and toasts do not.
- "di" is apart for a place and joined for a passive verb: "di perusahaan ini", "disimpan".
- Three dots mark waiting only: "Menyimpan...". An icon button has an `aria-label` with verb and object: "Hapus baris 3".

## Verbs

| Label | Use when | Not |
|---|---|---|
| Buat | start a document or a process | Tambah |
| Tambah | add a master record, or a line to a list | Buat |
| Ubah | open the edit form | Edit |
| Simpan | save changes of a stored object | Terapkan |
| Terapkan | apply filters or settings | Simpan |
| Ajukan | start an approval | Kirim |
| Setujui, Tolak | decide an approval | Terima |
| Kirim, Kirim Ulang | send to a person; repeat a save after a lost answer, with the same key | Simpan |
| Hapus | destroy a stored object | Keluarkan |
| Keluarkan | remove a link or an unsaved line. Never a person: a contract "berakhir" | Hapus |
| Buang | drop unsaved changes | Hapus |
| Batal | stop a dialog | Batalkan |
| Batalkan <objek> | cancel a business object; its other button is "Kembali" | Batal |
| Aktifkan, Nonaktifkan | change the active state | Hapus |
| Tampilkan, Sembunyikan | open and close a masked value (FS16) | Lihat |
| Tutup | dismiss a message | OK |
| Lanjut, Kembali, Tinjau | steps of a wizard | Next |
| Coba Lagi, Muat Ulang | repeat a failed read; read the newest record or version | Refresh |

A button is verb + object, for example "Tambah Karyawan". The object may drop when the title above it names it: "Simpan".

## Before and after

`<...>` is a value. Objects are examples, not planned modules.

| Place | Before | After |
|---|---|---|
| Page title, subtitle | "Employee Management" · "Kelola data" | "Karyawan" · "Karyawan di PT Contoh. Tambah, ubah, atau akhiri masa kerja." |
| Save | "Submit" | "Simpan" |
| Delete dialog | "Apakah Anda yakin?" [Ya] [Tidak] | "Hapus divisi Keuangan?" · "Divisi ini hilang dari semua pilihan. Tindakan ini tidak dapat dibatalkan." [Batal] [Hapus] |
| Dialog, can be reversed | "Nonaktifkan?" [OK] | "Nonaktifkan akun Budi Santoso?" · "Budi tidak dapat masuk mulai sekarang. Anda dapat mengaktifkannya lagi kapan saja." [Batal] [Nonaktifkan] |
| Leave a changed form | "Data belum disimpan!" | "Buang perubahan?" · "Perubahan yang belum disimpan akan hilang." [Batal] [Buang] |
| Field label, help | "NIK*" | "NIK" · "16 angka, sesuai KTP. Dipakai untuk <tujuan>." |
| Placeholder | the label again | an example: "nama@perusahaan.co.id". Never the only hint |
| Required | "Field is required" | "Nama divisi wajib diisi." |
| Too long, out of range | "Input tidak valid" | "Nama divisi maksimal 100 karakter." · "Tanggal selesai harus setelah tanggal mulai." |
| Already used | "Duplicate entry" | "Nama divisi ini sudah dipakai. Gunakan nama lain." |
| Success | "Data berhasil disimpan!" | "Divisi disimpan" |
| Empty, first use | "No data" | "Belum ada divisi" · "Tambahkan divisi pertama untuk mulai mengelompokkan karyawan." [Tambah Divisi] |
| Empty, filter | "Data tidak ditemukan" | "Divisi tidak ditemukan" · "Ubah pencarian atau filter." [Hapus Filter] |
| No permission | "403 Forbidden" | "Anda tidak memiliki akses ke halaman ini" · "Hubungi HR perusahaan Anda jika membutuhkannya." |
| Loading | "Loading..." | a skeleton; for a screen reader "Memuat daftar divisi" |
| Changed elsewhere | "Conflict 409" | "Data ini sudah berubah. Muat ulang untuk melihat data terbaru." [Muat Ulang] |
| Answer lost, with a key (S11) | "Gagal menyimpan" | "Status penyimpanan belum pasti. Pilih Kirim Ulang untuk memastikan. Data tidak akan tersimpan dua kali." [Periksa Data] [Kirim Ulang] |
| Answer lost, without a key | "Gagal menyimpan" | "Koneksi terputus sebelum penyimpanan terkonfirmasi. Periksa daftar divisi sebelum menyimpan lagi." |
| Saved, list not fresh | – | "Divisi disimpan, tetapi daftar belum diperbarui." [Muat Ulang] |
| Signed out by time | "Session expired" | "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan." |
| Before that (ADR 0019) | – | "Anda akan keluar dalam <2 menit>" · "Pilih Tetap Masuk agar isian Anda tidak hilang." [Keluar] [Tetap Masuk] |
| Too many attempts | "429" | "Terlalu banyak percobaan. Tunggu beberapa saat, lalu coba lagi." |
| Maintenance | "503" | "Aplikasi tidak dapat digunakan untuk sementara. Coba lagi beberapa menit lagi." |
| Defect | "Error: undefined" | "Terjadi kendala di sistem. Coba lagi. Kode bantuan: 7F3A91C2." |
| Bulk, before | – | "2 dari 5 karyawan tidak dapat diproses. Proses 3 karyawan lainnya?" [Batal] [Proses 3 Karyawan] |
| Bulk, partial result | "Selesai dengan error" | "3 karyawan diproses, 2 belum" · per row: "Budi Santoso: kontrak sudah berakhir. Perbarui kontrak, lalu proses lagi." |
| Import row | "Row 14: invalid value" | "Baris 14, kolom Tanggal Masuk: isi tanggal seperti 31/01/2027." |
| Group action | "Terapkan" [OK] | "Terapkan ke 3 perusahaan?" · "PT A, PT B, dan PT C. Pengaturan lama di perusahaan itu diganti." [Batal] [Terapkan] |
| Masked value | "****" | "•••• 1234" [Tampilkan], `aria-label` "Tampilkan nomor rekening Budi Santoso" |

### `employee-web`

| Case | Text |
|---|---|
| No network | "Tidak ada koneksi. Anda belum dapat mengirim data." |
| New version | "Versi baru tersedia. Simpan pekerjaan Anda, lalu muat ulang." [Muat Ulang] |
| Install | "Pasang aplikasi ini agar lebih cepat dibuka dari layar utama." [Pasang] [Nanti] |
| Install on iOS | "Pilih Bagikan, lalu Tambah ke Layar Utama." |
| Before a permission | the purpose that the owner decided: "Lokasi dipakai untuk <tujuan>, hanya saat Anda menekan tombol ini." [Lanjut] |
| Permission refused | "Akses lokasi belum diizinkan. Buka pengaturan peramban, izinkan lokasi, lalu coba lagi." [Coba Lagi] |
| Recorded time | "Tercatat pukul 08.30 WITA": only after the answer, with the time of the API (DS-EMP09) |

## Dates, numbers, names

Use `@hris/web-core/format` (FD08). Never build one of these by hand.

| Value | Form | Note |
|---|---|---|
| Date | "31 Jan 2027" in a table, "31 Januari 2027" in a sentence | the field accepts `31/01/2027` |
| Time | "08.30 WITA" | a point, and the zone for each time of record |
| Range | "1–5 Februari 2027" | en dash without spaces |
| Duration | "1 jam 20 menit" | never "1.33 jam" |
| Number, percent | "1.250", "12,5%" | |
| Rupiah | "Rp1.500.000", "-Rp2.000" | no space after "Rp" |
| Phone | "+62 812-3456-7890" | keep it as text |
| Code, account, NIK, year | "0012", "2027" | never a thousands point |
| Count | "3 karyawan", "Belum ada karyawan" | no "karyawan-karyawan"; "seorang" is not needed |
| Relative time | "5 menit lalu" only for a hint | a record shows the exact time |

- A name has any length and can be one word. Never split it, never ask for a last name, never change its capitals, and let it wrap.
- Cut only secondary text, at the end, with the full text one step away. Never cut a number, a code, a date, or a button.

## Check a text

1. Read it without the screen. Does it name the object and the next step?
2. Does the button repeat the verb of the question?
3. Is each word on this page or in `docs/product-context.md`?
4. Does the system really do what the text promises (DS-W09)?

## Sources (read 2026-12-31)

- EYD V: titles and "Anda" <https://ejaan.kemendikdasmen.go.id/eyd/penggunaan-huruf/huruf-kapital/>, time and thousands
  <https://ejaan.kemendikdasmen.go.id/eyd/penggunaan-tanda-baca/tanda-titik/>, numbers and "Rp5.000,00"
  <https://ejaan.kemendikdasmen.go.id/eyd/penulisan-kata/angka-dan-bilangan/>. A count in the UI stays a digit, also below ten: a
  list and a table are read faster that way. That is a choice of this product.
- KBBI <https://kbbi.kemendikdasmen.go.id>: check a doubtful word here. It has "pos-el"; this product keeps "email", because it is the
  word that employees use **[Likely]**.
- Error texts: <https://design-system.service.gov.uk/components/error-message/>, WCAG 2.2 SC 3.3.1, 3.3.3, 3.3.4. Neutral verbs:
  <https://learn.microsoft.com/en-us/style-guide/procedures-instructions/describing-interactions-with-ui>. A verb on each action:
  <https://www.sap.com/design-system/fiori-design-web/> (UX writing).
