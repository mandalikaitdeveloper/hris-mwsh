# File upload: API

The Huma behavior was checked on 2026-12-30 with Go 1.27 and Huma 2.41. The snippets are parts of a module, not a
full file. The built
example of a multipart upload is `import_handlers.go` of the module `location`. The built example of a direct transfer is `apps/api/internal/platform/filestore/` with `service_logo.go` and `logo_image.go` of the module `company`.

## Multipart operation

```go
const maxFile = 5 << 20

type importInput struct {
	RawBody huma.MultipartFormFiles[struct {
		File huma.FormFile `form:"file" contentType:"application/octet-stream" required:"true" doc:"The CSV file"`
	}]
}

type importOutput struct{ Body struct{ Size int } }

// In routes.go. The group r.HR adds the prefix /hr.
	huma.Register(r.HR, huma.Operation{
		OperationID:  "create-employee-import",
		Method:       http.MethodPost,
		Path:         "/employees/imports",
		MaxBodyBytes: maxFile + 64<<10, // the file and the multipart frame
		Extensions:   map[string]any{"x-permission": permission.EmployeeImport},
	}, h.importFile)

// In handlers_hr.go.
func (h *handlers) importFile(ctx context.Context, in *importInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.EmployeeImport); err != nil {
		return nil, err
	}
	file := in.RawBody.Data().File
	data, err := io.ReadAll(io.LimitReader(file, maxFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxFile {
		return nil, huma.NewError(http.StatusRequestEntityTooLarge, "too large")
	}
	out := &importOutput{}
	out.Body.Size = len(data)
	return out, nil
}
```

Facts of Huma 2.41 that decide this shape:

- The default body limit is 1 MiB and the default read timeout is 5 seconds. Set `MaxBodyBytes`, and set `BodyReadTimeout` for a
  phone with a slow network.
- Huma compares `contentType` with the type that the client declares. Browsers declare a CSV in different ways, and a client can
  lie. So accept `application/octet-stream`, which passes each type, and check the bytes yourself.
- Huma writes a part above its memory limit to a temporary file. A middleware copies the request, so nobody removes that file. `internal/app`
  sets `humago.MultipartMaxMemory` to `httpserver.MaxBodyBytes`, so no part reaches the disk (lesson L012). Keep that line.
- In the example, `huma.NewError` stands for the error mapping of the module (`toAPIError`).

## Kind and photo

```go
// Package filecheck decides what an uploaded file is, from its bytes.
package filecheck

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register the decoder
	"net/http"
)

// ErrUnsupported means that the bytes are not an allowed kind of file.
var ErrUnsupported = errors.New("filecheck: unsupported file")

const maxPixels = 40_000_000

// Kind returns the content type from the first bytes. The name and the client type are never used.
func Kind(data []byte, allowed ...string) (string, error) {
	kind := http.DetectContentType(data)
	for _, a := range allowed {
		if kind == a {
			return kind, nil
		}
	}
	return "", ErrUnsupported
}

// CleanPhoto decodes an image and encodes it again. The result holds no metadata, so no place and no device.
func CleanPhoto(data []byte) ([]byte, error) {
	if _, err := Kind(data, "image/jpeg", "image/png"); err != nil {
		return nil, err
	}
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > maxPixels/size.Height {
		return nil, ErrUnsupported // checked before the full decode: a small file can hold a huge image
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("filecheck: encode: %w", err)
	}
	return out.Bytes(), nil
}
```

- `http.DetectContentType` knows JPEG, PNG, WebP, GIF, and PDF. It calls a CSV `text/plain`, so a CSV needs its own check
  (`../../import-pipeline/references/csv.md`).
- **A pixel limit does not bound the time.** A progressive JPEG can hold thousands of almost empty scans: 84 KB took 37 s to decode (measured 2026-12-31). Before the
  decode, walk the markers and refuse a file with more than 30 scans. Give the decoder a reader that ends with `ctx`. `CleanPhoto` above shows neither.
- The decode of a big photo takes memory: 40 million pixels need about 160 MB. Limit how many run at once, or move the work
  to the worker (C01, S22). Lower the pixel limit when the use allows it.
- `CleanPhoto` drops the EXIF data with the place and the device. It also drops the rotation, so a phone photo can turn. Read
  the orientation before the encode, or let the client draw the photo upright first.
- A PDF cannot be cleaned this way. Serve it as a download, never inline.

## Order of the steps

1. Session, Company, key, and owner record (S01, S05, S09). For `/me/*`: the own record.
2. Size, count of files, and kind.
3. Clean the image.
4. Put the object under a random key: `<company_id>/<uuid v7>`. Never the original name.
5. One transaction in `db.InCompany`: lock the owner record, check state and count again, insert the row, audit.
6. When the transaction fails, delete the object. A job also removes objects without a row, because a process can stop between
   the steps.

No storage call runs inside a transaction: it would hold a connection during a network wait.

## Table

`id`, `company_id`, the owner id with a composite foreign key, `object_key` (unique), `original_name`, `content_type`,
`size_bytes`, `created_by`, `created_at`. The delete strategy follows D11. A replace writes the new row and removes the old object
in a job with `InsertTx` (J02).

## Download

- Check the owner record first, then sign a URL that lives a few minutes.
- `Content-Disposition: attachment` with `filename*=UTF-8''<encoded name>`. The stored type is the checked one, never the type of
  the client. Add `nosniff`.
- A signed URL opens for each person who has it. It never goes into a log, a mail, or an audit row.
- Opening a file with specific personal data can need an audit entry (`docs/conventions/privacy.md`).

## Storage port

The provider is an open decision. Put it behind one small interface in `internal/platform/filestore`: `Put`, `Delete`, `SignGet`. It is
an external system, so an interface with a fake is allowed (A07). Each call has a timeout (C04).
