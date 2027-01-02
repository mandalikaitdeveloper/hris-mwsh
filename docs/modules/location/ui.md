# Location — UI

Status: implemented. Design rules: `docs/DESIGN.md`. Feature code: the feature `location` of `apps/hr-web`.

One set of components serves both modes. The Group mode adds the choice of a Company.

## Screen flow

```mermaid
flowchart LR
  home["Group: start"] -->|"Lokasi, Buka"| glist["Group: list"]
  glist -->|"choose a Company"| glist
  glist -->|"Tambah Lokasi"| form["New Location"]
  clist["Company: list"] -->|"Tambah Lokasi"| form
  glist -->|"row"| detail["Location"]
  clist -->|"row"| detail
  form -->|"save"| detail
  detail -->|"Nonaktifkan"| off{{"Dialog: deactivate"}}
  detail -->|"Hapus"| del{{"Dialog: delete"}}
  del -->|"deleted"| glist
```

Entry points: a Group admin starts at `/group`, a Company admin at the menu "Lokasi".

## Screens

`<co>` stands for `/c/$companyId`.

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) |
|---|---|---|---|---|---|---|
| `/group/locations` | hr-web | group: one place prepares the Locations of every Company | Locations of the chosen Company | list | `location_setup:read` | Tambah Lokasi (`location_setup:write`) |
| `/group/locations/$companyId/new` | hr-web | group: the same reason | New Location | object page | `location_setup:write` | Tambah |
| `/group/locations/$companyId/$locationId` | hr-web | group: the same reason | One Location | object page | `location_setup:read` | Simpan, Nonaktifkan, Aktifkan (`location_setup:write`); Hapus (`location_setup:delete`) |
| `<co>/locations` | hr-web | company | Own Locations | list | `location:read` | Tambah Lokasi (`location:write`) |
| `<co>/locations/new` | hr-web | company | New Location | object page | `location:write` | Tambah |
| `<co>/locations/$locationId` | hr-web | company | One Location | object page | `location:read` | Simpan, Nonaktifkan, Aktifkan (`location:write`); Hapus (`location:delete`) |

Sidebar, both modes: "Lokasi" stands in the group ORGANISASI, below "Struktur Organisasi", with the icon `MapPin`.

## Elements

`…` is the base of the mode: `/hr/locations` or `/hr/group/companies/{company_id}/locations`.

### List

