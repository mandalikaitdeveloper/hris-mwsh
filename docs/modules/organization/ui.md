# Organization — UI

Status of every item: implemented. Design rules: `docs/DESIGN.md`. Feature code: the feature `organization` of `apps/hr-web`, and the
feature `account` for the screens "Pengguna".

One set of components serves both modes. The Group mode adds the choice of a Company.

## Screen flow

```mermaid
flowchart LR
  chart["Structure: chart"] -->|"box of a Company, Group only"| copanel{{"Panel: Company"}}
  chart -->|"box of a Division"| div{{"Panel: Division"}}
  chart -->|"Jabatan"| job{{"Panel: Jabatan"}}
  chart -->|"tab, Group only"| pos["Structure: Posisi dan Urutan"]
  chart -->|"Salin, Group only"| copy["Copy wizard"]
  div -->|"Tambah Jabatan"| job
  job -->|"Atur Hak Akses"| rights{{"Dialog: rights"}}
  job -->|"holder"| person["Person"]
  chart -->|"box of the Group"| gpanel{{"Panel: Group"}}
  chart -->|"role in the box of the Group"| rights
  people["People"] -->|"Tambah Pengguna"| add{{"Sheet: person"}}
  add -->|"save"| link{{"Dialog: access link"}}
  people -->|"row"| person
  person -->|"Ubah Jabatan"| assign{{"Sheet: Jabatan"}}
```

## Screens

`<co>` stands for `/c/$companyId`.

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) |
|---|---|---|---|---|---|---|
| `/group/organization` | hr-web | group: prepares the structure of each Company and the rights of the setup work | One chart: the Group with its roles, each active Company, its Divisions and Jabatan; the tab "Posisi & Urutan" | chart (DS-F08) with tabs | `organization_setup:read` or `group_role:read` | with `organization_setup`: add, change, order (`…:write`), Hapus (`…:delete`), Salin (`…:write`), rights (`…:grant`); with `group_role`: add, rename (`…:write`), rights (`…:grant`), Hapus (`…:delete`) |
| `<co>/organization` | hr-web | company | Own structure | chart (DS-F08) | `organization:read` | add, change (`…:write`), Hapus (`…:delete`), rights (`…:grant`) |
| `/group/organization/copy` | hr-web | group: one structure for several Companies | Copy | wizard, 3 steps | `organization_setup:write` | Salin |
| `/group/accounts`, `/group/accounts/$accountId` | hr-web | group: access in several Companies | People with their Group role and each Jabatan | list, object page | `account_setup:read` | add, change, assign (`…:write`), link, end sessions (`…:access`), Atur Ulang Verifikasi (`…:reset_factor`) |
| `<co>/accounts`, `<co>/accounts/$accountId` | hr-web | company | People with a Jabatan here | list, object page | `account:read` | add, change, assign (`…:write`), link, end sessions (`…:access`) |

Sidebar, Group: UTAMA (Beranda, Perusahaan), ORGANISASI (Struktur Organisasi), AKSES (Pengguna). Sidebar, Company: UTAMA (Beranda, Profil
Perusahaan), ORGANISASI (Struktur Organisasi), AKSES (Pengguna). An entry hides without its read right, and a group without an entry hides too.

## Elements

### Structure

```wireframe
Sidebar @sidebar | Struktur Organisasi | Salin dari Perusahaan Lain @muted
Bagan @primary | Posisi dan Urutan @muted
Semua Perusahaan | Cari | Lipat Semua @muted | Tambah Divisi @primary
Grup: 3 Perusahaan
PT A: 3 divisi, 5 jabatan | PT B: 2 divisi, 2 jabatan
Direksi: Direktur, 1 orang | Direksi: Direktur, 1 orang
HR: Manager 2 orang, Staff 1 orang | HR: Manager, 1 orang
```

