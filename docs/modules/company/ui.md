# Company — UI

Status of every item: implemented. Design rules: `docs/DESIGN.md`. Feature code: the feature `company` of `apps/hr-web`.

## Screen flow

```mermaid
flowchart LR
  home["Group: start"] -->|"Nama Grup"| name{{"Sheet: name"}}
  home -->|"Perusahaan"| list["Group: list"]
  list -->|"Tambah"| new{{"Sheet: new"}}
  new -->|"save"| detail["Group: detail"]
  list -->|"row"| detail
  detail -->|"Nonaktifkan or Aktifkan"| status{{"Dialog with reason"}}
  chome["Company: start"] -->|"Profil Perusahaan"| profile["Company: profile"]
```

Entry points: a Group admin starts at `/group`, a Company admin at `/c/$companyId`.

## Screens

| Route | App | Mode | Purpose | Floorplan | Permission | Actions (permission) |
|---|---|---|---|---|---|---|
| `/group` | hr-web | group: progress of the setup | Four setup steps with their state | overview | a Group role | open a step |
| `/group/companies` | hr-web | group: prepares every Company | Companies | list | `company_setup:read` | Tambah Perusahaan (`company_setup:write`) |
| `/group/companies/$companyId` | hr-web | group: prepares one Company | One Company | object page | `company_setup:read` | Simpan, Unggah Logo (`company_setup:write`); Nonaktifkan, Aktifkan (`company_setup:change_status`) |
| `/c/$companyId/profile` | hr-web | company | Own profile | object page | `company:read` | Simpan, Unggah Logo (`company:write`) |

## Elements

### Group start `/group`

```wireframe
Sidebar @sidebar | Beranda Grup
1 Nama Grup | Selesai | Ubah @muted
2 Perusahaan | 2 aktif | Buka @muted
3 Struktur Organisasi | PT B belum diisi | Buka @primary
4 Pengguna | PT B belum diisi | Buka @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Steps | `group_name`, `active_companies`, `without_structure`, `without_people` | `GET /hr/group/setup` | `company_setup:read` | AC1 |
| Nama Grup, Ubah | `name`, `version` | `PUT /hr/group/profile` | `company_setup:write` | AC1 |
| Buka | – | the screen of the step; it hides without its read right | – | – |

Without `company_setup:read` the page shows the menu entries of the person as links, without a state. The first open step has the one primary button. After the setup, each step shows its counts.

| Step | Done when |
|---|---|
| Nama Grup | the Group has a name |
| Perusahaan | at least one active Company exists |
| Struktur Organisasi | each active Company has at least one Jabatan |
| Pengguna | each active Company has at least one person with a right there. The system role does not count |

### Companies `/group/companies`

```wireframe
Sidebar @sidebar | Perusahaan | Tambah Perusahaan @primary
Cari | Status
Table @table
Halaman Pertama @muted | Berikutnya @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Row | `logo_url` or initials, `name`, `code`, `status` | open the detail | `company_setup:read` | AC5 |
| Toolbar | title with `total`; reload; "Kolom"; "CSV"; "Cetak" | the list; `POST …/export`, `POST …/print` | read; export | AC2, AC3, AC12 of the [plan](../../plans/2027-01-02-data-table.md) |
| Header | – | a click sorts: code, name, status | read | AC6 |
| Row checkbox, header checkbox | – | selects rows for a report; the header selects the page | export | AC11, AC13 |
| Detail | – | an arrow button opens the object page | read | AC5 |
| Pager | `total`, `page`, `limit` | first, previous, next, last, rows per page | read | AC8 to AC10 |
| Cari, Status | – | `GET /hr/group/companies` | `company_setup:read` | – |
| Tambah Perusahaan | `code`, `name`, `address`, `phone`, `email` | `POST /hr/group/companies` | `company_setup:write` | AC2, AC7 |

### Company detail `/group/companies/$companyId` and profile `/c/$companyId/profile`

```wireframe
Sidebar @sidebar | Kembali @muted | PT A | Aktif | Nonaktifkan @danger
Logo | Unggah Logo @muted | Hapus Logo @muted
Kode | Nama
Alamat
Telepon | Email
Simpan @primary
```

| Element | Data shown (names) | Action → endpoint (Group, Company) | Permission | AC |
|---|---|---|---|---|
| Form | `code`, `name`, `address`, `phone`, `email`, `version` | `PATCH /hr/group/companies/{id}`, `PATCH /hr/company` | `company_setup:write`, `company:write` | AC2, AC4 |
| Kode | text only on the profile | – | – | AC3 |
| Nonaktifkan, Aktifkan | `reason` from a fixed list; Group only | `POST …/deactivate`, `POST …/activate` | `company_setup:change_status` | AC3, AC5 |
| Unggah Logo | file | `POST …/logo/uploads`, then the storage, then `POST …/logo/uploads/{upload_id}/complete` | the write right | AC8, AC9 |
| Hapus Logo | – | `DELETE …/logo` | the write right | – |

A new Company is saved first. Its logo is a second step on the detail page, so a failed upload loses nothing (BR9).

### Copy

