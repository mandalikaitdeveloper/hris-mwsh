# Employee — UI

Status of every item: planned. Design rules: `docs/DESIGN.md`. Feature code: the feature `employee` of `apps/hr-web`.

One set of components serves both modes. The Group mode shows less (BR27) and adds the choice of a Company.

## Screen flow

```mermaid
flowchart LR
  list["Company: list"] -->|"Tambah Karyawan"| new["New Employee"]
  list -->|"Impor"| imp["Import wizard"]
  list -->|"Detail"| page["Employee, five tabs"]
  list -->|"tab"| appr["Persetujuan Rekening"]
  appr -->|"Periksa"| decide{{"Sheet: decision"}}
  new -->|"save"| page
  page -->|"Akhiri Kerja"| endd{{"Sheet: end"}}
  page -->|"Ubah Jabatan, Lokasi, Kontrak"| dated{{"Sheet: dated change"}}
  glist["Group: list"] -->|"Detail"| gpage["Group: Employee"]
  gpage -->|"Pindahkan"| move{{"Sheet: move"}}
```

Entry points: Company HR starts at the menu "Karyawan" of a Company, a Group admin at "Karyawan" of the Group mode. The Group list also opens the
new page and the wizard.

## Screens

`<co>` stands for `/c/$companyId`.

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) |
|---|---|---|---|---|---|---|
| `<co>/employees` | hr-web | company | List, with the tabs Karyawan, Dari PT Lain, Persetujuan Rekening | list; the third tab is a worklist | `employee:read`; third tab `employee:bank_approve` | Tambah, Format Nomor (`employee:write`); Impor (`employee:import`); CSV, Cetak (`employee:export`) |
| `<co>/employees/new` | hr-web | company | New Employee | object page | `employee:write` | Tambah |
| `<co>/employees/$employeeId` | hr-web | company | One Employee; `tab` in the URL | object page with tabs | `employee:read`, and one key per tab | see Elements |
| `<co>/employees/import`, `<co>/employees/import/$importId` | hr-web | company | Import | wizard | `employee:import` | Unduh Template, Periksa Berkas, Impor |
| `/group/employees` | hr-web | group: prepares the people of several Companies | Employees of the chosen Company | list | `employee_setup:read` | Tambah (`employee_setup:write`), Impor (`employee_setup:import`) |
| `/group/employees/$companyId/new` | hr-web | group: the same reason | New Employee | object page | `employee_setup:write` | Tambah |
| `/group/employees/$companyId/$employeeId` | hr-web | group: the same reason | Name, work, and access | object page | `employee_setup:read` | Pindahkan (`employee_setup:transfer`); Beri Akses PT Lain (`employee_setup:assign`) |
| `/group/employees/import`, `/group/employees/import/$importId` | hr-web | group: one file prepares several Companies | Import | wizard | `employee_setup:import` | the same as in a Company |

Sidebar, both modes: "Karyawan" is the first entry of a new group KARYAWAN, with the icon `Users`. In the Company mode the entry "Pengguna" goes away. In the
Group mode "Pengguna" stays in AKSES and lists the holders of a Group role (BR28).

## Elements

`…` is the base of the mode: `/hr/employees` or `/hr/group/companies/{company_id}/employees`.

### List

