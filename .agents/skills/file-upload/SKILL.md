---
name: file-upload
description: 'Upload, show, and delete files end to end, API and web apps: body limit, content check, photo without metadata, private storage, signed URL, drop zone, phone camera. Use for a photo, logo, document, or attachment: "upload dokumen", "foto karyawan", "file terlalu besar".'
---

# File and Document Upload

Files live in private storage. The database holds the metadata and a random key. The browser reads a file through a short-lived
signed URL. Rules: S05, S06, S09, S11, S19, S22, C01, C04, D11, DS-N03.

**State on 2027-01-02:** the logo of a Company (ADR 0024) and the CSV upload of the Locations are built. **Open decision:** any use of photo or biometrics
in `employee-web` (`AGENTS.md` → Open decisions). Ask the user before a design depends on it. Do not store files on the local disk of
a server or in a public bucket as a way around it.

A CSV import uses this skill for the multipart part only. Its rows and its file belong to `import-pipeline`.

| Reference | Read when |
|---|---|
| `references/backend.md` | You add an upload, a download, or a delete operation |

## Before the design

A file about an employee is personal data. The module README answers in its `Personal data` table (`docs/conventions/privacy.md`): why the
file is needed, who opens it, how long it is kept, and who decided it. An identity card or a health document is stored only
when its number or its result is not enough.

## Contract

- One place for the limits: maximum bytes, allowed kinds, maximum number. The API answers them, or the DTO docs hold them. Do
  not invent a second number in a web app.
- Answer: id, original name, kind, size, created time. Never the storage key (H04).
- Errors: 413 too large; 422 `validation_failed` for a wrong kind; 404 for another Company or a colleague; 409 `invalid_state` when the
  owner record is closed or full.
- `Idempotency-Key` when a repeated upload must not create a second record (S11).

## API

Rights and owner → size → kind from the bytes → clean the image → store → one transaction → on an error delete the object. Code and
reasons: `references/backend.md`.

| Point | Rule |
|---|---|
| Kind | from the first bytes, never from the name or the client type |
| Image | decode with a pixel limit and encode again, so place and device data are gone |
| SVG, HTML, office files with macros | refused |
| Key | random, below the Company id |
| Download | check the owner first, then a signed URL of a few minutes, as an attachment |

## Web apps

- **Photo, logo, and document (ADR 0024):** the browser sends the file straight to the storage. Three calls: start, `PUT` to the signed address, completion. Working code:
  `apps/hr-web/src/features/company/logo-transfer.ts` and `company.logo.ts`. The policy names the bucket in `connect-src` and `img-src`.
- **A file that the API must read row by row, such as a CSV:** the upload is a POST server function with `FormData`. The validator checks `instanceof FormData`, then the parts with
  `z.file().max(...)`. This is for the user; the API decides.
- The web server holds the whole file in memory during this call. Keep the limit small, set the same limit at the proxy, and use a
  server route that streams the body when a module needs large files.
- Send `FormData` with `openapi-fetch` through `bodySerializer: () => form`. It then leaves the content type to `fetch`.
- A drop zone and a button "Pilih Berkas" open a hidden input (DS-N03). Keyboard and screen reader use the button.
- States: empty, chosen, refused, uploading (button disabled), done, failed. A failed upload keeps the file; a retry sends the same
  `Idempotency-Key` (FS10).
- Open a download in the click. Accept only an `https:` URL (`http:` in local development) (FS03).
- The CSP allows the storage origin in `img-src` only when an image shows inline. An image has a text alternative; for a person it
  is the name.

`employee-web`:

- `accept="image/*"` with `capture` opens the camera on a phone. The user can still choose an old file or change the result, so a photo is
  a claim, never a proof (ADR 0005).
- A phone photo has many megabytes. Make it smaller before the upload, for the network of the user. The server checks and cleans it
  anyway.
- iPhones can give HEIC. Test the real devices, and convert to JPEG in the client or refuse with a clear text.
- The service worker never stores a file or a signed URL.

## Tests

- [ ] HTML bytes with a `.png` name: 422 and no object. Over the limit: 413. A huge pixel size: 422.
- [ ] A photo with GPS data: the stored object has none.
- [ ] A failed transaction after the store: the object is deleted.
- [ ] Another Company, and in `/me/*` a colleague: 404 for read, replace, and delete.
- [ ] The key never holds the original name. No answer holds the key.
- [ ] Web app: wrong kind, too large, retry with the same key, keyboard only, slow network on a phone.
