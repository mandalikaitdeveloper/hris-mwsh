# 0024 File storage

Status: Accepted 2026-12-31 (owner, start bundle). Not built yet. The provider and the direct transfer are the owner's decision. The rest is the technical proposal below.

## Context

A Company has a logo. Photos and documents of employees come later. Files stay out of PostgreSQL and off the disk of a server.

## Decision

The owner decided: S3 storage at IDCloudHost with an own bucket and own keys, signed addresses, and a transfer straight from the
browser.

Technical part:

- The bucket is private. Its CORS rule allows `PUT` and `GET` from the origins of the web apps only.
- A transfer has three steps: the API signs, the browser sends, the API completes.
  1. The API checks the right, then stores a row in `file_uploads` and signs a `PUT` to a temporary key. The signature covers the size and the
     content type. It lives 5 minutes.
  2. The browser sends the bytes to the storage. The API is not in this path.
  3. The completion reads the object with a size limit, checks its bytes, rewrites an image, and stores the result under a new
     key. Only the result is ever shown.
- `PUT`, not a signed `POST`: not every S3 provider offers `POST` with a size range. The completion checks the size again.
- A read uses a signed `GET`. Its start time is rounded to 15 minutes and it lives 30 minutes, so the browser can reuse an image.
- The client library is `aws-sdk-go-v2`, behind `internal/platform/filestore` with a real and a fake variant (A07). Its port has five calls: `SignPut`, `Get` with a size limit, `Put`,
  `Delete`, and `SignGet`. The fake keeps objects in memory and refuses another size or type than the signed one.
- No storage call runs inside a transaction (D03). A job deletes the temporary, the replaced, and the abandoned objects.
- Production, development, and tests never share a bucket. Local development uses MinIO on `127.0.0.1` (owner, 2026-12-31). Unit tests use the fake.

## Consequences

- The Content Security Policy of `hr-web` allows the storage origin in `connect-src` and `img-src`.
- The first task is a probe against MinIO: a signed `PUT`, a wrong size, a wrong type, CORS, and a signed `GET`. When the
  provider does not enforce the signed size, the completion is the only size check, and this ADR says so. The same probe
  runs against IDCloudHost before the first deploy: MinIO proves our code, not the provider. MinIO sets CORS for the whole server, not per bucket.
- A new kind of file needs its own purpose, limit, and check. A PDF cannot be rewritten; its design decides that.
- A signed address opens for each person who has it. It never goes into a log or an audit row.

- The community edition of MinIO is archived and gets no security updates, and Homebrew disables its formula on 2027-02-17. So it listens on
  `127.0.0.1` only and never runs on a server.

## Revisit when

- Files grow above 100 MB, or a provider change is needed. Only the endpoint and the keys change then.
