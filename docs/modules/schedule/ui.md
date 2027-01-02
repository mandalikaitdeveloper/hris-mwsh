# Schedule — UI

Status of every item: planned. Design rules: `docs/DESIGN.md`. Feature code: the feature `schedule` of `apps/hr-web` and of `apps/employee-web`.

## Screen flow

```mermaid
flowchart LR
  cal["Company: Jadwal"] -->|"cell"| day{{"Sheet: one day"}}
  cal -->|"Tukar Shift"| swap{{"Sheet: swap"}}
  cal -->|"Salin Minggu"| copy{{"Sheet: copy"}}
  cal -->|"Impor"| imp["Import wizard"]
  cal -->|"tab"| appr["Persetujuan"]
  cal -->|"name"| person["One person, one month"]
  wh["Jam Kerja"] -->|"row, Tambah"| form["One Jam Kerja"]
  wh -->|"tab"| def["Berlaku Untuk"]
  hol["Hari Libur"] -->|"row"| hday{{"Sheet: one holiday"}}
```

```mermaid
flowchart LR
  home["Employee app: Beranda"] -->|"card Jadwal Saya"| mine["Jadwal Saya"]
```

Entry points: HR and a head start at "Jadwal". HR sets "Jam Kerja" once. An Employee starts at the start page of the employee app.

## Screens

`<co>` stands for `/c/$companyId`.

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) |
|---|---|---|---|---|---|---|
| `<co>/schedule` | hr-web | company | Calendar of one Location and week; tab Persetujuan | worklist with a calendar | `schedule:read` or `schedule:read_location` | change, swap, copy, import (`schedule:write` or `schedule:write_location`) |
| `<co>/schedule/people/$employeeId` | hr-web | company | One person, one month | object page | the same | change (the same) |
| `<co>/schedule/import`, `<co>/schedule/import/$importId` | hr-web | company | Import | wizard | `schedule:write` or `schedule:write_location` | Unduh Template, Periksa Berkas, Impor |
| `<co>/work-hours` | hr-web | company | Jam Kerja, and the tab Berlaku Untuk | list | `work_hours:read` | Tambah Jam Kerja, Atur (`work_hours:write`) |
| `<co>/work-hours/new`, `<co>/work-hours/$workHoursId` | hr-web | company | One Jam Kerja | object page | `work_hours:read` | Simpan, Nonaktifkan (`work_hours:write`) |
| `<co>/holidays` | hr-web | company | Holidays of this Company in one year | list | `holiday:read` | Ubah, Tambah Hari Libur (`holiday:write`) |
| `/group/work-hours` and its pages | hr-web | group: one Jam Kerja for every Company, and the default of each Company | the same as in a Company | list, object page | `work_hours_setup:read` | the same (`work_hours_setup:write`) |
| `/group/holidays` | hr-web | group: one list for every Company | Holidays, sync, confirmation | list | `holiday_setup:read` | Perbarui Sekarang, Ubah, Konfirmasi (`holiday_setup:write`) |
| `/` | employee-web | own rows | Start page with today, tomorrow, and the menu sections | overview | session only | – |
| `/schedule` | employee-web | own rows | Own schedule | list of days | session only | – |

Sidebar of a Company: a new group JADWAL with "Jadwal" (`CalendarDays`), "Jam Kerja" (`Clock`), and "Hari Libur" (`PartyPopper`). Sidebar of the Group: the same group without
"Jadwal".

## Elements

### Calendar

