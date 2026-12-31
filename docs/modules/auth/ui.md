# Auth — UI

Status of every item: implemented. Design rules: `docs/DESIGN.md`. Feature code: `apps/<app>/src/features/session/`, in both apps,
and `apps/employee-web/src/features/access/`. The change between the apps: `docs/architecture/0023-change-between-web-apps.md`.

## Screen flow

```mermaid
flowchart LR
  subgraph HR["hr-web"]
    hl["Sign-in"] -->|"has a factor"| hc["Code"]
    hl -->|"no factor yet"| hs["Setup"]
    hl -->|"trusted device"| hh["Start"]
    hc --> hh
    hs -->|"first code"| hr["Recovery codes"]
    hr -->|"ticked"| hh
  end
  subgraph EMP["employee-web"]
    al["Access link"]
    el["Sign-in"] --> eh["Start"]
  end
  al -->|"password set"| el
  al -->|"password set"| hl
  eh -->|"Buka Aplikasi HR"| hc
  hh -->|"Buka Aplikasi Karyawan"| eh
```

Entry points: an employee opens the access link once, then the sign-in of `employee-web`. HR opens the sign-in of `hr-web`.

## Screens

| Route | App | Mode | Purpose | Floorplan | Permission | Actions |
|---|---|---|---|---|---|---|
| `/login` | hr-web | – | Prove the password | sign-in | public | Masuk |
| `/login/code` | hr-web | – | Prove the second factor | sign-in | public | Lanjut, Masuk dari Awal |
| `/login/setup` | hr-web | – | Set up the second factor, then save the recovery codes | sign-in | public | Lanjut, Salin, Unduh |
| `/` | hr-web | – | Choose the start context (BR34) and go there | – | session only | – |
| `/c/$companyId` | hr-web | company | Start page of a Company | overview, without cards | session only | Buka Aplikasi Karyawan, Keluar |
| `/group` | hr-web | group: entry of the setup work, no data | Start page of the Group mode | overview, without cards | a Group role | Buka Aplikasi Karyawan, Keluar |
| `/recovery-codes` | hr-web | – | New recovery codes with a code of the authenticator (BR24) | object page, one form | session only | Buat Kode Baru, Salin, Unduh, Lanjut |
| `/no-access` | hr-web | – | An Account whose roles are all gone | sign-in | session only | Keluar |
| `/login` | employee-web | – | Prove the password | sign-in | public | Masuk |
| `/access` | employee-web | – | Set a password with an access link | sign-in | public | Simpan |
| `/` | employee-web | own rows | Start page | overview, without cards | session only | Buka Aplikasi HR, Keluar, Pasang |
| `/switch`, `/switch/send`, `/switch/receive` | both | – | The change between the apps (ADR 0023). They show a wait text or an error | sign-in | public, `send`: session only | – |

Shared by both apps: the not-found page, the error page, the strip of a new version (DS-EMP06), and `/health`. Only `employee-web` has the strip without a
network, the offline page, and the manifest.

## Elements

### HR sign-in `/login`

```wireframe
Logo
Selamat datang
Masuk ke HRIS
Email atau Nama Pengguna
Kata Sandi | (mata) @muted
Masuk @primary
Lupa kata sandi? @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Brand | `APP_NAME`, icon of the deployment | – | – | AC57 |
| Alert above the form | `reason` of the address: `ended`, `switch` | – | – | AC33 |
| Form | – | `POST /auth/hr/sign-in` with `name`, `password`, and the device token of the cookie | public | AC4, AC29, AC43 |
| Lupa kata sandi? | – | opens a text below the button. No request | – | AC56 |

The answer `next` decides the page: `code`, `setup`, or `session`. A live session opens the start page instead of this one (AC42).

### Code `/login/code`

```wireframe
Verifikasi Dua Langkah
Kata Sandi (hanya bila diminta) | (mata) @muted
Kode Verifikasi
Percayai perangkat ini selama 30 hari
Lanjut @primary
Pakai kode cadangan @muted | Masuk dari Awal @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Kata Sandi | shows when `needs_password` is true | – | – | AC13, AC50 |
| Kode Verifikasi | one field, 6 digits, numeric keyboard, accepts a paste and `one-time-code` | `POST /auth/hr/sign-in/code` with `code` | public | AC4, AC5, AC12 |
| Pakai kode cadangan | the same field takes a recovery code; the box to trust the device hides | the same | public | AC7 |
| Percayai perangkat ini | off at the start | the same, with `trust_device` and `device_label` (browser and system name) | public | AC29 |
| Masuk dari Awal | – | clears the started sign-in → `/login` | – | – |