| Element | Data shown (names) | Action → endpoint (`…` is the base of the mode) | Permission | AC |
|---|---|---|---|---|
| Company | options of active Companies and "Semua Perusahaan"; Group only | sets `company` | `organization_setup:read` | – |
| Chart | Group name; per Company its name, the number of Divisions and Jabatan; Division `name`, the number of its own Jabatan, the sum of their `people_count`; Jabatan `position_name`, `people_count` | `GET …/organization`, one per Company, at most 4 at once | read | AC5 |
| Cari | – | marks the hits and shows their parents in the loaded structure (FU06 has a reason) | – | – |
| Lipat Semua, fold of a box, zoom, "Pas Layar" | the hidden number of Divisions | state of the page only | – | – |
| Panel of a Company | name; Group only | opens Tambah Divisi, the copy wizard, and the page of the Company | write | – |
| Panel of a Division | `name`, `parent_id`, `version`, its Jabatan | `PATCH …/divisions/{id}` | write | AC1, AC2 |
| Tambah Divisi, Tambah Sub-divisi | Company (Group without a choice), `name`, `parent_id` | `POST …/divisions` | write | AC1 |
| Tambah Jabatan | Position | `POST …/roles` | write | AC4 |
| Panel of a Jabatan | Position, `rank`, `people_count`, a summary of the rights, the first 20 holders | `GET …/roles/{id}` | read | AC5, AC6 |
| Hapus | the reason when it is not possible | `DELETE …/divisions/{id}`, `DELETE …/roles/{id}` | delete | AC6, AC15 |

The choice of the Companies gives at most 20 rows, so the chart shows at most 20 Companies and says so; the choice finds each other one.

A Company that fails to load shows the error and "Coba Lagi" in its own box. With more than 10 Companies each starts folded and loads when it opens, or when a
search starts. A panel takes the focus and gives it back to its box.

### Rights of a Jabatan, and of a Group role (dialog)

```wireframe
Hak Akses HR Manager | Berlaku untuk 1 Perusahaan: PT A
Cari modul atau hak akses | Salin dari Jabatan Lain @muted
Semua Modul | Struktur Organisasi: Tidak Ada / Lihat / Kelola
Pengguna 2/2 | [x] Atur hak akses [ ] Hapus permanen
+1 ditambahkan | 1 dicabut
Alasan | Batal @muted | Simpan Hak Akses @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Modules | `modules[]`: `label`, `levels`, `actions[]` with `label`, `help`, `grantable` | `GET …/roles/{id}` or `GET /hr/group/roles/{id}` | read | AC5, AC6 |
| Choices | `keys` as an opaque list, `version` | `PUT …/roles/{id}/keys` or `PUT /hr/group/roles/{id}/keys`, with `reason` | grant | AC8, AC9, AC13, AC18 |
| Salin dari Jabatan Lain | the Jabatan of the same Company, or the other Group roles | the `GET` of the source; changes the draft only | grant | AC8, AC19 |

- A right that the actor may not give is shown and disabled, with the reason below it. After a copy it keeps the value of the target, and the dialog names it.
- "Tidak Ada" clears the actions of the module. An action switches the level to "Lihat" at least.
- The own Jabatan, the own Group role, and the system role are text only, without a copy and a save.
- A successful save closes the dialog. A refusal, a lost answer, and a changed record keep it open with the draft.

### Panel of the Group: its roles

```wireframe
Grup Contoh | 3 Perusahaan, 2 role
Administrator Sistem | 1 orang | Semua hak
HR Pusat | 2 orang | 3 modul | Aksi @muted
Tambah Role Grup @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Role, in the box and in the panel | `name`, `people_count`, in the panel `module_count`, `is_system` | `GET /hr/group/roles`; opens the rights dialog | `group_role:read` | AC11 |
| Tambah Role Grup, Ubah Nama | `name`, `version` | `POST /hr/group/roles`, `PATCH /hr/group/roles/{id}` | `group_role:write` | AC11 |
| Hapus | – | `DELETE /hr/group/roles/{id}` | `group_role:delete` | AC15 |

The system role has no action. Without `group_role:read` the box shows the name and the number of Companies only. Without `organization_setup:read` the chart holds the
box of the Group only, without the number of Companies. A chart of one chosen Company has no box of the Group.

### Copy

