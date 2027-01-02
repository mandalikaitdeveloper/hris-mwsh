// Package apierror holds the one error body of the API and the only code that renders an error.
package apierror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorBody is the body of every error answer.
type ErrorBody struct {
	Code      Code     `json:"code"`
	Message   string   `json:"message" doc:"Text that is safe to show to the user"`
	Details   []Detail `json:"details,omitempty" doc:"One entry per wrong field"`
	RequestID string   `json:"request_id" doc:"Joins the answer with the log"`

	status int
}

// Detail names one wrong field. It never holds the submitted value.
type Detail struct {
	Path    string `json:"path" doc:"Field path, for example name or query.limit"`
	Code    string `json:"code" enum:"required,unknown_field,invalid,taken,too_short,too_long,missing_kind,too_simple,has_name,too_common,file_type,file_broken,column_missing,column_foreign,column_repeated,too_many_rows,no_rows"`
	Message string `json:"message"`
}

func (e *ErrorBody) Error() string  { return string(e.Code) + ": " + e.Message }
func (e *ErrorBody) GetStatus() int { return e.status }

// New makes an error with a stable code. A new code is a contract change (H06).
func New(status int, code Code, message string, details ...Detail) *ErrorBody {
	return &ErrorBody{Code: code, Message: message, Details: details, status: status}
}

func Unauthenticated() *ErrorBody {
	return New(http.StatusUnauthorized, CodeUnauthenticated, "Masuk lagi untuk melanjutkan.")
}

func PermissionDenied() *ErrorBody {
	return New(http.StatusForbidden, CodePermissionDenied, "Anda tidak memiliki izin untuk tindakan ini.")
}

func NotFound(message string) *ErrorBody {
	return New(http.StatusNotFound, CodeNotFound, message)
}

func InvalidState(message string) *ErrorBody {
	return New(http.StatusConflict, CodeInvalidState, message)
}

func StaleVersion() *ErrorBody {
	return New(http.StatusConflict, CodeStaleVersion, "Data ini sudah berubah. Muat ulang untuk melihat data terbaru.")
}

// Conflict reports a value that another record already uses.
func Conflict(path, message string) *ErrorBody {
	return New(http.StatusConflict, CodeConflict, message, Detail{Path: path, Code: "taken", Message: message})
}

func ValidationFailed(details ...Detail) *ErrorBody {
	return New(http.StatusUnprocessableEntity, CodeValidationFailed, "Periksa kembali isian Anda.", details...)
}

func RateLimited() *ErrorBody {
	return New(http.StatusTooManyRequests, CodeRateLimited, "Terlalu banyak percobaan. Tunggu beberapa saat, lalu coba lagi.")
}

// Overloaded says that nothing happened, so the client may try again later.
func Overloaded() *ErrorBody {
	return New(http.StatusServiceUnavailable, CodeUnavailable, "Sistem sedang sibuk. Coba lagi sebentar lagi.")
}

func Timeout() *ErrorBody {
	return New(http.StatusGatewayTimeout, CodeTimeout, "Permintaan terlalu lama. Hasilnya belum pasti.")
}

// From maps the technical errors that every module shares. It returns any other error unchanged:
// Huma then answers 500, and the boundary logs the cause once.
func From(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout()
	}
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return err
	}
	switch pgErr.Code {
	case "57014", "55P03": // statement_timeout cancelled the query; lock_timeout
		return Timeout()
	case "22021": // a text holds a zero byte, which JSON allows and PostgreSQL does not. It does not name the field.
		return ValidationFailed()
	}
	return err
}

type requestIDKey struct{}

// WithRequestID stores the id that every error body and log line carries.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the id of the running request, or "" in a job.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// AddRequestID is a Huma transformer. An error that a handler returns has no request, so the id is added here.
func AddRequestID(ctx huma.Context, _ string, v any) (any, error) {
	body, ok := v.(*ErrorBody)
	if !ok {
		return v, nil
	}
	withID := *body
	withID.RequestID = RequestID(ctx.Context())
	return &withID, nil
}