```wireframe
Sidebar @sidebar | Karyawan | Impor @muted | Tambah Karyawan @primary
Karyawan 128 | Dari PT Lain 2 | Persetujuan Rekening 3
Cari | Divisi | Lokasi | Jenis | Status | Kelengkapan
Karyawan (128) | Kolom @muted | CSV @muted | Cetak @muted | Lainnya @muted
Table @table
1-20 dari 128 | Baris 20 | 1 / 7
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Perusahaan | options of active Companies; Group only | `GET /hr/group/companies/options`; sets `company` | `employee_setup:read` | – |
| Row | `name`, `number`, `role_name`, `main_location_name`, `kind`, `start_date`, `state`, `terms_end_date`, `complete` | `POST …/search`; the name and "Detail" open the page | read | AC1, AC13, AC34 |
| Cari | – | a part of the name, or the start of the number; the text stays out of the URL (FS11) | read | – |
| Filters | – | Division, Location, kind, state, "Data belum lengkap", "Kontrak akan berakhir" | read | AC34 |
| Header | – | sort by name, number, or start date | read | – |
| CSV, Cetak | – | `POST …/export`, `POST …/print`; Company only | `employee:export` | – |
| Format Nomor, in "Lainnya" | `prefix`, `digits`, the next number | `GET`, `PUT …/number-format`; Company only | `employee:write` | AC2 |
| Tab Dari PT Lain | `name`, `role_name`; text only | `GET …/guests` | `employee:read` | AC22 |
| Tab Persetujuan Rekening | name, number, proposer, date | `GET …/bank-changes` | `employee:bank_approve` | AC9, AC11 |

The Group list shows no row before a Company is chosen. It has no column for the end of the terms and none for completeness (BR27).

### New Employee

```wireframe
Sidebar @sidebar | Kembali @muted | Tambah Karyawan
Identitas: Nama, Nomor, Telepon, Kewarganegaraan, NIK
Pekerjaan: Tanggal Mulai, Jenis Kerja, Jabatan, Lokasi Utama
Data Pribadi (opsional) @muted
Pajak dan Rekening (opsional) @muted
Kontak Darurat (opsional) @muted
Lengkapi: Nama, NIK. | Batal @muted | Tambah @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Form | `name`, `number`, `phone`, `citizenship`, `nik` or `passport_number`, `start_date`, `terms`, `role_id`, `main_location_id`, `personal`, `npwp`, `bank_account` | `POST …` | write | AC3 to AC5, AC10, AC13, AC14, AC24 |
| Nomor | the next number as the proposal; an empty field takes the next one at the save | `GET …/number-format` | write | AC2 |
| Jenis Kerja | radio with 5 choices. It shows the fields of the kind: end date, probation, vendor, registration | – | write | AC13 to AC17 |
| Warning | `warnings` of the answer of a check | `POST …/terms/check`, when the dates are complete | write | AC15 to AC17 |
| Jabatan, Lokasi Utama | options | `GET …/organization/roles/options`, `GET …/locations/options` | references `company_role`, `location` | AC19, AC21 |
| Bank | options | `GET /hr/banks/options` | reference `bank` | – |

The three optional cards are closed at first. They are the same in both modes: a Group admin may enter them, and cannot read them later (BR27).

### Employee, header and tab Pekerjaan