```wireframe
Sidebar @sidebar | Lokasi | Tambah Lokasi @primary
Perusahaan | Cari | Jenis | Status
Muat Ulang @muted | Kolom @muted
Table @table
50 Lokasi dimuat @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Perusahaan | options of active Companies; Group only | `GET /hr/group/companies/options`; sets `company` | `location_setup:read` | – |
| Row | `name`, `code`, `kind`, `address`, `regency_name`, `time_zone`, `status` | the name and the arrow "Detail" open the detail | read | AC1, AC11 |
| Header "Nama" | – | changes the sort: up, down | read | – |
| Muat Ulang, Kolom | – | parts of the shared table | read | – |
| End of the list | count of the loaded rows | the next page loads when the end comes into view: `GET …` with the cursor | read | – |
| Cari, Jenis, Status | – | `GET …` | read | – |
| Tambah Lokasi | – | open the new page | write | AC2 |

The Group list shows no row before a Company is chosen. "Tambah Lokasi" hides until then.

### New Location, and Location

Status of this layout, of the search box, and of "Lokasi Saat Ini": implemented. User, 2027-01-02.

Object page with four cards. From `xl`, "Identitas", "Alamat dan Wilayah", and "Kontak" stand at the left. "Titik di Peta" stands at the right, and its map takes
the free height, at least 320 px. Below `xl` there is one column: Identitas, Alamat dan Wilayah, Titik di Peta, Kontak. The footer stays visible at each width (DS-B02).
At 1440 x 900 a new form shows every required field without a scroll.

```wireframe
Sidebar @sidebar | Kembali @muted | Toko Contoh | Aktif | Nonaktifkan @muted | Hapus @danger
Kode | Nama | Cari tempat atau alamat | Cari @muted | Lokasi Saat Ini @muted
Jenis | Peta @table
Alamat | Peta @table
Wilayah | Peta @table
Kode Pos | Zona Waktu | Peta @table
Telepon | Latitude | Longitude | Radius | Hapus Titik @muted
Lengkapi: Nama, Kode. | Batal @muted | Simpan @primary
```

- Pairs on one row: Kode and Nama, Kode Pos and Zona Waktu, and Latitude, Longitude, and Radius where the card is wide enough.
- The results of the search lie over the map, and Esc closes them. The box asks nothing while a person types (BR12).
- "Batal" goes back to the list and asks first when something changed (DS-O05). The line of DS-O04 stands at the left of the footer.
- A reader and an inactive Location get the same cards as text, without the search, without "Lokasi Saat Ini", and without the footer.
- The position is read once with `getCurrentPosition`: high accuracy, a limit of 10 seconds, and no kept position. A new press replaces an older one. An answer
  that comes after the page closed, after a newer press, or during a save changes nothing.
- The suggestion goes away after "Pakai Alamat Ini", after another change of the point, and after "Hapus Titik".

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Form, new | `code`, `name`, `kind`, `address`, `district_code`, `village_code`, `postal_code`, `time_zone`, `phone`, `point` | `POST …` | write | AC2 to AC10, AC17 to AC19 |
| Form, change | the same and `version` | `GET …/{id}`, `PUT …/{id}` | read, write | AC2 to AC10 |
| Search box, "Cari" | at most 5 results: `label`, `latitude`, `longitude` | `GET …/places?q=` with the text of the box, 3 to 200 characters. An empty box takes Alamat, the district, and the regency | write | AC13, AC14 |
| Lokasi Saat Ini | the accuracy in meters | the position of the browser sets the point, then `GET …/places/at` | write | AC29, AC30 |
| Pakai Alamat Ini | `address`, `region` | fills Alamat, Wilayah, Kode Pos, and Zona Waktu. Without a region it fills Alamat only | write | AC31 |
| A result | – | sets the point; asks nothing about the address and never changes it | write | – |
| Peta | tiles, the pin, the circle of the radius, the credit | click or drag sets the point; arrow keys move the pin | write | AC15 |
| Latitude, Longitude | the point, 6 decimals | typed or pasted; the way without a map and without a mouse | write | AC14 |
| Hapus Titik | – | clears the point and the radius | write | AC5 |
| Radius | `radius_m`; shows only with a point | number, starts with 100 | write | AC6 |
| Wilayah | results: the names of the village, the district, the regency, and the province, `postal_code`, `time_zone` | combobox that searches after 3 characters and a rest of 300 ms, `GET …/regions?q=`; a choice fills Kode Pos and Zona Waktu. The box then names the choice, and below it the chosen levels show as text | write | AC7, AC18, AC20 |
| Kode Pos | `postal_code` | 5 digits; HR can change it | write | AC19 |
| Zona Waktu | WIB, WITA, WIT | radio; HR can change it. A note shows while it differs from the province | write | AC7, AC9 |
| Telepon | `phone` | text | write | AC17 |
| Nonaktifkan, Aktifkan | `status`, `version` | `POST …/{id}/deactivate`, `POST …/{id}/activate` | write | AC11 |
| Hapus | – | `DELETE …/{id}` | delete | AC12 |

A person without the write right sees the values as text and the map without a movable pin. So does everybody for an inactive Location.

### Group start `/group`

A fifth step "Lokasi" joins `../company/ui.md` → Group start. Its data is `without_locations` of `GET /hr/group/setup`. It is done when each active
Company has at least one active Location. "Buka" opens `/group/locations` and hides without its read right (AC16).

## Copy

| Place | Text | Shows when |
|---|---|---|
| List, title | "Lokasi" · "Tempat kerja karyawan di setiap Perusahaan." | Group |
| List, title | "Lokasi" · "Tempat kerja karyawan di Perusahaan ini." | Company |
| No Company chosen | "Pilih Perusahaan" · "Lokasi dikelola untuk satu Perusahaan setiap kali." | Group, first visit |
| Empty, first use | "Belum ada Lokasi" · "Tambahkan tempat kerja pertama Perusahaan ini." | no record |
| Empty, filter | "Lokasi tidak ditemukan" · "Ubah pencarian atau filter." | no match |
| Filter row | "Perusahaan"; "Cari" · "Cari nama atau kode"; "Jenis" · "Semua Jenis"; "Status" · "Semua Status"; "Hapus Filter" | always; the first in the Group mode |
| Filter "Perusahaan" | "Pilih perusahaan"; "Cari perusahaan"; "Perusahaan tidak ditemukan" | Group: no choice yet; the search box; no match |
| Columns | "Nama", "Kode", "Jenis", "Alamat", "Kabupaten/Kota", "Zona Waktu", "Status", "Detail" | list |
| New page, title | "Tambah Lokasi" | new |
| Fields | "Kode", "Nama", "Jenis", "Alamat", "Wilayah", "Kode Pos", "Zona Waktu", "Telepon (opsional)", "Latitude", "Longitude", "Radius (meter)" | always |
| Kinds | "Kantor", "Outlet", "Gudang", "Pabrik", "Lainnya" | field and filter |
| Zones | "WIB", "WITA", "WIT" | field and list |
| Help of Kode | "Singkatan yang unik di Perusahaan ini, paling banyak 20 karakter. Contoh: JKT-01." | always |
| Cards | "Identitas", "Alamat dan Wilayah", "Titik di Peta (opsional)", "Kontak" | always |
| Help of the point | "Klik peta, geser pin, atau isi koordinat." | always |
| Search box | name "Cari di Peta" · "Cari tempat atau alamat" | with the write right |
| Lokasi Saat Ini | "Lokasi Saat Ini"; while it runs "Mencari lokasi..." | with the write right |
| Position found | "Titik diambil dari perangkat ini, akurasi sekitar 35 meter. Geser pin jika kurang tepat." | accuracy of 200 m or better |
| Position not exact | "Akurasi hanya sekitar 1.200 meter. Geser pin ke posisi yang benar." | accuracy above 200 m |
| Position refused | "Browser tidak memberi izin lokasi. Buka izin lokasi di browser, atau cari tempatnya di peta." | no permission |
| Position missing | "Lokasi perangkat tidak terdeteksi. Coba lagi, atau cari tempatnya di peta." | no position, or 10 seconds are over |
| Position abroad | "Lokasi perangkat ini di luar Indonesia. Cari tempatnya di peta." | 422; the coordinates go back to the values from before the press; the radius stays |
| Suggested address | "Alamat di titik ini: Jalan Malioboro 52-58, Suryatmajan, Danurejan, Kota Yogyakarta." · [Pakai Alamat Ini] | an address or a region was found |
| Suggestion without a region | "Wilayah tidak dikenali. Pilih sendiri di kotak Wilayah." | an address without a region |
| No suggestion | "Alamat di titik ini tidak ditemukan. Isi sendiri." | nothing found, or the service failed |
| Suggestion, search busy | the text of "Search busy" | 429 |
| Help of Radius | "50 sampai 1.000 meter." | with a point |
| Help of Zona Waktu | "Terisi dari provinsi. Ubah hanya jika salah." | always |
| Zone differs | "Zona waktu provinsi ini adalah WITA." | the chosen zone differs from the province |
| Help of Telepon | "Nomor tempat kerja, bukan nomor pribadi." | always |
| Help of Alamat | "Jalan, nomor, dan patokan." | always |
| Wilayah, empty box | "Cari kelurahan, kecamatan, atau kode pos" | no region is chosen; also the hint of the search in the open list |
| Wilayah, a chosen region | "Sosromenduran, Gedongtengen"; a district: "Kecamatan Gedongtengen" | a region is chosen. The box cuts a long name |
| Wilayah, a result | "Sosromenduran, Gedongtengen, Kota Yogyakarta, DI Yogyakarta 55271"; a district: "Kecamatan Gedongtengen, Kota Yogyakarta, DI Yogyakarta" | results |
| Wilayah, chosen levels | "Kelurahan/Desa", "Kecamatan", "Kabupaten/Kota", "Provinsi" | a region is chosen |
| Wilayah, loading | "Mencari..." in the open list, as a polite live region | a search runs |
| Wilayah, no result | "Wilayah tidak ditemukan. Coba nama kecamatan atau kode pos." | 0 results |
| Wilayah, more results | "Hanya 20 hasil pertama. Tambahkan nama kota." | 20 results |
| Wilayah, failed | "Wilayah tidak dapat dimuat." · [Coba Lagi] | the read failed |
| Help of Kode Pos | "Terisi dari kelurahan. Ubah jika salah." | always |
| Loaded rows | "50 Lokasi dimuat" | below the table |
| First load | no visible text: the skeleton of the shared table with the name "Memuat data"; the filter row stays usable | before the first answer |
| First load failed | the general text of the error (`errorText`) · [Coba Lagi], above the table | the first read or a new filter failed |
| No read right | "Anda tidak memiliki akses ke halaman ini" and the general text of the error: the page of `RouteError`, without "Coba Lagi" | 403; the menu also hides "Lokasi" |
| Next page | "Memuat..."; "Muat Lagi" | while it loads; the button: on keyboard focus |
| Next page failed | "Lokasi berikutnya tidak dapat dimuat." · [Coba Lagi] | the loaded rows stay |
| Search button | "Cari"; while it runs "Mencari..." | 3 characters in the box, or an address |
| No result | "Alamat tidak ditemukan. Coba alamat yang lebih singkat, atau klik peta." | 0 results |
| Search busy | "Pencarian sedang ramai. Coba lagi sebentar." | 429 |
| Search down | "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat." | 503, 504 |
| Map down | "Peta tidak dapat dimuat. Koordinat tetap dapat diisi." · [Coba Lagi] | the map fails |
| Names of the map | "Peta", "Pin Lokasi", "Perbesar", "Perkecil", "Sumber Peta"; "© OpenStreetMap" | the name of each control; the credit shows always |
| Messages of the fields | "Kode wajib diisi.", "Kode maksimal 20 karakter.", "Kode ini sudah dipakai.", "Nama wajib diisi.", "Nama maksimal 200 karakter.", "Nama ini sudah dipakai.", "Pilih jenis.", "Alamat wajib diisi.", "Alamat maksimal 500 karakter.", "Isi latitude dan longitude.", "Koordinat ini di luar Indonesia.", "Radius harus 50 sampai 1.000 meter.", "Pilih wilayah.", "Kode pos harus 5 angka.", "Pilih zona waktu.", "Telepon maksimal 30 karakter." | the field is empty or wrong |
| Submit | "Tambah" for a new one, "Simpan" for a change; "Batal" beside it | form |
| Dialog Nonaktifkan | "Nonaktifkan <nama>?" · "Lokasi ini tidak dapat dipilih lagi. Datanya tetap tersimpan." · [Batal] [Nonaktifkan] | before the action |
| Aktifkan | no dialog (DS-M03) | – |
| Dialog Hapus | "Hapus <nama>?" · "Lokasi ini dihapus permanen." · [Batal] [Hapus] | before the action |
| In use | "Lokasi ini sudah dipakai, jadi tidak dapat dihapus. Nonaktifkan saja." | 409 `in_use` |
| Limit | "Jumlah Lokasi sudah mencapai batas 500." | 409 `limit_reached` |
| Success | "Lokasi disimpan", "Lokasi dinonaktifkan", "Lokasi diaktifkan", "Lokasi dihapus" | after the answer |
| Lost answer of Tambah | "Status penyimpanan belum pasti. Periksa daftar Lokasi dahulu." | no answer |
| Group start | "Lokasi"; state as in `../company/ui.md` → Copy | always |

## Permission matrix

| Action (permission) | Group admin | Company admin | Other HR person |
|---|---|---|---|
| list and read, each Company (`location_setup:read`) | allow | deny | deny |
| add, change, status, search, each Company (`location_setup:write`) | allow | deny | deny |
| delete, each Company (`location_setup:delete`) | allow | deny | deny |
| list and read, own Company (`location:read`) | deny | allow | deny |
| add, change, status, search, own Company (`location:write`) | deny | allow | deny |
| delete, own Company (`location:delete`) | deny | allow | deny |

## List loading mode (user decision, FD04)

| Screen | Mode | Page size | `staleTime` | Decided |
|---|---|---|---|---|
| Locations, both modes | infinite, the next page loads by scrolling | 50 | 30 s | 2027-01-02, by user |

- The shared `DataTable` gets a second paging part for this mode. Toolbar, header, column settings, "Detail", and rows look the same as in a numbered list.
- The list has no total, no page numbers, no selection, no CSV, and no print. The toolbar shows the title without a number.
- One page loads per arrival at the end, and none while a page loads. After a failed page, nothing loads before "Coba Lagi".
- "Muat Lagi" stays in the page for the keyboard and the screen reader. It is visually hidden until it has the focus. The count is a polite live region.
- At most 500 rows exist, so a list has at most 10 pages. There is no `maxPages` and no virtual list.

## List state in the URL (FD04)

| URL param | Control | Default |
|---|---|---|
| `company` | Company; Group only | empty |
| `q` | search by the start of the name or the code; a Location is no person | empty |
| `kind`, `status` | select | all |
| `sort` | header "Nama" | `name` |

The cursor is not in the URL. A change of a param starts the list again.

## Forms

| Form | Fields | Server errors mapped (FF06) |
|---|---|---|
| new, change | `code`, `name`, `kind`, `address`, `district_code`, `village_code`, `postal_code`, `time_zone`, `phone`, `point` | 409 `code_taken` → `code`, 409 `name_taken` → `name`, 409 `stale_version` → banner, 409 `invalid_state` and `limit_reached` → message, 422 → fields |
| status, delete | – | 409 `invalid_state`, `in_use`, `stale_version` → message in the dialog |

The form follows DS-O04 and DS-O05. Another region always fills the zone and the postal code again. A district alone has no postal code, so the field becomes empty. When the search of a
region fails, a new Location cannot be saved, and an existing one keeps its region.

## Import

Status: implemented. One wizard serves both modes. The step comes from the status of the import, so a reload goes on at the same place.

```mermaid
flowchart LR
  list["List"] -->|"Impor"| up["Unggah"]
  up -->|"Periksa Berkas"| check["Periksa"]
  check -->|"Impor 10 Baris, no wrong row"| run["Hasil"]
  check -->|"Unduh untuk Diperbaiki"| check
  check -->|"Ganti Berkas"| up
  run -->|"Unduh untuk Diperbaiki, after a failed run"| run
  run -->|"Lihat Lokasi"| list