// Install replaces the error model of Huma. Call it before the first operation is registered:
// Huma computes the validation messages and the error schema at registration.
var Install = sync.OnceFunc(func() {
	huma.NewError = func(status int, _ string, errs ...error) huma.StatusError {
		return fromHuma(status, errs)
	}
	huma.NewErrorWithContext = func(ctx huma.Context, status int, _ string, errs ...error) huma.StatusError {
		body := fromHuma(status, errs)
		if body.status >= http.StatusInternalServerError {
			slog.ErrorContext(ctx.Context(), "request failed",
				"request_id", RequestID(ctx.Context()),
				"operation", ctx.Operation().OperationID,
				"error", fmt.Sprint(errors.Join(errs...)))
		}
		return body
	}
	validation.MsgUnexpectedProperty = "kolom tidak dikenal"
	validation.MsgExpectedRequiredProperty = "%s" + requiredSuffix
	validation.MsgExpectedMinLength = "minimal %d karakter"
	validation.MsgExpectedMaxLength = "maksimal %d karakter"
	validation.MsgExpectedMinimumNumber = "minimal %v"
	validation.MsgExpectedMaximumNumber = "maksimal %v"
	validation.MsgExpectedMinItems = "minimal %d pilihan"
	validation.MsgExpectedMaxItems = "maksimal %d pilihan"
	validation.MsgExpectedBePattern = "harus berupa %s"
	validation.MsgExpectedOneOf = "harus salah satu dari \"%s\""
	validation.MsgExpectedRFC3339Date = "tanggal tidak valid"
	validation.MsgExpectedRFC4122UUID = "id tidak valid"
	validation.MsgExpectedString = "harus berupa teks"
	validation.MsgExpectedBoolean = "harus berupa ya atau tidak"
	validation.MsgExpectedNumber = "harus berupa angka"
	validation.MsgExpectedInteger = "harus berupa angka bulat"
	validation.MsgExpectedArray = "harus berupa daftar"
	validation.MsgExpectedObject = "harus berupa isian"
})

// fromHuma turns an error that Huma made before or around the handler into the error body.
func fromHuma(status int, errs []error) *ErrorBody {
	// A resolver can return its own error body, for example 409. The last one wins, as in Huma.
	details := make([]Detail, 0, len(errs))
	for _, err := range errs {
		if body, ok := errors.AsType[*ErrorBody](err); ok && body.status != http.StatusUnprocessableEntity {
			return body
		}
		if detail, ok := errors.AsType[*huma.ErrorDetail](err); ok {
			details = append(details, toDetail(detail))
		}
	}
	switch status {
	case http.StatusUnprocessableEntity:
		return ValidationFailed(details...)
	case http.StatusUnauthorized:
		return Unauthenticated()
	case http.StatusForbidden:
		return PermissionDenied()
	case http.StatusNotFound:
		return NotFound("Halaman tidak ditemukan.")
	case http.StatusRequestEntityTooLarge:
		return New(status, CodePayloadTooLarge, "Data yang dikirim terlalu besar.")
	}
	if status >= http.StatusInternalServerError {
		return New(status, CodeInternal, "Terjadi kendala di sistem.")
	}
	// The text of a JSON error can quote the body, so the answer holds a fixed message (S03).
	return New(status, CodeBadRequest, "Permintaan tidak dapat dibaca.")
}

func toDetail(d *huma.ErrorDetail) Detail {
	path := strings.TrimPrefix(strings.TrimPrefix(d.Location, "body"), ".")
	// Huma reports a missing field on its parent and names the field in the text only.
	if field, ok := strings.CutSuffix(d.Message, requiredSuffix); ok {
		if path != "" && field != "" {
			path += "."
		}
		return Detail{Path: path + field, Code: "required", Message: "wajib diisi"}
	}
	code := "invalid"
	switch {
	case d.Message == validation.MsgUnexpectedProperty:
		code = "unknown_field"
	case strings.HasPrefix(d.Message, "required "): // a missing path, query, or header value
		return Detail{Path: path, Code: "required", Message: "wajib diisi"}
	}
	return Detail{Path: path, Code: code, Message: d.Message}
}

const requiredSuffix = " wajib diisi"

// Required is the detail of a field that is empty after a Resolve cleaned it.
func Required(path string) error {
	return &huma.ErrorDetail{Location: path, Message: requiredSuffix}
}