```wireframe
Sidebar @sidebar | Jadwal | Impor @muted | Salin Minggu @muted | Tukar Shift @muted
Kalender | Persetujuan 2
Outlet Malioboro | 11-17 Januari 2027 | Sebelumnya @muted | Berikutnya @muted | Cari
Shift | Sen 11 | Sel 12 | Rab 13 | Kam 14 | Jum 15 | Sab 16 | Min 17
Pagi 10-18 | Budi | Budi | Tono | Tono | Budi | Budi | Budi
Siang 14-22 | Tono | Tono | Budi | Budi | kosong @danger | Tono | Tono
Libur | Dewi | - | - | Dewi | Tono | - | -
Belum ada jadwal | - | Ani | - | - | - | - | -
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Location | options; a head has the own one as text | sets `location` | read | AC20 |
| Week | Monday to Sunday | sets `week` | read | – |
| Row | one per shift in use, one per Jam Tetap or Bebas, "Libur", and "Belum ada jadwal" | `GET …/calendar` | read | AC4, AC28 |
| Cell | names with a mark for WFA, a reason of a day off, an open proposal, and a warning | opens the sheet of the day | read | AC15, AC33 |
| Name | – | menu: "Ubah Hari Ini", "Lihat Satu Bulan" | read | – |
| Empty cell | – | adds people to this shift and day | write | AC13 |
| Selection | several names, or several days of one row | "Ubah yang Dipilih", at most 100 days at once | write | AC13 |
| Line of warnings | opening hours without a person, short rest, a week above the limit | opens the cell | read | AC8, AC29, AC33 |

Keyboard (DS-A02): the calendar is one Tab stop with the role `grid`. The arrow keys move between cells, Home and End go to the first and the last day, and Page Up and Page Down change the
week. Enter opens the cell: the focus goes to its first name, the arrow keys move between names, Enter opens the menu of a name, and Esc goes back to the cell. Space selects a name or a cell, and
"Ubah yang Dipilih" is the next Tab stop while something is selected. After a closed sheet the focus returns to the cell. A screen reader hears "Siang, Jumat 15 Januari, 2 orang".

A drag of a name to another cell is a second way and never the only one. A person with a Jam Tetap is in the row of this Jam Kerja, so the calendar also works for an office.

### One day (sheet)

```wireframe
Budi, Jumat 15 Januari | Tutup @muted
Sekarang: Pagi 10.00-18.00, dari jenis Lokasi Outlet
Shift / Jam Sendiri / Libur / Ikut Jam Kerja
Pagi | Siang | Malam
WFO / WFA
Alasan
Batal @muted | Simpan @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Result of several days | the count of saved and of refused days, each refused one with its reason; only these stay selected (DS-M11) | the answer of the save | write | AC13 |
| Now | the answer, the level that gave it, and the last changes | `GET …/days/{employee_id}/{date}` | read | AC10, AC14 |
| Form | `value`, `shift_id` or hours, `place`, `reason`, `version` | `PUT …/days` with a list of people and days | write | AC13, AC15, AC17, AC29 |
| Ikut Jam Kerja | – | the same with the value `default`: removes the value of the calendar | write | – |
| Own day that has begun | the button reads "Ajukan" | the same; the answer is a proposal | write | AC18, AC34 |

### Swap, copy, and approval

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Swap | two people, one or two days, what each one gets, warnings, reason for a begun day | `POST …/swaps` | write | AC21 |
| Copy | source week, 1 to 4 weeks, first target week, repeat until | `POST …/copies/preview`: added, changed, removed, skipped | write | AC22 |
| Copy, second step | the same counts and the names | `POST …/copies` with the fingerprint | write | AC22 |
| Persetujuan | person, day, old and new value, who asked, reason | `GET …/proposals`; `POST …/proposals/{id}/approve`, `/reject` | write | AC18, AC34 |
| Own open proposal | – | `POST …/proposals/{id}/withdraw` | write | AC34 |

### Import (wizard: Unggah, Periksa, Hasil)

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Unduh Template | – | `GET …/imports/template` | write | AC35 |
| Table of the columns | name, required, example, help | `GET …/imports/columns` | write | AC35 |
| Drop zone, Periksa Berkas | file name and size | `POST …/imports` | write | AC35 |
| Periksa | counts of new, changed, and wrong rows; the first 100 wrong rows; the warnings | `GET …/imports/{import_id}` | write | AC35 |
| Impor | disabled while a row is wrong | `POST …/imports/{import_id}/start` | write | AC35 |
| Unduh Daftar Kesalahan | line, column, reason | `GET …/imports/{import_id}/rejected` | write | AC35 |
| Hasil | counts, or the failure | `GET …/imports/{import_id}` every 2 s until the end | write | AC35 |

### One person, one month

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Month | each day with its answer and its level | `GET …/people/{employee_id}?month=` | read | AC12, AC14 |
| Changes | date, old and new value, who, reason | `GET …/people/{employee_id}/changes` | read | AC17 |