- Without a started sign-in (10 minutes, or an own reload after its end), the page goes to `/login?reason=restart`.
- On a trusted browser that comes from the employee app, the page asks for the password alone, with "Pakai kode verifikasi" as the second way (AC32). The web
  server knows this from its own device cookie. When the API refuses the password, the page asks for password and code: the trust can be over.

### Setup `/login/setup`

```wireframe
Pasang Verifikasi Dua Langkah
1. Pasang aplikasi autentikator di HP Anda
2. Pindai kode QR ini @table
Kunci untuk diketik | Salin @muted
3. Kode Verifikasi
Lanjut @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| QR, key | `otpauth_url` as a QR drawing, `secret` in groups of four | `POST /auth/hr/sign-in/setup` once when the page opens | public | AC6 |
| Buka aplikasi autentikator | `otpauth_url` as a link; shows on a phone | – | – | AC6 |
| Kata Sandi | shows when `needs_password` is true | – | – | AC50 |
| Lanjut | – | `POST /auth/hr/sign-in/setup/confirm` | public | AC6 |

### Recovery codes, second view of `/login/setup`

```wireframe
Simpan Kode Cadangan
Sepuluh kode @table
Salin @muted | Unduh @muted
Saya sudah menyimpan kode ini
Lanjut @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Codes | `recovery_codes` of the confirm answer, kept in the page only | copy, or a text file made in the browser | – | AC6, AC46 |
| Box and Lanjut | – | → `/`. Without the tick a message shows at the box (DS-O04) | – | AC46 |

The browser asks before it closes or reloads this page while the box is not ticked. "Masuk dari Awal" also shows on the setup page: the text of a refused
code names it. A person who lost the codes anyway makes new ones at `/recovery-codes`.

### New recovery codes `/recovery-codes`

```wireframe
Sidebar @sidebar | Kode Cadangan
Kode lama tidak berlaku lagi setelah kode baru dibuat
Kode Verifikasi
Batal @muted | Buat Kode Baru @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Kode Verifikasi | a code of the authenticator only | `POST /hr/account/recovery-codes` | session only | AC58 |
| Codes, box, Lanjut | `recovery_codes`, the same view as after the setup | → `/` | – | AC46, AC58 |

Entry: the account menu. After a lost answer of the setup, the person signs in with the authenticator and opens this page. A lost answer of this page itself is
harmless: the person asks again with the next code, and the newest set counts.

### HR start pages `/c/$companyId` and `/group`

```wireframe
Sidebar: HRIS, PT Contoh Satu, Beranda, akun @sidebar | PT Contoh Satu › Beranda | Akun @muted
Selamat datang, Sari Wulandari
Belum ada menu untuk perusahaan ini
Buka Aplikasi Karyawan
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Company switcher | `companies` of `GET /hr/session`; "Grup" when `group_keys` is not empty | navigation; the choice goes into the cookie of the last Company | session only | AC16, AC47, AC48 |
| Greeting | `name` | – | session only | – |
| Buka Aplikasi Karyawan | shows when `employee_app_open` is true | `/switch` of the other app (ADR 0023) | session only | AC11, AC49 |
| Account menu | `name`, `username` (in capital letters, BR21) | Kode Cadangan → `/recovery-codes`; Keluar → `POST /auth/sign-out` | session only | AC51 |

The menu search of DS-HR comes with the first module page: a search over one entry helps nobody.

### Warning before the end (HR)

```wireframe
Anda akan keluar dalam 2 menit
Pilih Tetap Masuk agar isian Anda tidak hilang.
Keluar @muted | Tetap Masuk @primary
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Time left | `idle_ends_at`, `expires_at`, and the clock of the answer | – | session only | AC9, AC52 |
| Tetap Masuk | hidden when the fixed end comes first | `GET /hr/session` without the background mark | session only | AC52, AC53 |

### Employee sign-in `/login`

```wireframe
Logo
Selamat datang
Masuk ke HRIS Karyawan
Email atau Nama Pengguna
Kata Sandi | (mata) @muted
Masuk @primary
Lupa kata sandi? @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Form | – | `POST /auth/employee/sign-in` | public | AC1, AC8 |
| Others | as the HR sign-in | – | – | AC56, AC57 |