```

| Route | Mode | Purpose | Floorplan | Permission | Actions |
|---|---|---|---|---|---|
| `/group/locations/import`, `/group/locations/import/$importId` | group: one file prepares several Companies | upload; check and result | wizard | `location_setup:import` | Unduh Template, Periksa Berkas, Impor |
| `<co>/locations/import`, `<co>/locations/import/$importId` | company | the same for the own Company | wizard | `location:import` | the same |

```wireframe
Sidebar @sidebar | Kembali @muted | Impor Lokasi
1 Unggah | 2 Periksa | 3 Hasil
Baru 8 | Sudah ada 3 | Salah 2
Lewati yang sudah ada | Perbarui yang sudah ada
Berkas belum bisa diimpor. Perbaiki 2 baris, lalu unggah lagi.
Semua 13 | Salah 2
Isi Berkas @table
Unduh untuk Diperbaiki @muted | Ganti Berkas @muted | Impor @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Button "Impor" of the list | – | opens the wizard; in the Group mode also without a chosen Company | import | AC21 |
| Unduh Template | – | `GET …/template` | import | AC22 |
| Table of the columns | name, required, example, help | `GET …/columns` | import | AC22 |
| Drop zone, Periksa Berkas | file name and size | `POST …` | import | AC21, AC22, AC27 |
| Counts; Group: one row per Company | `new`, `existing`, `wrong`, `wrong_on_update`, `ignored_columns` | `GET …/{import_id}` | import | AC21, AC23 |
| Choice skip or update | `existing`; hidden without a match. It changes at once which rows are wrong (BR26) | – | import | AC25 |
| Isi Berkas, in Periksa. Status: planned (docs/plans/2027-01-02-location-import.md, T12 and T13) | each row of the file: `line`, the status, `cells` below `columns`, and `reasons`; tabs "Semua" and "Salah" | `GET …/{import_id}/sheet` | import | AC21, AC24, AC33 |
| Table of the wrong rows, in Hasil after a failed run | line, Company code, column, message; the first 100 | – | import | AC32 |
| Impor | the number of new rows, and with "update" also of the matches: the server finds an equal row only in the run, and the result shows it as "Tidak Berubah". Without such a row the text is "Impor"; disabled while the file has a wrong row for the choice, and the alert says why (BR25) | `POST …/{import_id}/start` | import | AC21, AC23 |
| Hasil | `added`, `updated`, `unchanged`, `skipped`, or the failure with its rows; Group: per Company | `GET …/{import_id}` every 2 s until the end | import | AC21, AC23 |
| Unduh untuk Diperbaiki | – | `GET …/{import_id}/rows` | import | AC21 |