```wireframe
Sidebar @sidebar | Kembali @muted | Budi, FLA-0008 | Aktif | Lainnya @muted
Pekerjaan @primary | Data Pribadi | Identitas dan Rekening | Akses | Riwayat
Nama, Nomor, Telepon | Simpan @primary
Jabatan: Gudang Staff; mulai 01/02/2027 Gudang Supervisor | Ubah Jabatan @muted
Lokasi Utama: Gudang; Tambahan: Outlet | Ubah Lokasi @muted
Kontrak 04/01/2027 sampai 03/01/2029 | Perpanjang @muted
Atasan: Sari, Tono
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Header | `name`, `number`, `state`, `last_day` | `GET …/{id}` | `employee:read` | AC1 |
| Identity form | `name`, `number`, `phone`, `version` | `PATCH …/{id}` | `employee:write` | AC2 |
| Jabatan | the current one, each later one with its date | `POST …/{id}/roles`, `PUT`, `DELETE …/{id}/roles/{assignment_id}` | `employee:write` | AC18, AC20, AC21 |
| Lokasi | the main one, additional ones, each later one | `POST …/{id}/locations`, `PUT`, `DELETE …/{id}/locations/{assignment_id}` | `employee:write` | AC19 |
| Jenis Kerja | `kind`, dates, probation, vendor, registration, extensions | `POST …/{id}/terms`, `PUT …/{id}/terms/{terms_id}` | `employee:write` | AC13 to AC17 |
| Atasan | `superiors`: name and number | part of `GET …/{id}` | `employee:read` | AC23 |
| Akhiri Kerja, Batalkan Akhir Kerja | last day, reason, "Tutup sekarang" | `POST`, `DELETE …/{id}/end` | `employee:end` | AC25 |
| Terima Kembali | start date, terms, Jabatan, Location | `POST …/{id}/return`; shows after the end | `employee:end` | AC26 |

### Other tabs

| Tab, element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Data Pribadi | sex, birth place and date, address, marital status, religion with its THR holiday, emergency contact, `version` | `GET`, `PUT …/{id}/personal` | `employee:personal` | AC8, AC31 |
| Data Pribadi, PTKP | one row per year | `PUT …/{id}/personal/ptkp/{year}` | `employee:personal` | AC32 |
| Identitas dan Rekening | citizenship, and each number masked; bank, holder; the open proposal | `GET …/{id}/identity` | `employee:identity` | AC6 |
| Lihat (one per number) | the full number for 30 seconds | `POST …/{id}/identity/reveal` | `employee:identity` | AC7 |
| Ubah Identitas | NIK or passport number, NPWP, reason | `PUT …/{id}/identity` | `employee:identity` | AC4, AC5 |
| Rekening, for a person without `employee:identity` | bank, masked number, holder, the open proposal | `GET …/{id}/bank-account` | `employee:bank_propose` | AC9 |
| Ubah Rekening | bank, number, holder, reason | `POST …/{id}/bank-changes` | `employee:bank_propose` | AC9, AC12, AC36 |
| Tarik Usulan | – | `POST …/bank-changes/{change_id}/withdraw` | `employee:bank_propose` | AC12 |
| Akses | username, access state, devices | the operations of `auth`: issue and void a link, end the sessions | `account:access` | AC24 |
| Riwayat | periods, kinds of employment, Jabatan, and Locations by date | `GET …/{id}/history` | `employee:read` | AC18, AC26 |

A tab that the person may not open does not show. "Identitas dan Rekening" opens with `employee:identity` or `employee:bank_propose`; with the second one
alone it holds only the bank account. An own record is text only in the tabs Pekerjaan and "Identitas dan Rekening" (BR10, BR19).

### Decision on a bank account (sheet)

```wireframe
Periksa Rekening Budi | Tutup @muted
Rekening sekarang: BCA 7730 | Rekening baru: Mandiri 9912 | Lihat @muted
Diajukan Sari, 02/01/2027 | Alasan: Rekening lama ditutup
Tolak @danger | Setujui @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Content | both accounts masked, holder, proposer, reason | `GET …/bank-changes/{change_id}` | `employee:bank_approve` | AC9 |
| Lihat | the full new number | `POST …/bank-changes/{change_id}/reveal` | `employee:bank_approve` | AC7 |
| Setujui, Tolak | a rejection asks for the reason | `POST …/bank-changes/{change_id}/approve`, `…/reject` | `employee:bank_approve` | AC9, AC11 |

### Group: one Employee

