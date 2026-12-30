# UX writing: Indonesian UI text

Rules: DS-W01 to DS-W05, FU08. Terms come from `docs/product-context.md` and `<feature>.labels.ts`.

## Principles

- One term has one meaning. Name the object: "karyawan", "divisi". Never "data" or "item" alone.
- Write one full string per message. Variables hold only names, codes, and numbers.
- Say how to fix it. Never blame the user.
- Short, active sentences. No slang, joke, or exclamation mark. Avoid "Mohon" and "Silakan".
- HR writes about people. Use neutral, factual words: "Kontrak berakhir 31 Januari 2027", not "Karyawan habis".
- EMP: speak to the person with "Anda". Use no abbreviation that only HR staff know.

## Casing and punctuation

| Text | Casing | End |
|---|---|---|
| Title, tab, menu, button, label, column | Title Case: "Tambah Karyawan" | no period, no colon |
| Message, help, placeholder, empty state | Sentence case | period after a full sentence |
| Question | Sentence case: "Hapus divisi Keuangan?" | question mark |

- Title case keeps di, ke, dari, dan, yang, untuk, and dengan in lower case.
- A count on a button is in parentheses: "Hapus (3)".
- An ellipsis marks wait text only: "Menyimpan...".

## Action verbs

| Label | Use when | Not |
|---|---|---|
| Buat | start a document or a process | Tambah |
| Tambah | add a master record, or a line to a list | Buat |
| Ubah | open the edit form | Edit |
| Simpan | save changes of a stored object | Terapkan |
| Terapkan | apply filters or settings | Simpan |
| Ajukan | start an approval | Kirim |
| Setujui, Tolak | decide an approval | Terima |
| Kirim | send something to a person or another system | Ajukan |
| Kirim Ulang | repeat a save after a lost answer, with the same key | Simpan |
| Hapus | destroy a stored object | Keluarkan |
| Keluarkan | remove a link or an unsaved line. Never for a person: a contract "berakhir" | Hapus |
| Buang | drop unsaved changes | Hapus |
| Batal | stop a dialog | Batalkan |
| Batalkan <objek> | cancel a business object; its other button is "Kembali" | Batal |
| Aktifkan, Nonaktifkan | change the active state | Hapus |
| Tutup | dismiss a message | OK |
| Lanjut, Kembali, Tinjau | steps of a wizard | – |
| Coba Lagi, Muat Ulang | repeat a failed read; read the newest record | – |

An icon-only button has an `aria-label` that starts with the verb.

## Messages

| Message | Pattern | Example |
|---|---|---|
| Success toast | object + passive verb, no "berhasil" | "Divisi disimpan", "Karyawan ditambahkan" |
| Required | label + "wajib diisi." | "Nama wajib diisi." |
| Field error | how to fix it | "Maksimal 64 karakter." |
| Failed save | what happened, what to do | "Divisi tidak dapat disimpan. Periksa isian yang ditandai." |
| Confirmation | verb + object + "?" | "Nonaktifkan akun Budi?" |
| Warning | effect, then the question | "Akses akun ini langsung berakhir. Nonaktifkan?" |
| Lost answer | title and text | "Status penyimpanan belum pasti". "Server belum menjawab. Pilih Kirim Ulang untuk memastikan. Data tidak akan tersimpan dua kali." |
| Saved, refresh failed | | "Divisi disimpan. Data terbaru gagal dimuat." |
| Changed elsewhere | | "Data ini sudah berubah." |
| No permission | | "Anda tidak memiliki akses ke halaman ini." |
| Technical error | with the request id | "Terjadi kesalahan. Coba lagi. Kode: 7F3A…" |

- Never write "Input tidak valid", "Apakah Anda yakin", "Ya", or "OK".
- Never show an error code of the API, a stack trace, or a field name (FS06). The request id is allowed for support.
- "Data tidak akan tersimpan dua kali" is true only for an operation with an `Idempotency-Key` (S11). Leave it out
  otherwise.

## Numbers, dates, names

- Format with the helpers of `packages/web-core` (FD08): "31 Januari 2027", "08.30 WIB", "Rp 1.500.000".
- Every time of record shows its time zone when Companies work in several zones.
- The count stands before the noun: "3 karyawan".
- Names have any length and can be one word. Never split a name, never require a last name, and allow a wrap.