| Place | Text | Shows when |
|---|---|---|
| Start, title | "Beranda Grup" · "Siapkan Grup dan setiap Perusahaan di sini." | always |
| Steps | "Nama Grup", "Perusahaan", "Struktur Organisasi", "Pengguna" | always |
| Step state | "Selesai", "Belum diisi", "<n> aktif", "<nama> belum diisi", "<n> Perusahaan belum diisi" | by the data |
| List, title | "Perusahaan" · "Semua Perusahaan dalam Grup." | always |
| Fields | "Kode", "Nama", "Alamat", "Telepon", "Email" | always |
| Help of Kode | "Singkatan yang unik, paling banyak 20 karakter. Contoh: PTA." | always |
| Message of Kode | "Kode ini sudah dipakai." | the code is taken |
| Empty, first use | "Belum ada Perusahaan" · "Tambahkan Perusahaan pertama untuk memulai." | no record |
| Empty, filter | "Perusahaan tidak ditemukan" · "Ubah pencarian atau filter." | no match |
| Dialog Nonaktifkan | "Nonaktifkan <nama>?" · "Semua orang di Perusahaan ini langsung tidak dapat memakai aplikasi. Datanya tetap tersimpan." · Alasan · [Batal] [Nonaktifkan] | before the action |
| Dialog Aktifkan | "Aktifkan <nama>?" · "Orang dengan akses dapat memakai aplikasi lagi." · Alasan · [Batal] [Aktifkan] | before the action |
| Reasons to deactivate | "Kegiatan berhenti", "Berhenti sementara", "Salah data", "Lainnya" | in the dialog |
| Reasons to activate | "Kegiatan dimulai lagi", "Salah dinonaktifkan", "Lainnya" | in the dialog |
| Help of the logo | "JPEG atau PNG, paling besar 2 MB." | always |
| Dialog Hapus Logo | "Hapus logo <nama>?" · "Inisial Perusahaan tampil sebagai gantinya. Tindakan ini tidak dapat dibatalkan." · [Batal] [Hapus] | before the action |
| Logo too large | "File ini lebih besar dari 2 MB. Pilih gambar yang lebih kecil." | 413 |
| Logo refused | "File ini bukan gambar JPEG atau PNG yang dapat dibaca." | 422 |
| Logo, while it runs | "Mengunggah...", "Menghapus..." | the transfer, the removal |
| Logo removed | "Logo dihapus" | after the answer |
| Logo, lost answer | "Status logo belum pasti. Periksa logo di halaman ini, atau coba lagi." · [Coba Lagi] | the answer of the completion is lost (DS-M07) |
| Logo failed | "Logo belum tersimpan. Data Perusahaan tidak berubah." · [Coba Lagi] | storage or network failure |
| Name of the Group | field "Nama", button "Ubah"; lost answer "Status penyimpanan belum pasti. Periksa nama Grup dahulu." | sheet |
| Submit | "Tambah" for a new Company, "Simpan" for a change | forms |
| Status | "Aktif", "Nonaktif" | badge and filter |
| Filter row | "Cari" · "Cari nama atau kode"; "Status" · "Semua Status"; "Hapus Filter" | always; the last one with an active filter |
| Messages of the fields | "Kode wajib diisi.", "Kode maksimal 20 karakter.", "Nama wajib diisi.", "Nama maksimal 200 karakter.", "Alamat maksimal 500 karakter.", "Telepon maksimal 30 karakter.", "Email maksimal 254 karakter.", "Isi email seperti nama@perusahaan.co.id.", "Pilih alasan." | the field is empty or wrong |
| Empty value | "Belum diisi" | a field without a value, shown as text |
| Limit of Companies | "Jumlah Perusahaan sudah mencapai batas 100." | 409 `limit_reached` |
| Success of the status | "Perusahaan dinonaktifkan", "Perusahaan diaktifkan" | after the answer |
| Success | "Perusahaan disimpan", "Nama Grup disimpan", "Logo disimpan" | after the answer |
| Lost answer of Tambah | "Status penyimpanan belum pasti. Periksa daftar Perusahaan dahulu." | no answer |

## Permission matrix

| Action (permission) | Group admin | Company admin | Other HR person |
|---|---|---|---|
| list and read each Company (`company_setup:read`) | allow | deny | deny |
| add and change; name of the Group (`company_setup:write`) | allow | deny | deny |
| activate, deactivate (`company_setup:change_status`) | allow | deny | deny |
| CSV and print of the Companies (`company_setup:export`), planned | allow | deny | deny |
| read the own profile (`company:read`) | deny | allow | deny |
| change the own profile and logo (`company:write`) | deny | allow | deny |

## List loading mode (user decision, FD04)

| Screen | Mode | Page size | `staleTime` | Decided |
|---|---|---|---|---|
| Companies | paged | 20 | 30 s | 2026-12-31, by user |

## List state in the URL (FD04)

| URL param | Control | Default |
|---|---|---|
| `q` | search by name or code; a Company is no person | empty |
| `status` | select | all |
| `cursor` | pager; leaves with the plan of the data table | – |
| `page`, `limit`, `sort` | pager, rows per page, header; planned | 1, 20, `name` |

## Forms

| Form | Fields | Server errors mapped (FF06) |
|---|---|---|
| name of the Group | `name` | 409 `stale_version` → banner |
| new, edit | `code`, `name`, `address`, `phone`, `email` | 409 on `code`, 409 `stale_version` → banner, 422 → fields |
| status | `reason` | 409 `invalid_state` → message |

Every form and every dialog with a reason follows DS-O04: the button stays disabled until the input is complete, and after the save. The line above it is "Lengkapi:
<label>, <label>." for empty fields and "Perbaiki: <label>." for wrong ones. An edit form without a change shows no line.

## States

An inactive Company shows its data on the Group detail as text, with "Aktifkan" as the only action.