### Access link `/access`

```wireframe
Buat Kata Sandi
Kata Sandi Baru | (mata) @muted
(empat ruas) | Kuat
(centang) Minimal 15 karakter
(centang) Huruf besar dan huruf kecil
(centang) Angka
(centang) Simbol atau spasi
(centang) Tanpa urutan seperti 1111 atau 1234
Simpan @primary
```

```wireframe
Kata sandi disimpan
Masuk ke Aplikasi Karyawan @primary
Masuk ke Aplikasi HR
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Form | the token of the fragment, never shown | `POST /auth/links/redeem` | public | AC18, AC20, AC22, AC44 |
| Dead link | replaces the form | – | – | AC45 |
| Two buttons | – | `/login` of each app | – | AC44 |

The page reads the token once and removes the fragment from the address at once (AB14). It keeps the token in the memory of the page. Without a token it shows
the text of a dead link. Employee and HR person see the same page, because the API does not tell who the link belongs to.

### Employee start page `/`

```wireframe
HRIS Karyawan | Keluar @muted
Selamat datang, Budi Santoso
PT Contoh Satu
Buka Aplikasi HR
Pasang aplikasi ini | Pasang @muted
```

| Element | Data shown (names) | Action → endpoint | Permission | AC |
|---|---|---|---|---|
| Greeting | `name`, `company_name` of `GET /me/session`, in the band of the brand frame with "Keluar" at its top right | – | session only | – |
| Buka Aplikasi HR | shows when `hr_app_open` is true | `/switch` of the other app | session only | AC49, AC50 |
| Pasang | shows after a sign-in, until it is installed or dismissed (DS-EMP07) | the prompt of the browser, or the steps for iOS | – | AC54 |
| Keluar | – | `POST /auth/sign-out` | session only | AC51 |

The bottom bar or home menu of the employee app stays open (DS-EMP): it needs a second screen. The design of the first module proposes it.

## Copy

Shared by both apps unless a row says otherwise. Shared error texts come from `ERROR_TEXT` and `UI_TEXT` (FU11, FU12).

| Place | Text | Shows when |
|---|---|---|
| Title of both sign-in pages | "Selamat datang" · below it "Masuk ke <nama aplikasi>" with `APP_NAME` | always |
| Line below each other title in the band | the name of the app (`APP_NAME`) | always |
| Placeholder of the name | "nama@perusahaan.com" | the field is empty |
| Field labels | "Email atau Nama Pengguna", "Kata Sandi", "Kode Verifikasi" | always |
| Button in the password field | an eye icon with the name "Tampilkan kata sandi"; after a press a crossed eye with "Sembunyikan kata sandi" | always |
| Error `rate_limited` | "Terlalu banyak percobaan. Tunggu paling lama 15 menit, lalu coba lagi." | 429 of a sign-in, code, setup, access link, or new codes |
| Error `unavailable`, `no_connection`, 5xx | the shared texts of `ERROR_TEXT` | 503, no answer, defect |
| Main button | "Masuk"; while it waits "Memproses..." | always |
| Message of the name | "Isi email atau nama pengguna Anda." | empty |
| Message of the password | "Isi kata sandi Anda." | empty |
| Error `invalid_credentials`, sign-in | "Nama pengguna atau kata sandi salah. Coba lagi." Below the password; both fields get the border of an error | 401 |
| Lupa kata sandi? | "Hubungi HR perusahaan Anda. HR akan mengirim tautan lewat WhatsApp untuk membuat kata sandi baru." | the link is open |
| Alert `ended` | "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan." | after the end of a session |
| Alert `restart` | "Waktu verifikasi sudah habis. Masukkan kata sandi Anda lagi." | the started sign-in is over |
| Alert `switch` | "Aplikasi ini belum dapat dibuka dari sana. Masuk di sini untuk melanjutkan." | the change between the apps failed |
| Title of the code page | "Verifikasi Dua Langkah" | always |
| Help of the code | "Buka aplikasi autentikator di HP Anda, lalu isi 6 angka yang tampil." | code of the app |
| Help of a recovery code | "Isi salah satu kode cadangan yang Anda simpan. Setiap kode hanya berlaku satu kali." | recovery code |
| Help of the password | "Kata sandi diminta lagi karena sudah lebih dari 8 jam." | `needs_password`, and a factor exists |
| Message of the code | "Isi 6 angka dari aplikasi autentikator." · "Isi 15 huruf dan angka kode cadangan." | wrong form |
| Error `invalid_credentials`, code | "Isian tidak sesuai. Coba lagi dengan kode terbaru, atau pilih Masuk dari Awal." | 401 |
| Box | "Percayai perangkat ini selama 30 hari" · "Jangan pilih di komputer yang dipakai bersama." | code of the app |
| Second ways | "Pakai kode cadangan", "Pakai kode verifikasi", "Masuk dari Awal" | always |
| Lost phone | "HP hilang dan kode cadangan tidak ada? Hubungi HR perusahaan Anda." | code page |
| Title of the setup | "Pasang Verifikasi Dua Langkah" | always |
| Why | "Aplikasi HR menyimpan data pribadi karyawan. Karena itu setiap akun memakai kode tambahan dari HP." | setup |
| Steps | "Pasang aplikasi autentikator di HP Anda, misalnya Google Authenticator atau Microsoft Authenticator." · "Pindai kode QR ini dengan aplikasi itu." · "Isi 6 angka yang tampil di aplikasi." | setup |
| By hand | "Tidak dapat memindai? Ketik kunci ini di aplikasi autentikator." | setup |
| On a phone | "Buka Aplikasi Autentikator" | setup on a phone |
| Title of the codes | "Simpan Kode Cadangan" | after the setup |
| Text of the codes | "Pakai kode ini untuk masuk jika HP Anda hilang. Setiap kode hanya berlaku satu kali. Kode ini tidak akan tampil lagi." | after the setup |
| Buttons of the codes | "Salin", "Unduh", "Lanjut"; toast "Kode cadangan disalin" | after the setup |
| Copy of the key, copy refused | toast "Kunci disalin" · beside the button "Teks belum tersalin. Pilih teksnya, lalu salin sendiri." | setup, codes |
| File of the codes | `kode-cadangan.txt`: the name of the app, the ten codes, "Pakai kode ini untuk masuk jika HP Anda hilang. Setiap kode hanya berlaku satu kali." | "Unduh" |
| Box of the codes | "Saya sudah menyimpan kode ini" · message "Simpan kodenya, lalu centang kotak ini." | after the setup |
| Greeting | "Selamat datang, <nama>" | start pages |
| Empty start page | "Belum ada menu untuk perusahaan ini" · "Menu akan tampil di sini setelah tersedia untuk akun Anda." Group mode: "Belum ada menu untuk Grup" | HR, for a person without a menu entry; else the start page lists the entries, and `/group` shows the setup steps (`../company/ui.md`) |
| Buttons | "Buka Aplikasi Karyawan", "Buka Aplikasi HR", "Keluar" | BR35 |
| Error page, not-found page | the texts of `UI_TEXT` with "Coba Lagi" and "Ke Beranda" | a page fails, or does not exist |
| Company switcher | label "Perusahaan"; search "Cari perusahaan"; no match "Perusahaan tidak ditemukan"; the entry of the Group mode "Grup"; an unknown Company in the address "Pilih Perusahaan" | more than one entry |
| Menu button and menu below `lg` | `aria-label` "Buka menu"; title of the panel "Menu" (`sr-only`) | below `lg` |
| Button for the width of the sidebar | `aria-label` "Ciutkan menu", "Lebarkan menu"; also Ctrl+B and Cmd+B | from `lg` |
| Badge of the environment | the value of `APP_ENV` | another value than `production` |
| Close button of the menu on a phone | `aria-label` "Tutup" | below `lg` |
| Without a role | "Akun Anda belum memiliki akses ke Aplikasi HR" · "Hubungi HR perusahaan Anda jika membutuhkannya." [Keluar] | `/no-access` |
| Warning, idle | "Anda akan keluar dalam <n menit>" · "Pilih Tetap Masuk agar isian Anda tidak hilang." [Keluar] [Tetap Masuk] | 2 minutes before the idle end |
| Warning, fixed end | "Anda akan keluar dalam <n menit>" · "Batas waktu masuk 12 jam hampir habis. Simpan pekerjaan Anda, lalu masuk lagi." [Keluar] [Tutup] | 2 minutes before the fixed end |
| Title of the access link | "Buat Kata Sandi" | always |
| Meter of a new password | "Lemah", "Cukup", "Kuat", "Sangat kuat"; a screen reader hears "Kekuatan: " before it | the field holds a text |
| Rules of a new password | "Minimal 15 karakter (8 dengan kode verifikasi)" · "Huruf besar dan huruf kecil" · "Angka" · "Simbol atau spasi" · "Tanpa urutan seperti 1111 atau 1234" | always, below the field |
| Hint of a new password | "Gabungan beberapa kata lebih mudah diingat. Jangan pakai nama Anda." | always |
| Refused password | the text of the API at the field | 422 |
| Lost answer of the access link | "Koneksi terputus sebelum kata sandi terkonfirmasi. Coba masuk dengan kata sandi baru Anda. Jika belum bisa, buka lagi tautan dari WhatsApp." [Masuk ke Aplikasi Karyawan] [Masuk ke Aplikasi HR] | no answer to the save |
| Dead link after a lost answer | "Kata sandi baru Anda mungkin sudah tersimpan. Coba masuk lebih dahulu. Jika belum bisa, minta tautan baru ke HR perusahaan Anda." with the same two buttons | 404 after a lost answer on this page |
| Lost answer of the setup | "Koneksi terputus sebelum pemasangan terkonfirmasi. Masuk lagi dengan kata sandi Anda. Jika aplikasi meminta kode verifikasi, pemasangan sudah berhasil. Buat kode cadangan dari menu akun." [Masuk dari Awal] | no answer to the first code |
| New codes | title "Kode Cadangan" · "Buat sepuluh kode baru jika kode lama hilang atau hampir habis. Kode lama tidak berlaku lagi." [Batal] [Buat Kode Baru] | `/recovery-codes` |
| Error `code.invalid`, new codes | "Kode tidak sesuai atau sudah dipakai. Tunggu kode berikutnya di aplikasi autentikator, lalu coba lagi." | 422 |
| Dead link | "Tautan ini tidak dapat dipakai lagi" · "Tautan mungkin sudah dipakai atau lewat waktunya. Minta tautan baru ke HR perusahaan Anda." | 404, or no token |
| After the save | "Kata sandi disimpan" · "Pilih aplikasi yang ingin Anda buka, lalu masuk dengan kata sandi baru." [Masuk ke Aplikasi Karyawan] [Masuk ke Aplikasi HR] · "Aplikasi HR hanya untuk staf HR." | 204 |
| Change between the apps | "Membuka aplikasi..." | `/switch*` |
| Install | "Pasang aplikasi ini agar lebih cepat dibuka dari layar utama." [Pasang] [Nanti] · iOS: "Pilih Bagikan, lalu Tambah ke Layar Utama." | employee start page |
| No network | "Tidak ada koneksi. Anda belum dapat mengirim data." · offline page: "Tidak ada koneksi" · "Periksa jaringan Anda, lalu coba lagi." [Coba Lagi] | employee-web |

New terms for `docs/product-context.md`: Sign-in name (Nama Pengguna), Authenticator app (Aplikasi Autentikator), Verification code (Kode Verifikasi), Recovery
code (Kode Cadangan), Trusted device (Perangkat Tepercaya). "WhatsApp" and "QR" join the accepted loan words of `ux-writing.md`.

## Icons (DS-N06)

One action has one icon in both apps. The names are those of Lucide.

| Where | Icon |
|---|---|
| Field: name, password, code | `User`, `Lock`, `ShieldCheck` |
| Show and hide the password | `Eye`, `EyeOff` |
| Masuk, Lanjut, Simpan | `ArrowRight` after the text for the first two, `Save` |
| Lost phone | `CircleHelp`. "Lupa kata sandi?" is a quiet text button without an icon |
| Pakai kode cadangan, Kode Cadangan, Buat Kode Baru | `KeyRound` |
| Pakai kode verifikasi | `ShieldCheck` |
| Masuk dari Awal, Coba Lagi, Muat Ulang | `RotateCcw` |
| Salin, Unduh, Pasang | `Copy`, `Download`, `Smartphone` |
| Buka Aplikasi Karyawan, Buka Aplikasi Autentikator | `Smartphone` |
| Buka Aplikasi HR, a Company | `Building2` |
| Grup | `Layers` |
| Beranda, Ke Beranda | `House` |
| Keluar | `LogOut` |
| Alert: error, information, success, no network | `CircleAlert`, `Info`, `CircleCheck`, `WifiOff` |
| Title in the shell of `hr-web`: recovery codes, not found, no permission, error | `KeyRound`, `SearchX`, `ShieldX`, `CircleAlert`. The brand frame shows the logo in this place |
| Warning before the end | `Clock` |
| Empty start page | `LayoutGrid` |

## Permission matrix

No action of these screens needs a key. Each one is public or reaches the own Account.

| Action | Account without a role | Role in a Company | Group role | System role |
|---|---|---|---|---|
| sign in to `hr-web` | deny | allow | allow | allow |
| open `/c/$companyId` | deny | allow, own Companies | deny | allow, each active Company |
| open `/group` | deny | deny | allow | allow |

`employee-web`: own rows only.

## Forms

| Form | Fields (names from the DTO) | Server errors mapped (FF06) |
|---|---|---|
| sign-in, each app | `name`, `password` | 401 and 429 → form message; the password field empties after a 401 |
| code | `code`, `password`, `trust_device` | 401 and 429 → form message |
| setup | `code`, `password` | the same |
| access link | `password` | 422 → `password`; 404 → the text of a dead link, or of a dead link after a lost answer |
| new recovery codes | `code` | 422 → `code`; 429 → form message |

- No form has an `Idempotency-Key` (README → SOP decisions, S11). A lost answer of the setup or of the access link is uncertain: the copy table has a
  text for each. Neither page repeats the request by itself.
- `autoComplete`: `username`, `current-password`, `new-password`, `one-time-code` (FF09).

## Cookies of the web servers

Each one is `__Host-`, HttpOnly, Secure, SameSite=Lax. No server function returns a value of them (FS02, AB18).

| Cookie | App | Holds | Ends |
|---|---|---|---|
| `__Host-hris-hr-session` | hr-web | session token | at `expires_at` |
| `__Host-hris-employee-session` | employee-web | session token | at `idle_ends_at`; each session answer renews it |
| `__Host-hris-hr-challenge` | hr-web | challenge, `next`, `needs_password` | after 10 minutes, or with the sign-in |
| `__Host-hris-hr-device` | hr-web | device token | after 30 days; a sign-out keeps it (BR36) |
| `__Host-hris-hr-company` | hr-web | id of the last Company, or `group` | after 180 days. The server uses it only when `companies` holds it (AC48) |
| `__Host-hris-hr-sidebar` | hr-web | whether the sidebar is narrow | after 180 days |
| `__Host-hris-hr-switch`, `__Host-hris-employee-switch` | each | the random state of ADR 0023 | after 2 minutes, or with its use |

## States

- Every page of both apps sends `frame-ancestors 'none'` in its CSP, so no other site can show a sign-in page inside its own (FS08, AB19). A test reads the header on
  each public page.
- Before the scripts of the page run, each form posts nothing into the address: `method="post"`, and the button waits for the scripts.
- A second submit is impossible while the first one waits (`isPending`). A repeated code is refused by the API (AC5).
- A sign-in, a sign-out, and a change between the apps clear the query cache and tell the other tabs, which load again (FD10, AB16).
- **End of a session (BR25).** Three signs lead to one path: a 401 of any read, a check when a tab becomes visible or comes back from the history, and the time of
  the warning. The path clears the cache and opens `/login?reason=ended&redirect=<page>` with a full load. The sign-in page itself never redirects for a dead
  cookie: it removes the cookie and stays (AC35).
- `employee-web` without a network: the strip shows, and the button of each form stays usable and answers with the text of `no_connection`.