```wireframe
Sidebar @sidebar | Salin Struktur
1 Pilih Perusahaan | 2 Periksa | 3 Salin
Dari | Ke
Divisi dan Jabatan baru @table
Dilewati karena sudah ada @table
[ ] Salin juga hak aksesnya | Alasan
Kembali @muted | Salin @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Periksa | `new_divisions`, `new_roles` with their rights, `skipped`, `fingerprint` | `POST /hr/group/organization/copy/preview` | `organization_setup:write` | AC14 |
| Salin juga hak aksesnya | shows only with the right to give rights | – | `organization_setup:grant` | AC14 |
| Salin | – | `POST /hr/group/organization/copy` with `fingerprint` | `organization_setup:write` | AC14 |

### Positions

```wireframe
Sidebar @sidebar | Posisi | Tambah Posisi @primary
1 | Direktur | Naik @muted | Turun @muted | Aksi @muted
2 | Manager | Naik @muted | Turun @muted | Aksi @muted
Simpan Urutan @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Rows | `rank`, `name`, `version` | `GET /hr/group/positions` | `organization_setup:read` | AC3 |
| Tambah, Ubah | `name` | `POST /hr/group/positions`, `PATCH /hr/group/positions/{id}` | `organization_setup:write` | AC3 |
| Drag, Naik, Turun, Simpan Urutan | each `id` with its `version`, in the new order | `PUT /hr/group/positions/order` | `organization_setup:write` | – |
| Hapus | – | `DELETE /hr/group/positions/{id}` | `organization_setup:delete` | AC15 |

The positions are the second tab of the structure in the Group mode. "Simpan Urutan" and "Batalkan" stand below the list and wait for a change of the order.

### People

```wireframe
Sidebar @sidebar | Pengguna | Tambah Pengguna @primary
Cari | Perusahaan | Status akses
Table @table
Halaman Pertama @muted | Berikutnya @muted
```

| Element | Data shown (names) | Action → endpoint (Group, Company) | Permission | AC |
|---|---|---|---|---|
| Row | `name`, `username`, Jabatan (Company) or `group_role_name` (Group), `access_state` | `POST /hr/group/accounts/search`, `POST /hr/accounts/search` | read | AC17 |
| Toolbar | title with `total`; reload; "Kolom"; "CSV"; "Cetak" | the list; `POST …/export`, `POST …/print` | read; export | AC2, AC3, AC12 of the [plan](../../plans/2027-01-02-data-table.md) |
| Header | – | a click sorts: username, name | read | AC6 |
| Row checkbox, header checkbox | – | selects rows for a report; the header selects the page | export | AC11, AC13 |
| Detail | – | an arrow button opens the object page | read | AC5 |
| Pager | `total`, `page`, `limit` | first, previous, next, last, rows per page | read | AC8 to AC10 |
| Tambah Pengguna | `name`, `email`, one Jabatan (Company) or a list of Company and Jabatan plus a Group role (Group); in the Group mode `reason` when a right is given, preset to "Penyiapan awal" | `POST /hr/group/accounts`, `POST /hr/accounts` | write | AC7, AC16 |
| Choice of a Jabatan | `id`, `label`, `hint` | `GET …/roles/options` | reference `company_role` | AC7 |
| Dialog after the save | the link, once, with "Salin Tautan" | the answer of the save | – | AC16 |

### Person

```wireframe
Sidebar @sidebar | Kembali @muted | Sari (SAR) | Aktif | Lainnya @muted
Nama | Email | Simpan @primary
Role Grup | Ubah @muted
PT A | HR · Manager | Ubah @muted | Keluarkan @danger
Tautan Akses | Buat Tautan @muted | Akhiri Semua Akses @danger
```

| Element | Data shown (names) | Action → endpoint (Group, Company) | Permission | AC |
|---|---|---|---|---|
| Header, form | `name`, `username`, `email`, `version` | `GET`, `PATCH` on `/hr/group/accounts/{id}`, `/hr/accounts/{id}` | read, write | AC17 |
| Jabatan per Company | `company_name`, `role_name` | `PUT`, `DELETE` with `reason` in the Group mode, on `/hr/group/accounts/{id}/companies/{company_id}/role`, `/hr/accounts/{id}/role` | write | AC10 |
| Role Grup | `group_role_name`; Group only | `PUT`, `DELETE /hr/group/accounts/{id}/group-role` | `account_setup:write` | AC11 |
| Tautan Akses, Akhiri Semua Akses, Atur Ulang Verifikasi | the access state | the implemented operations of `auth` | access, reset_factor | – |

### Copy