```wireframe
Sidebar @sidebar | Kembali @muted | Budi, FLA-0008 | Aktif | Pindahkan @primary
Perusahaan: PT A | Jabatan | Lokasi Utama | Tanggal Mulai
Akses PT Lain: PT B, HR Manager | Beri Akses @muted | Cabut @danger
Role Grup: HR Pusat | Ubah @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Content | name, number, state, Jabatan, main Location, start date | `GET …/{id}` | `employee_setup:read` | AC29 |
| Pindahkan | target Company, start date, number, Jabatan, Location, terms | `POST`, `DELETE …/{id}/transfer` | `employee_setup:transfer` | AC27 |
| Beri Akses, Cabut | Company, Jabatan, reason | `PUT`, `DELETE …/{id}/access/{target_company_id}` | `employee_setup:assign` | AC22 |
| Role Grup | `group_role_name` | `PUT`, `DELETE /hr/group/accounts/{id}/group-role`, as today | `account_setup:write` | AC30 |

### Import

The wizard, its steps, and its endpoints equal the import of the module `location`, which is on the branch
`feature/work-location` on 2027-01-02. Differences:

| Element | Employee |
|---|---|
| Wrong rows | "Impor" stays disabled while one row is wrong (BR26). The list shows the line, the column, and the reason, never the value |
| Existing rows | always skipped; no choice between skip and update |
| Unduh Daftar Kesalahan | CSV with line, column, and reason, without personal data: `GET …/imports/{import_id}/rejected` |
| Limits | 2 000 rows per Company, 5 000 rows in a Group file, 5 MB |

## Copy

| Place | Text | Shows when |
|---|---|---|
| List, title | "Karyawan" · "Orang yang bekerja di Perusahaan ini." ; Group: "Karyawan" · "Siapkan karyawan setiap Perusahaan." | always |
| Tabs | "Karyawan", "Dari PT Lain", "Persetujuan Rekening" | Company; the third with the right |
| Buttons | "Tambah Karyawan", "Impor", "Format Nomor", "Ubah Jabatan", "Ubah Lokasi", "Tambah Lokasi", "Perpanjang Kontrak", "Ubah Jenis Kerja", "Akhiri Kerja", "Batalkan Akhir Kerja", "Terima Kembali", "Pindahkan", "Beri Akses", "Ubah Rekening", "Tarik Usulan", "Lihat", "Sembunyikan" | with the right |
| Filters | "Cari" · "Cari nama atau nomor"; "Divisi" · "Semua Divisi"; "Lokasi" · "Semua Lokasi"; "Jenis Kerja" · "Semua Jenis"; "Status" · "Semua Status"; "Data belum lengkap"; "Kontrak akan berakhir"; "Hapus Filter" | list |
| Columns | "Nama", "Nomor", "Jabatan", "Lokasi Utama", "Jenis Kerja", "Tanggal Mulai", "Akhir Kontrak", "Status", "Kelengkapan", "Detail" | list |
| States | "Belum Mulai", "Aktif", "Akan Keluar", "Keluar" | badge and filter |
| Kinds | "Tetap", "Kontrak", "Harian", "Magang", "Outsourcing" | field and filter |
| Completeness | "Lengkap", "Belum Lengkap"; on the page "Belum diisi: Rekening, Alamat." | Company |
| Empty | "Belum ada Karyawan" · "Tambahkan satu orang, atau impor dari berkas CSV." ; filter: "Karyawan tidak ditemukan" · "Ubah pencarian atau filter." ; Group: "Pilih Perusahaan" · "Karyawan disiapkan untuk satu Perusahaan setiap kali." | no row |
| Empty, other tabs | "Tidak ada orang dari PT lain" · "Akses lintas Perusahaan diberikan di mode Grup." ; "Tidak ada usulan rekening" · "Usulan baru akan muncul di sini." | no row |
| Cards | "Identitas", "Pekerjaan", "Data Pribadi (opsional)", "Pajak dan Rekening (opsional)", "Kontak Darurat (opsional)" | new |
| Fields | "Nama", "Nomor Karyawan", "Telepon", "Kewarganegaraan" ("WNI", "WNA"), "NIK", "Nomor Paspor", "Tanggal Mulai", "Jenis Kerja", "Tanggal Akhir", "Akhir Masa Percobaan", "Nama Vendor", "Nomor Pencatatan", "Tanggal Pencatatan", "Jabatan", "Lokasi Utama", "Lokasi Tambahan", "Berlaku Mulai" | forms |
| Personal fields | "Jenis Kelamin" ("Laki-laki", "Perempuan"), "Tempat Lahir", "Tanggal Lahir", "Alamat", "Status Perkawinan" ("Belum Kawin", "Kawin", "Cerai Hidup", "Cerai Mati"), "Agama", "Hari Raya THR", "PTKP", "Tahun Pajak", "NPWP", "Bank", "Nomor Rekening", "Nama Pemilik Rekening", "Nama Kontak", "Hubungan", "Telepon Kontak" | forms |
| Help | Nomor: "Kosongkan untuk memakai FLA-0008." ; NPWP: "Isi hanya jika berbeda dari NIK." ; Telepon: "Dipakai untuk mengirim tautan akses lewat WhatsApp." ; Kontak: "Pastikan orang ini tahu datanya disimpan." | always |
| Warning of a limit | "Kontrak ini lebih dari 2 tahun. Batasnya diatur UU 27/2026 Pasal 82. Anda tetap dapat menyimpan." ; the same form for an extension (1 tahun, dua kali), a Magang (6 bulan, Pasal 36), and a probation (3 bulan, Pasal 92) | BR14, BR15 |
| Jabatan, sheet | "Hak akses aplikasi HR mengikuti Jabatan mulai tanggal ini." | dated change |
| Number masked | "•••• 4821" ; after "Lihat": "Pembukaan ini dicatat." | identity |
| Bank proposal | "Menunggu persetujuan. Rekening lama tetap dipakai." ; "Alasan" ("Rekening lama ditutup", "Ganti bank", "Salah ketik", "Lainnya") | open proposal |
| Own proposal | "Anda mengajukan perubahan ini, jadi orang lain yang harus menyetujuinya." | worklist, own one |
| End, later changes | "Perubahan setelah hari terakhir ikut dihapus dan tidak kembali saat akhir kerja dibatalkan: Jabatan Gudang Supervisor mulai 01/02/2027." | later rows exist |
| End, sheet | "Hari Terakhir", "Alasan", "Tutup akses sekarang" · "Orang ini langsung keluar dari kedua aplikasi." | end |
| Reasons of the end | "Mengundurkan diri", "Kontrak berakhir", "Pekerjaan selesai", "Kesepakatan bersama", "Pensiun", "Meninggal dunia", "Sakit atau disabilitas lebih dari 12 bulan", "Mangkir", "Pelanggaran", "Ditahan lebih dari 6 bulan", "Efisiensi atau kerugian", "Perusahaan tutup, bergabung, atau pailit", "Putusan pengadilan", "Batal masuk" | end; "Pindah Perusahaan" comes from a move only |
| Dialog, Tutup sekarang | "Tutup akses Budi sekarang?" · "Budi langsung keluar dari semua perangkat." · [Batal] [Tutup Akses] | before the save |
| Move, sheet | "Pindahkan Budi ke Perusahaan lain" · "Berlaku untuk 2 Perusahaan: PT A, PT B. Masa kerja di PT A berakhir sehari sebelumnya." | Group |
| Dialog Cabut | "Cabut akses Sari di PT B?" · "Sari langsung kehilangan akses ke Perusahaan tersebut." · [Batal] [Cabut Akses] | before the action |
| Errors | "Nomor ini sudah dipakai." ; "NIK ini sudah dipakai karyawan FLA-0003." ; "Rekening ini sudah dipakai karyawan FLA-0003." ; "Lokasi ini nonaktif." ; "Anda tidak dapat memberikan Jabatan ini, karena haknya lebih dari hak Anda." ; "Tanggal ini berada di luar masa kerja." ; "Sudah ada usulan yang menunggu." ; "Usulan ini sudah diputuskan." ; "Tanggal mulai harus setelah 31/01/2027." | codes of `api.md` |
| Too many openings | "Anda sudah membuka terlalu banyak nomor. Coba lagi nanti." | 429 |
| Messages of the fields | "<Label> wajib diisi.", "NIK harus 16 angka.", "Pilih <label>.", "Tanggal akhir harus setelah tanggal mulai." | empty or wrong |
| Import | "Impor Karyawan"; "Perbaiki 3 baris yang salah, lalu unggah lagi. Belum ada data yang disimpan."; "Impor 120 Karyawan"; "Dilewati karena sudah terdaftar"; "Unduh Daftar Kesalahan" | wizard |
| Success | "Karyawan disimpan", "Jabatan disimpan", "Lokasi disimpan", "Kontrak disimpan", "Usulan rekening dikirim", "Rekening disetujui", "Usulan rekening ditolak", "Akhir kerja disimpan", "Karyawan dipindahkan", "Akses disimpan" | after the answer |
| Lost answer | add: "Status penyimpanan belum pasti. Periksa daftar Karyawan dahulu." · [Periksa Data] opens the list; each other form: "Status penyimpanan belum pasti. Periksa data Karyawan ini dahulu." · [Periksa Data] loads the record again | no answer; the fields stay read-only until then |

New terms for `docs/product-context.md`: Employment period (Masa Kerja), Terms (Jenis Kerja), Access from another Company (Dari PT Lain).

## Permission matrix

| Action (permission) | Company HR | Finance with the approval | Group admin | Other person |
|---|---|---|---|---|
| list and work data (`employee:read`) | allow | allow | deny | deny |
| add, change, dated changes (`employee:write`) | allow | deny | deny | deny |
| end, take back (`employee:end`) | allow | deny | deny | deny |
| personal data (`employee:personal`) | allow | deny | deny | deny |
| numbers, masked and full, and their change (`employee:identity`) | allow | deny | deny | deny |
| see the masked bank account and propose another (`employee:bank_propose`) | allow | deny | deny | deny |
| decide on it, never the own proposal (`employee:bank_approve`) | deny | allow | deny | deny |
| import (`employee:import`) | allow | deny | deny | deny |
| CSV and print (`employee:export`) | allow | deny | deny | deny |
| link and sessions (`account:access`) | allow | deny | deny | deny |
| list and work data, each Company (`employee_setup:read`) | deny | deny | allow | deny |
| add (`employee_setup:write`), import (`employee_setup:import`) | deny | deny | allow | deny |
| move (`employee_setup:transfer`) | deny | deny | allow | deny |
| access in another Company (`employee_setup:assign`) | deny | deny | allow | deny |

## List loading mode (user decision, FD04)

| Screen | Mode | Page size | `staleTime` | Decided |
|---|---|---|---|---|
| Employees, both modes | paged | 20 | 30 s | 2027-01-02, by user |
| Dari PT Lain, Persetujuan Rekening | complete, at most 200 rows | – | 30 s | 2027-01-02: short lists; the answer says when more exist |

## List state in the URL (FD04)

| URL param | Control | Default |
|---|---|---|
| `tab` | tab of the list, or of the page | the first one |
| `company` | Company; Group only | empty |
| `division`, `location`, `kind`, `state`, `incomplete`, `ending` | filters | all |
| `page`, `limit`, `sort` | pager and header | 1, 20, `name` |

The search text holds names, so it travels in a POST and stays out of the URL (FS11).

## Forms

| Form | Server errors mapped (FF06) |
|---|---|
| new | 409 `number_taken` → `number`, `identity_taken` → `nik` or `passport_number`, `bank_account_taken` → `bank_account`; 403 → `role_id`; 422 → fields |
| dated change | 409 `period_overlap`, `outside_employment` → `valid_from`; `stale_version` → banner |
| bank account | 409 `change_open` → message, `bank_account_taken` → number |
| end, take back, move | 409 `invalid_state`, `period_overlap` → message; 422 → fields |

Each form follows DS-O04 and DS-O05. A full number never goes into the query cache: it lives in the state of its field for 30 seconds.