| Place | Text | Shows when |
|---|---|---|
| List button, title | "Impor"; "Impor Lokasi" | with the right |
| Hint | "Tambah atau perbarui banyak Lokasi dari satu berkas CSV." ; Group: "Satu berkas dapat berisi beberapa Perusahaan." | step 1 |
| Steps | "Unggah", "Periksa", "Hasil" | always |
| Template | "Unduh Template"; "Template ini untuk Perusahaan <nama>." ; Group: "Template ini untuk mode Grup. Isi Kode Perusahaan di setiap baris." | step 1 |
| Limits | "CSV, paling besar 1 MB dan 500 baris." | step 1 |
| Help for Excel | "Di Excel, pilih Simpan Sebagai, lalu CSV UTF-8." | step 1 |
| Drop zone | "Tarik berkas ke sini atau pilih berkas"; "Pilih Berkas" | no file |
| Check | "Periksa Berkas"; "Memeriksa berkas..." | a file is chosen; it runs |
| Counts | "Baru", "Sudah Ada", "Salah" | step 2 |
| Choice | "Lewati Lokasi yang sudah ada"; "Perbarui Lokasi yang sudah ada" · "Sel opsional yang kosong tidak menghapus data lama." | matches exist |
| Main button | "Impor 8 Baris"; "Ganti Berkas" | step 2; the first is disabled while a row is wrong, and hides when nothing changes |
| Locked | "Berkas belum bisa diimpor. Perbaiki 2 baris yang salah, lalu unggah lagi." | a wrong row; an alert above the table |
| Locked for update only | "2 baris tidak dapat diperbarui. Perbaiki baris itu, atau pilih Lewati Lokasi yang sudah ada." | wrong with "update" only |
| Download | "Unduh untuk Diperbaiki" · "Berisi semua baris. Kolom Alasan menjelaskan baris yang salah." | a wrong row |
| Nothing to do | "Tidak ada yang berubah. Semua Lokasi di berkas ini sudah ada." | no wrong row, and "skip" with matches only |
| Ignored columns | "Kolom ini tidak dikenal dan diabaikan: Catatan, PIC." | step 2, the file has an unknown column |
| File table | "Isi Berkas"; "Semua 13", "Salah 2"; "Baris", "Status", "Masalah", and the header names of the template | step 2; the tabs only with a wrong row |
| Status of a row | "Baru", "Dilewati", "Diperbarui", "Salah" | step 2 |
| Empty wrong cell | "(kosong)" | step 2, the cell is wrong and has no text |
| File table not loaded | "Isi berkas tidak dapat dimuat." · [Coba Lagi] | the read of the rows failed |
| Wrong rows | "Baris yang Salah"; "Baris", "Perusahaan", "Kolom", "Alasan"; "Hanya 100 baris salah pertama. Unduh berkas untuk melihat semuanya." | wrong rows exist |
| Dialog, Group | "Impor ke 2 Perusahaan?" and the names · [Batal] [Impor] | before the start (DS-HR05) |
| Running | "Impor sedang berjalan. Anda dapat menutup halaman ini." | pending, running |
| Result | "Impor selesai"; "Ditambahkan", "Diperbarui", "Tidak Berubah", "Dilewati"; "Lihat Lokasi"; "Impor Lagi" | the end |
| Failed | "Impor gagal. Tidak ada Lokasi yang berubah."; data changed: "Data berubah setelah pemeriksaan, dan 1 baris menjadi salah." with the wrong rows and the download; lost right: "Hak impor sudah dicabut."; stopped: "Impor berhenti. Coba lagi." | a run failed |
| Busy | "Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai." | 409, or the failure `busy` |
| Lost answer | "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan." | the answer of the start was lost, and the import is still a preview |
| Wrong file | "Berkas ini bukan CSV. Di Excel, simpan sebagai CSV UTF-8."; "Berkas rusak di baris 7."; "Kolom Kecamatan tidak ada."; "Kolom Kode ada dua kali."; "Berkas ini memakai template Grup. Unduh template Perusahaan."; "Berkas ini memakai template Perusahaan. Unduh template Grup."; "Berkas berisi lebih dari 500 baris."; "Berkas lebih besar dari 1 MB."; "Berkas tidak berisi data." | 422, 413 |
| Removed | "Impor ini sudah dihapus." · [Impor Lagi] | 404 |

