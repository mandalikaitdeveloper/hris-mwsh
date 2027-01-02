# Import: hr-web

A wizard on its own route: `/c/$companyId/<feature>/import` or `/group/<feature>/import`. The import id is in the URL, and the step
comes from the stored status. So a reload, a second tab, or a colleague continues at the right step. Built example: `apps/hr-web/src/features/location/import/`.

## Steps

1. **Unggah.** "Unduh Template" first, then the drop zone. A table from `GET <base>/imports/columns` shows each column: name,
   required, example, help. Say the limits.
2. **Periksa.** Counts first, then the warnings, then the wrong rows. The choice "Lewati data yang sudah ada" or "Perbarui data
   yang sudah ada" shows how many rows it touches. The button names the number: "Impor 97 Baris".
   It is disabled while one row is wrong, and an alert above the table says how many rows to correct. It hides when nothing changes.
   Group: the counts per Company, and a confirmation with the names of the Companies (DS-HR05).
3. **Proses.** Progress from the counters. The user may leave the page; say so.
4. **Hasil.** Added, updated, unchanged, skipped. A failed run names its wrong rows. "Unduh untuk Diperbaiki" stands here then, and in "Periksa" while a row is wrong. That file has all rows, with the same columns plus
   `alasan`. It can be fixed and uploaded again: the parser ignores `alasan`.

"Periksa" is the read-only summary of DS-F05, so the user confirms there.

## Data

- Upload: a POST server function with `FormData` (`file-upload`). It returns the import id, and the page navigates to it.
- Status query: `refetchInterval` returns `2_000` for `pending` and `running`, and `false` for each other status and after an
  error 401, 403, or 404. It lives in `<feature>.queries.ts`.
- Derive the step from the status during render. Do not copy it into state in an effect (FT05).
- When the status becomes `done` or `failed`, invalidate the keys of the module once, here and in the other tabs (FD10). A
  failed run can have written chunks, so it needs this too.
- "Proses" sends one start: the button is disabled while it runs, and a repeated start is 409 on the server.
- The correction file and the template are downloads through a server function that returns a `Response` (`export-csv`).
- The list page shows a running import, so a colleague sees why a second one is refused.

## States

| State | Screen |
|---|---|
| No file | drop zone, "Unggah" disabled |
| Uploading | "Memeriksa berkas...", disabled |
| File refused | the reason and the fix above the button; the file stays chosen |
| Another import runs | who may see it, its progress, no upload |
| Status cannot be read | "Status tidak dapat dimuat" and "Coba Lagi"; never "gagal" |
| Import removed after its time | "Impor ini sudah dihapus." and "Mulai Impor Baru" |

## Tests

- [ ] A reload in each step.
- [ ] A double click on "Proses" sends one start.
- [ ] Polling stops at a final status and after 403.
- [ ] The keys are invalidated after `done` and after `failed`.
- [ ] Without the key, the entry is hidden and the URL shows the no-permission page.