### Jam Kerja

```wireframe
Sidebar @sidebar | Kembali @muted | Kantor Pusat | Aktif | Lainnya @muted
Mulai dari contoh: Kantor | Toko | Kosong
Nama | Cara Kerja: Jam Tetap / Shift / Bebas | Berlaku Mulai
Minggu ke-1 | Minggu ke-2 | Tambah Minggu @muted
Senin: 09.00 | 17.45 | istirahat 45 | WFO
Sabtu: 09.00 | 13.00 | tanpa istirahat | WFO
Toleransi 60 menit | Total 44 jam per minggu, di atas 40 jam @danger
Batal @muted | Simpan @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| List | name, way, summary of the hours, shared or own, people today, state | `GET …/work-hours` | read | AC2 |
| Examples | "Kantor", "Toko", "Kosong" fill the form of a new one | – | write | AC32 |
| Weeks | 1 to 4, each with 7 days; "Salin ke Semua Hari", "Salin dari Minggu ke-1" | – | write | AC1, AC3, AC32 |
| Shifts, for the way Shift | code, name, hours, break, tolerance, "Selesai Besok" | – | write | AC4, AC16, AC31 |
| Target, for the way Bebas | hours and minutes, working days | – | write | AC5 |
| Total of each week | computed, with the warnings | `POST …/work-hours/check` | write | AC8, AC32 |
| Page of one | each field of the version of today, the later versions | `GET …/work-hours/{id}` | read | AC2, AC9 |
| Save | `name`, `way`, `valid_from`, content, `version` | `POST …/work-hours`, `PUT …/work-hours/{id}` | write | AC7, AC9 |
| Nonaktifkan, Aktifkan, Hapus | – | `POST …/deactivate`, `/activate`, `DELETE` | write | AC31 |
| Later versions | each start date; a later one can be taken back | `DELETE …/work-hours/{id}/versions/{valid_from}` | write | AC9 |

Tab "Berlaku Untuk": one table per level, in the order that wins: Karyawan, Jabatan, Jenis Lokasi, Divisi, Perusahaan. Each row has the target, the Jam Kerja, and the start date.

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Table | level, target, Jam Kerja, start, people today | `GET …/work-hours/defaults` | read | AC10 |
| Atur | level, target, Jam Kerja, start date | `PUT …/work-hours/defaults` | write | AC10, AC11, AC12 |
| Jam buka | Location, weekday, open, close | `GET`, `PUT …/opening-hours/{location_id}` | write | AC33 |
| Jarak istirahat | hours between two shifts, 0 to 24 | `GET`, `PUT …/schedule-settings` | write | AC29 |

The Group mode uses the same parts with these endpoints. It shows only the level Perusahaan, one row per Company, and only shared Jam Kerja.

| Element | Action → endpoint | Permission | AC |
|---|---|---|---|
| List; page of one | `GET /hr/group/work-hours`, `GET /hr/group/work-hours/{id}` | `work_hours_setup:read` | AC2 |
| Total and warnings | `POST /hr/group/work-hours/check` | `work_hours_setup:write` | AC8 |
| Save; take back a later version | `POST /hr/group/work-hours`, `PUT /hr/group/work-hours/{id}`, `DELETE /hr/group/work-hours/{id}/versions/{valid_from}` | `work_hours_setup:write` | AC2, AC9 |
| Nonaktifkan, Aktifkan, Hapus | `POST /hr/group/work-hours/{id}/deactivate`, `/activate`, `DELETE /hr/group/work-hours/{id}` | `work_hours_setup:write` | AC31 |
| Berlaku Untuk | `GET`, `PUT /hr/group/work-hours/defaults` | `work_hours_setup:read`, `:write` | AC10 |

### Holidays

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Year, list | date, weekday, name, kind, state here, source | `GET /hr/holidays`, `GET /hr/group/holidays` | read | AC23, AC25 |
| Sheet of a holiday, Company | "Ikut Libur", "Pindah ke Tanggal Lain", "Tetap Masuk", "Ikut Daftar Grup" | `PUT /hr/holidays/{holiday_id}` | `holiday:write` | AC25, AC26, AC27 |
| Tambah Hari Libur | date, name | `POST /hr/holidays`, `DELETE` for an own one; the same for the Group | write | AC25 |
| Sheet of a holiday, Group | date, name, active or not | `PUT /hr/group/holidays/{holiday_id}` | `holiday_setup:write` | AC25 |
| Perbarui Sekarang | last good time of each source | `POST /hr/group/holidays/sync` | `holiday_setup:write` | AC23 |
| Menunggu Konfirmasi | old and new date | `POST /hr/group/holidays/changes/{id}/accept`, `/dismiss` | `holiday_setup:write` | AC24 |

### Employee app

```wireframe
HRIS Karyawan | Akun @muted
Hari ini: Pagi 10.00-18.00, Outlet Malioboro
Besok: Siang 14.00-22.00
Kehadiran
Jadwal Saya
Akun Saya
Buka Aplikasi HR | Keluar @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Today and tomorrow | hours, place, Location, or the reason of no work | `GET /me/schedule` | session only | AC15 |
| Sections | a section per category with its menus; a section without a menu does not show. Now: "Kehadiran" with "Jadwal Saya", and "Akun Saya" | navigation | session only | – |
| Jadwal Saya | one row per day from 7 days back to 14 days ahead: hours, place, holiday, "Berubah" | `GET /me/schedule` | session only | AC30 |

