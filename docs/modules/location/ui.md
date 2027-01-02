# Location — UI

Status of every item: planned. Design rules: `docs/DESIGN.md`. Feature code: the feature `location` of `apps/hr-web`.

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
Table @table
Halaman Pertama @muted | Berikutnya @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Perusahaan | options of active Companies; Group only | `GET /hr/group/companies/options`; sets `company` | `location_setup:read` | – |
| Row | `code`, `name`, `kind`, `address`, `time_zone`, `status` | open the detail | read | AC1, AC11 |
| Cari, Jenis, Status | – | `GET …` | read | – |
| Tambah Lokasi | – | open the new page | write | AC2 |

The Group list shows no row before a Company is chosen. "Tambah Lokasi" hides until then.

### New Location, and Location

From `lg`, the fields stand at the left and the map at the right. Below `lg`, the map follows the address.

```wireframe
Sidebar @sidebar | Kembali @muted | Toko Contoh | Aktif | Nonaktifkan @muted | Hapus @danger
Kode | Nama | Peta @table
Jenis | Peta @table
Alamat | Cari di Peta @muted | Peta @table
Latitude | Longitude | Hapus Titik @muted
Radius | Zona Waktu
Simpan @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Form, new | `code`, `name`, `kind`, `address`, `point`, `time_zone` | `POST …` | write | AC2 to AC10 |
| Form, change | the same and `version` | `GET …/{id}`, `PUT …/{id}` | read, write | AC2 to AC10 |
| Cari di Peta | at most 5 results: `label`, `latitude`, `longitude` | `GET …/places?q=` with the text of Alamat | write | AC13, AC14 |
| A result | – | sets the point; asks nothing about the address and never changes it | write | – |
| Peta | tiles, the pin, the circle of the radius, the credit | click or drag sets the point; arrow keys move the pin | write | AC15 |
| Latitude, Longitude | the point, 6 decimals | typed or pasted; the way without a map and without a mouse | write | AC14 |
| Hapus Titik | – | clears the point and the radius; Zona Waktu becomes a choice | write | AC9 |
| Radius | `radius_m`; shows only with a point | number, starts with 100 | write | AC6 |
| Zona Waktu, with a point | the zone as text | `GET …/zone?latitude=&longitude=` after the point rests for 500 ms | write | AC7, AC8, AC10 |
| Zona Waktu, without a point | WIB, WITA, WIT | radio | write | AC9 |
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
| New page, title | "Tambah Lokasi" | new |
| Fields | "Kode", "Nama", "Jenis", "Alamat", "Latitude", "Longitude", "Radius (meter)", "Zona Waktu" | always |
| Kinds | "Kantor", "Toko", "Gudang", "Pabrik", "Lainnya" | field and filter |
| Zones | "WIB", "WITA", "WIT" | field and list |
| Help of Kode | "Singkatan yang unik di Perusahaan ini, paling banyak 20 karakter. Contoh: JKT-01." | always |
| Help of the point | "Opsional. Klik peta, geser pin, atau isi koordinat." | always |
| Help of Radius | "50 sampai 1.000 meter." | with a point |
| Help of Zona Waktu | "Mengikuti titik peta." | with a point |
| Search button | "Cari di Peta"; while it runs "Mencari..." | with an address |
| No result | "Alamat tidak ditemukan. Coba alamat yang lebih singkat, atau klik peta." | 0 results |
| Search busy | "Pencarian sedang ramai. Coba lagi sebentar." | 429 |
| Search down | "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat." | 503, 504 |
| Map down | "Peta tidak dapat dimuat. Koordinat tetap dapat diisi." · [Coba Lagi] | the map fails |
| Messages of the fields | "Kode wajib diisi.", "Kode maksimal 20 karakter.", "Kode ini sudah dipakai.", "Nama wajib diisi.", "Nama maksimal 200 karakter.", "Nama ini sudah dipakai.", "Pilih jenis.", "Alamat wajib diisi.", "Alamat maksimal 500 karakter.", "Isi latitude dan longitude.", "Koordinat ini di luar Indonesia.", "Radius harus 50 sampai 1.000 meter.", "Pilih zona waktu." | the field is empty or wrong |
| Submit | "Tambah" for a new one, "Simpan" for a change | form |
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
| Locations, both modes | paged | 20 | 30 s | 2027-01-02, by user (accepted ASSUMPTION) |

## List state in the URL (FD04)

| URL param | Control | Default |
|---|---|---|
| `company` | Company; Group only | empty |
| `q` | search by the start of the name or the code; a Location is no person | empty |
| `kind`, `status` | select | all |
| `cursor` | pager; a change of another param clears it | – |

## Forms

| Form | Fields | Server errors mapped (FF06) |
|---|---|---|
| new, change | `code`, `name`, `kind`, `address`, `point`, `time_zone` | 409 `code_taken` → `code`, 409 `name_taken` → `name`, 409 `stale_version` → banner, 409 `invalid_state` and `limit_reached` → message, 422 → fields |
| status, delete | – | 409 `invalid_state`, `in_use`, `stale_version` → message in the dialog |

The form follows DS-O04 and DS-O05. A failed or slow zone lookup never locks the submit button: the server computes the zone at the save (BR7).
