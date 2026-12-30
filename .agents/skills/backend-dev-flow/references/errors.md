# Errors and Validation

Rules: E01–E05, H02, H05. Code of the platform: `platform-request.md` → `apierror`. Example of a module:
`../../backend-module/templates/02-errors-dto.md`.

## The path of an error

```
repository  pgx.ErrNoRows, a named constraint  → ErrNotFound, ErrCodeTaken   (E03)
            anything else                       → fmt.Errorf("get division: %w", err)
service     returns it unchanged; adds its own business errors
handler     return nil, toAPIError(err)
toAPIError  business error                      → apierror.NotFound, Conflict, InvalidState, StaleVersion, New
            the rest                            → apierror.From: deadline or cancelled statement → 504
Huma        no status in the error              → 500 `internal`, cause logged with the request id
```

## Choose the answer

| The user must | Use | Status |
|---|---|---|
| fix a field | `apierror.ValidationFailed(Detail{Path, Code, Message})` | 422 |
| choose another value, because it is taken | `apierror.Conflict(path, text)` | 409 `conflict` |
| reload, because the record changed | `apierror.StaleVersion()` | 409 `stale_version` |
| know that the step is not possible now | `apierror.InvalidState(text)` | 409 `invalid_state` |
| know that the record is gone or not theirs | `apierror.NotFound(text)` | 404 |
| handle a case that no code above describes | `apierror.New(status, apierror.CodeOwn, text)`, the constant in `codes.go`, and a row in the module `api.md` | own |

- `Path` is the JSON path of the form field, so the web app puts the text under the right input (FF06).
- A text is Indonesian, short, and says what to do. It names no table, no id, and no value of another person.
- 404 for a foreign record and for a missing record are the same text.
- An error of another module gets a text from the view of this form: "Divisi yang dipilih tidak ditemukan."

## Validation texts

Huma's texts are variables of its package `validation`. `apierror.Install` sets Indonesian ones. When a new tag shows an English text,
add its variable there. `patternDescription` completes "harus berupa …".

A missing field is reported by Huma on its parent, with the name in the text. `toDetail` moves the name into `path`. After a trim in
`Resolve`, use `apierror.Required(path.With("name"))`.