The start page is the way to each menu. Each page has "Kembali" to it. Without a network the page says so and shows no stored schedule (DS-EMP05).

## Copy

| Place | Text | Shows when |
|---|---|---|
| Titles | "Jadwal" · "Siapa bekerja kapan, di setiap Lokasi."; "Jam Kerja" · "Aturan jam kerja yang berlaku otomatis."; "Hari Libur" · "Libur nasional, cuti bersama, dan libur Perusahaan." | always |
| Buttons | "Impor", "Salin Minggu", "Tukar Shift", "Tambah Jam Kerja", "Tambah Hari Libur", "Atur", "Perbarui Sekarang", "Ajukan", "Setujui", "Tolak", "Tarik Usulan", "Konfirmasi", "Abaikan" | with the right |
| Rows | "Libur", "Belum ada jadwal" | calendar |
| Values of a day | "Shift", "Jam Sendiri", "Libur", "Ikut Jam Kerja"; "WFO", "WFA" | sheet |
| Level | "dari karyawan ini", "dari Jabatan <nama>", "dari jenis Lokasi <jenis>", "dari Divisi <nama>", "dari Perusahaan", "diatur di kalender" | answer |
| No schedule | "Shift belum diatur.", "Belum mulai bekerja.", "Sudah keluar.", "Jam Kerja belum ditentukan." | answer |
| Begun day | "Hari ini sudah mulai. Tulis alasannya." ; own: "Perubahan ini menunggu persetujuan HR atau atasan." | sheet |
| Warnings | "Belum ada petugas pukul 18.00-22.00." ; "Jarak ke shift sebelumnya hanya 6 jam." ; "Total 45 jam 45 menit minggu ini. Batas UU 27/2026 Pasal 115 adalah 40 jam." ; "Tidak ada hari libur dalam minggu ini." ; "Istirahat kurang dari 30 menit setelah 4 jam kerja." | BR8, BR30, BR34 |
| Several days | "8 hari disimpan, 2 ditolak." · "Budi, 15/01/2027: bertabrakan dengan shift Malam tanggal 14/01/2027." | a part was refused |
| Swap | "Tukar Shift" · "Budi: Pagi menjadi Siang. Tono: Siang menjadi Pagi." | sheet |
| Copy | "8 hari ditambah, 2 diganti, 1 dihapus, 0 dilewati." ; "Hari yang sudah mulai tidak berubah." | preview |
| Ways | "Jam Tetap" · "Jam yang sama setiap minggu."; "Shift" · "Jam dipilih di kalender."; "Bebas" · "Hanya target jam per hari." | form |
| Fields | "Nama", "Cara Kerja", "Berlaku Mulai", "Mulai", "Selesai", "Selesai Besok", "Istirahat (menit)", "Toleransi Terlambat (menit)", "Target per Hari", "Kode", "Alasan", "Tanggal", "Jam Buka", "Jarak Antar-Shift (jam)" | forms |
| Examples | "Kantor", "Toko", "Kosong" | new Jam Kerja |
| Kind and state of a holiday | "Libur Nasional", "Cuti Bersama", "Libur Perusahaan"; "Libur", "Tetap Masuk", "Dipindah ke 04/01/2027", "Belum Diputuskan" | list |
| Reminder | "3 cuti bersama dalam 30 hari belum diputuskan. Tanpa keputusan, hari itu hari kerja." | list |
| Official holiday becomes work | "Karyawan tidak wajib bekerja di hari libur resmi, dan kerja di hari itu dihitung lembur (UU 27/2026 Pasal 125)." | BR28 |
| Sync | "Terakhir diperbarui 02/01/2027 pukul 03.00."; "Sumber cuti bersama tidak menjawab. Daftar yang tersimpan tetap dipakai." | Group |
| Empty | "Belum ada Jam Kerja" · "Mulai dari contoh Kantor atau Toko."; "Belum ada karyawan di Lokasi ini" · "Pilih Lokasi lain."; "Tidak ada usulan" · "Usulan baru akan muncul di sini." | no row |
| Errors | "Shift ini bertabrakan dengan shift Malam tanggal 15/01/2027." ; "Tanggal mulai harus setelah hari ini." ; "Sudah ada usulan untuk hari ini." ; "Jam Kerja ini masih dipakai. Nonaktifkan saja." ; "Kedua orang harus di Lokasi yang sama." ; "Isi kalender berubah. Periksa kembali sebelum menyalin." | codes of `api.md` |
| Success | "Jadwal disimpan", "Shift ditukar", "Minggu disalin", "Usulan dikirim", "Usulan disetujui", "Usulan ditolak", "Jam Kerja disimpan", "Hari libur disimpan" | after the answer |
| Lost answer | "Status penyimpanan belum pasti. Periksa kalender dahulu." · [Periksa Data] | no answer |
| Employee app | "Hari Ini", "Besok", "Jadwal Saya", "Libur", "Berubah", "Kehadiran", "Akun Saya", "Jadwal belum diatur. Tanyakan ke atasan Anda." | start page, own schedule |
| Import | "Impor Jadwal"; "Perbaiki 1 baris yang salah, lalu unggah lagi. Belum ada data yang disimpan."; "Impor 60 Hari" | wizard |