| Place | Text | Shows when |
|---|---|---|
| Titles | "Struktur Organisasi" · "Atur divisi, posisi, jabatan, dan hak akses. Klik kotak untuk membuka detailnya."; "Pengguna" · "Orang yang dapat memakai aplikasi HR."; in the panel of the Group "Role Grup" · "Hak akses untuk menyiapkan semua Perusahaan." | always |
| Buttons | "Tambah Divisi", "Tambah Jabatan", "Tambah Posisi", "Tambah Pengguna", "Tambah Role Grup", "Simpan Urutan", "Simpan Hak Akses", "Salin dari Perusahaan Lain", "Buat Tautan", "Salin Tautan" | with the right |
| Chart | tabs "Bagan", "Posisi & Urutan"; "Semua Perusahaan"; "Cari perusahaan, divisi, atau jabatan" (Company mode "Cari divisi atau jabatan"); "Lipat Semua", "Buka Semua"; "Perkecil Bagan", "Perbesar Bagan", "Pas Layar", "Reset"; "<n> Perusahaan"; "<n> divisi · <m> jabatan"; "<n> jabatan · <m> orang"; "Struktur belum diisi"; "Belum ada jabatan"; "<n> sub-divisi dilipat"; "<n> hasil" during a search; "<n> role"; "Struktur ini gagal dimuat" · [Coba Lagi]; "Bagan menampilkan paling banyak 20 Perusahaan. Pilih Perusahaan untuk melihat yang lain." | the chart |
| Name of the scroll region | "Bagan struktur organisasi. Geser dengan tombol panah atau seret latarnya." | screen reader |
| Panels | "Profil Divisi", "Jabatan", "Aksi", "Posisi", "Urutan", "Orang", "Hak Akses", "Pemegang"; "Tambah Sub-divisi", "Simpan Perubahan", "Atur Hak Akses", "Salin dari Jabatan Lain", "Hapus Divisi", "Hapus Jabatan", "Buka Halaman Perusahaan" | panels |
| Not possible to delete | "Hapus butuh divisi tanpa sub-divisi dan tanpa jabatan."; "Pindahkan <n> orang ke jabatan lain sebelum menghapus." | below a disabled "Hapus" |
| Rights dialog | "Hak Akses · <nama>"; "Perubahan berlaku untuk <n> orang setelah disimpan."; "Cari modul atau hak akses"; "Semua Modul"; "Tidak ada hak akses yang cocok" · "Ubah pencarian, atau pilih Semua Modul."; "Belum ada perubahan", "Perubahan belum disimpan", "<n> ditambahkan", "<n> dicabut" | dialog |
| Copy into the draft | "Salin dari Jabatan Lain", for a Group role "Salin dari Role Grup Lain"; "Pilihan diganti dengan hak akses <nama>. Periksa, lalu simpan."; "Tidak ikut disalin, karena Anda tidak memilikinya: <hak>." | after a copy; without the second part when nothing stays |
| Positions | "Urutan 1 adalah posisi tertinggi. Seret baris, atau pakai Naik dan Turun."; "Urutan berubah dan belum disimpan."; "Batalkan"; the spoken steps of a drag in `organization.labels.ts` | tab |
| Levels | "Tidak Ada", "Lihat", "Kelola" | rights |
| Reasons for a change of rights | "Penyiapan awal", "Tugas bertambah", "Tugas berkurang", "Perbaikan data", "Lainnya" | rights |
| Row without rights | "Belum ada hak akses" | no right |
| Right that cannot be given | "Anda tidak memiliki hak ini, jadi Anda tidak dapat memberikannya." | `grantable` is false |
| Own Jabatan | "Anda tidak dapat mengubah hak akses Anda sendiri." | own Jabatan or Group role |
| Expand button of a Division | "Buka", "Tutup" | on hover and on focus |
| Empty structure | "Belum ada Divisi" · "Tambahkan Divisi pertama, atau salin dari Perusahaan lain." | no Division; the second part in the Group mode |
| Empty positions | "Belum ada Posisi" · "Tambahkan tingkat jabatan, mulai dari yang tertinggi." | no Position |
| Empty people | "Belum ada Pengguna" · "Tambahkan orang yang mengelola HR." | no person |
| No match | "Pengguna tidak ditemukan" · "Ubah pencarian atau filter."; "Divisi atau jabatan tidak ditemukan" · "Ubah pencarian." | people; structure |
| Empty Group roles | "Belum ada Role Grup lain" · "Tambahkan role untuk orang yang menyiapkan semua Perusahaan." | only the system role exists |
| Dialog Hapus Role Grup, Posisi | "Hapus role <nama>?", "Hapus posisi <nama>?" · "Tindakan ini tidak dapat dibatalkan." · [Batal] [Hapus] | before the action |
| Dialog Hapus Divisi | "Hapus divisi <nama>?" · "Tindakan ini tidak dapat dibatalkan." · [Batal] [Hapus] | before the action |
| Dialog Hapus Jabatan | "Hapus jabatan <nama>?" · "Hak akses jabatan ini ikut terhapus. Tindakan ini tidak dapat dibatalkan." · [Batal] [Hapus] | before the action |
| Dialog Keluarkan | "Keluarkan <orang> dari <Perusahaan>?" · "Orang ini langsung kehilangan akses ke Perusahaan tersebut." · [Batal] [Keluarkan] | before the action |
| Still in use | "Divisi ini masih memiliki sub-divisi atau jabatan." / "Jabatan ini masih dipegang <n> orang." / "Posisi ini masih dipakai jabatan." | 409 `in_use` |
| Name taken | "Nama ini sudah dipakai di tempat yang sama." | 409 `name_taken` |
| Cycle | "Divisi tidak dapat dipindahkan ke bawah dirinya sendiri." | 409 `division_cycle` |
| Jabatan exists | "Jabatan ini sudah ada di divisi tersebut." | 409 `role_exists` |
| General texts of new codes, in `ERROR_TEXT` | `code_taken`: "Kode ini sudah dipakai." · `in_use`: "Data ini masih dipakai oleh data lain. Lepaskan dahulu, lalu coba lagi." · `limit_reached`: "Jumlah data sudah mencapai batas. Hapus yang tidak dipakai, lalu coba lagi." · `system_role`: "Administrator Sistem tidak dapat diubah." The other new codes use the texts of this table | no feature text replaces it |
| Email taken | "Email ini tidak dapat dipakai. Periksa kembali, atau hubungi HR Grup." | 409 `email_taken` |
| Managed by the Group | "Akses orang ini diatur oleh HR Grup." | 403 on a person of the own Company |
| Link not allowed | "Anda tidak dapat membuat tautan untuk orang ini, karena ia memiliki hak akses yang tidak dapat Anda berikan." | 403 in the Group mode |
| Link dialog | "Kirim tautan ini ke <nama>" · "Tautan hanya tampil sekali dan berlaku 24 jam." | after the save |
| Copy changed | "Struktur asal sudah berubah. Periksa kembali sebelum menyalin." | 409 `stale_version` |
| Success | "Divisi disimpan", "Jabatan disimpan", "Hak akses disimpan", "Pengguna disimpan", "Struktur disalin" | after the answer |
| Lost answer of Tambah Pengguna | "Status penyimpanan belum pasti. Periksa daftar Pengguna dahulu." | no answer |
| Fields and choices | "Divisi Induk", "Tanpa divisi induk"; hint of an option "di bawah <divisi induk>"; "Pilih divisi", "Cari divisi", "Divisi tidak ditemukan"; "Pilih posisi", "Cari posisi", "Posisi tidak ditemukan"; "Pilih perusahaan"; "Pilih alasan" | forms |
| Search of the Companies | "Cari perusahaan", "Perusahaan tidak ditemukan" | choice of a Company |
| Titles of the sheets | "Ubah Divisi", "Pindahkan Divisi", "Ubah Posisi", "Ubah Nama Role Grup"; for a new record the text of its button; "Tambah Sub-divisi" · "Di bawah <divisi>." | sheets |
| Submit | "Tambah" for a new record, "Simpan" for a change; "Menyimpan...", "Menghapus...", "Menyalin..." while it runs; "Lengkapi: …", "Perbaiki: …" | forms |
| Messages of the fields | "Nama wajib diisi.", "Nama maksimal 100 karakter.", "Pilih divisi.", "Pilih posisi.", "Pilih alasan." | the field is empty or wrong |
| No Position yet | "Belum ada Posisi. Posisi ditambahkan di mode Grup, menu Struktur Organisasi, tab Posisi & Urutan." | in Tambah Jabatan |
| Scope of a Group action (DS-HR05) | "Berlaku untuk 1 Perusahaan: <nama>."; for a Position "Berlaku untuk semua Perusahaan." | each sheet, panel, and dialog of the Group mode |
| Limit of Divisions | "Struktur divisi sudah mencapai batas tingkat atau jumlah. Pilih divisi induk lain, atau hapus divisi yang tidak dipakai." | 409 `limit_reached` |
| Group role in use | "Role ini masih dipegang <n> orang." | 409 `in_use` |
| More success texts | "Divisi dihapus", "Jabatan dihapus", "Posisi disimpan", "Posisi dihapus", "Urutan posisi disimpan", "Role Grup disimpan", "Role Grup dihapus" | after the answer |
| Lost answer | "Status penyimpanan belum pasti. Periksa struktur organisasi dahulu.", and the same with "daftar Posisi", "daftar Role Grup", "hak akses" | no answer |
| Rights | "Modul", "Tingkat Akses <modul>"; "Pemegang"; "Belum ada orang yang memegangnya."; "dan <n> orang lainnya"; "Lihat Hak Akses" without the right to give; "Tutup" | dialog and panel |
| Columns | "Urutan", "Posisi", "Aksi"; "Nama", "Orang", "Hak Akses", "Aksi" | Positions; Group roles |
| Dialog before rights go away | "Cabut hak akses dari <n> orang?" · "Orang yang memegang <nama> langsung kehilangan hak yang dicabut." · [Batal] [Cabut Hak Akses]. In the Group mode it starts with the scope: the line of DS-HR05, or "Hak akses untuk menyiapkan semua Perusahaan." for a Group role | a save removes a right and somebody holds the role (FF08) |
| Copy wizard | "Memeriksa..."; "Pilih perusahaan."; "Salin Divisi dan Jabatan ke Perusahaan lain."; "Pilih Perusahaan yang berbeda."; "Tidak ada Divisi atau Jabatan baru untuk disalin."; "Tidak ada yang dilewati."; "Divisi baru", "Jabatan baru", "Dilewati", "Hak akses", "Ikut disalin", "Tidak disalin"; "Periksa Kembali" | wizard |
| People, list | "Cari" · "Cari nama atau nama pengguna"; "Semua Perusahaan"; "Status Akses" · "Semua Status"; "Belum Aktif", "Aktif", "Ditutup"; columns "Nama", "Nama Pengguna", "Jabatan" or "Role Grup", "Status Akses"; "Belum ada" | list; an empty cell |
| People, fields | "Nama", "Email", "Perusahaan", "Jabatan", "Role Grup", "Alasan"; "Pilih jabatan", "Cari jabatan", "Jabatan tidak ditemukan", "Pilih jabatan."; "Tanpa Role Grup", "Pilih role", "Cari role", "Role tidak ditemukan", "Pilih role." | forms |
| Add in the Group mode | "Pilih minimal satu Perusahaan, atau satu Role Grup." while nothing is chosen; "Tambah perusahaan lain" after the first; "Keluarkan"; "Berlaku untuk <n> Perusahaan: <A>, <B>." | sheet |
| Person, roles | "Beri Jabatan", "Ubah Jabatan", "Beri Role Grup", "Ubah Role Grup"; "Belum ada Jabatan", "Belum ada Role Grup" | page of a person |
| Dialog Keluarkan of a Group role | "Keluarkan <orang> dari Role Grup <nama>?" · "Orang ini langsung kehilangan akses ke mode Grup." · [Batal] [Keluarkan]; "Mengeluarkan..."; "<orang> dikeluarkan" | before the action; success of both |
| Access link | "Tautan Akses" · "Tautan baru menggantikan tautan sebelumnya."; "Membuat..."; "Tautan hanya tampil sekali dan berlaku 1 jam." for a reset; "Tautan disalin"; "Tutup" | section and dialog |
| Link after a new right | "Bila haknya bertambah, tautan yang belum dipakai tidak berlaku lagi. Buat tautan baru bila orang ini belum memiliki kata sandi." | after a Jabatan or a Group role was given, while the person has no password |
| End all access | "Akhiri semua akses <orang>?" · "Orang ini langsung keluar dari semua perangkat dan harus masuk lagi." · [Batal] [Akhiri Semua Akses]; "Mengakhiri..."; "Semua akses diakhiri" | before the action |
| Reset of the verification | "Atur ulang verifikasi <orang>?" · "Orang ini langsung keluar dari semua perangkat, lalu memasang verifikasi dua langkah lagi saat masuk." · [Batal] [Atur Ulang Verifikasi]; "Mengatur ulang..."; "Verifikasi diatur ulang" | before the action |
| Person, notes | "Anda tidak dapat mengubah akses Anda sendiri."; "Nama ini berasal dari data karyawan." | the own page; a name of an Employee |
| Person, lost answer | "Status penyimpanan belum pasti. Periksa data Pengguna ini dahulu."; for the end of access and the reset "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan." | no answer |