The table "Isi Berkas" (planned (docs/plans/2027-01-02-location-import.md, T12 and T13), user 2027-01-02):

- It shows every row in the order of the file, with the cells as they were read. The columns stand in this order: Baris, Status, the columns of the template up to Nama, Masalah, the other columns.
- A row is "Salah" when it has a reason for the choice. Else it is "Baru" without a match, and "Dilewati" or "Diperbarui" with one. The choice changes the status, the tint, and the problems at once, without a call (BR26).
- A wrong row has a red tint, each wrong cell has a red border, and "Masalah" holds every reason with the name of its column. So color is never the only sign (DS-A05).
- The header stays while the rows scroll, and the table scrolls in its own box (DS-L05). It opens with "Semua". The tab is not in the URL: the rows are one answer of a preview, not a list of records (DS-G01).
- A cell is data of the file. The page shows it as plain text.
- The counts, the alert, and the lock come from the status of the import. So a failed read of the rows never opens the button.

Reasons of a wrong row use the messages of the fields. New ones: "Kecamatan tidak cocok dengan kode pos. Kecamatan untuk 55271: Gedongtengen.", "Kode pos tidak ditemukan.",
"Kelurahan tidak ditemukan di kecamatan ini.", "Ada lebih dari satu kelurahan dengan nama ini. Kosongkan kolom Kelurahan.", "Perusahaan tidak ditemukan atau nonaktif.", "Kode ini sudah ada di baris 4.",
"Nama ini sudah ada di baris 4.", "Lokasi ini nonaktif. Aktifkan dahulu.", "Jumlah Lokasi sudah mencapai batas 500.", "Radius hanya boleh diisi bersama koordinat.".

| Action (permission) | Group admin | Company admin | Other HR person |
|---|---|---|---|
| import, several Companies (`location_setup:import`) | allow | deny | deny |
| import, own Company (`location:import`) | deny | allow | deny |