New terms for `docs/product-context.md`: Working hours (Jam Kerja), Shift (Shift), Schedule (Jadwal), Holiday (Hari Libur), Joint leave day (Cuti Bersama).

## Permission matrix

| Action (permission) | Company HR | Head of an outlet | Group admin | Employee |
|---|---|---|---|---|
| calendar of every Location (`schedule:read`, `:write`) | allow | deny | deny | deny |
| calendar of the own Location (`schedule:read_location`, `:write_location`) | allow | allow | deny | deny |
| decide on a proposal, never the own one (the same write keys) | allow | allow | deny | deny |
| Jam Kerja and its levels (`work_hours:read`, `:write`) | allow | deny | deny | deny |
| holidays of the Company (`holiday:read`, `:write`) | allow | deny | deny | deny |
| shared Jam Kerja (`work_hours_setup:read`, `:write`) | deny | deny | allow | deny |
| holiday list and sync (`holiday_setup:read`, `:write`) | deny | deny | allow | deny |

`employee-web`: own rows only.

## List loading mode (FD04)

| Screen | Mode | Limit | `staleTime` | Decided |
|---|---|---|---|---|
| Calendar | complete for one Location and week | 300 people; the answer says when more exist | 15 s | 2027-01-02: a grid needs all rows |
| Jam Kerja, levels, holidays, proposals | complete | 100, 500, one year, 200 | 30 s | 2027-01-02: short lists |
| Changes of one person | infinite | 20 per page | 30 s | 2027-01-02, proposal; the start bundle confirms it |

URL state: `location`, `week`, `tab` of the calendar; `month` of a person; `year` of the holidays; `tab` of Jam Kerja. The search finds a name in the loaded rows and stays out of the URL (FS11).