New terms for `docs/product-context.md`: Division (Divisi), Position (Posisi), Company role (Jabatan), Group role (Role Grup), HR user (Pengguna).

## Permission matrix

The roles are examples. A Group role and a Jabatan can hold any part.

| Action (permission) | Group admin | Company admin | Group admin without the right to give rights |
|---|---|---|---|
| structure of each Company, read and change (`organization_setup:read`, `:write`) | allow | deny | allow |
| delete there (`organization_setup:delete`) | allow | deny | allow |
| give rights there, and a Jabatan that holds rights (`organization_setup:grant`) | allow | deny | deny |
| own structure, read and change (`organization:read`, `:write`) | deny | allow | deny |
| delete in the own Company (`organization:delete`) | deny | allow | deny |
| give rights in the own Company (`organization:grant`) | deny | allow | deny |
| Group roles (`group_role:read`, `:write`, `:delete`, `:grant`) | allow | deny | deny |
| people of every Company (`account_setup:read`, `:write`) | allow | deny | allow |
| people of the own Company (`account:read`, `:write`) | deny | allow | deny |
| links and sessions of every person (`account_setup:access`) | allow | deny | allow |
| reset of the second factor (`account_setup:reset_factor`) | allow | deny | allow |
| links and sessions in the own Company (`account:access`) | deny | allow | deny |
| CSV and print of every person (`account_setup:export`), planned | allow | deny | allow |
| CSV and print of the own people (`account:export`), planned | deny | allow | deny |

## List loading mode (user decision, FD04)

| Screen | Mode | Page size | `staleTime` | Decided |
|---|---|---|---|---|
| People | paged | 20 | 30 s | 2026-12-31, by user |
| Structure, Positions, Group roles | complete, with a limit (`data.md`) | – | 30 s | 2026-12-31: a tree and a ranked list need all rows |

## List state in the URL (FD04)

| URL param | Control | Default |
|---|---|---|
| `tab` | "Bagan" or "Posisi & Urutan", Group mode | the chart |
| `company` | choice of the Company, Group mode | every Company |
| `group_role` | the open rights of a Group role | – |
| `division`, `role`, `of` | the open panel; `of` is its Company while the chart shows every Company, or `group` for the panel of the Group | – |
| `access` | filter of the people | all |
| `cursor` | pager of the people; leaves with the plan of the data table | – |
| `page`, `limit`, `sort` | pager, rows per page, and header of the people; planned | 1, 20, `name` |

The number of Jabatan per Position and the number of Companies per person are not shown: row level security hides them from a list of the Group (ADR 0025). The
detail of a person shows each Company.

The search text of the people holds names. It stays out of the URL and travels in a POST (FS11).

## Forms

| Form | Fields | Server errors mapped (FF06) |
|---|---|---|
| Division | `name`, `parent_id` | 409 `name_taken` → `name`, 409 `division_cycle` → `parent_id`, `stale_version` → banner |
| Jabatan | `division_id`, `position_id` | 409 `role_exists` → `position_id` |
| Position, Group role | `name` | 409 `name_taken` → `name` |
| rights | `keys`, `reason` | 403 → message, `stale_version` → banner |
| person | `name`, `email`, `roles`, `group_role_id` | 409 `email_taken` → `email`, 422 → fields |

Every form and every dialog with a reason follows DS-O04: the button stays disabled until the input is complete, and after the save. The line above it is "Lengkapi:
<label>, <label>." for empty fields and "Perbaiki: <label>." for wrong ones. An edit form without a change shows no line.
