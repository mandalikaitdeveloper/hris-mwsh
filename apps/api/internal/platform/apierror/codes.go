package apierror

import "github.com/danielgtaylor/huma/v2"

// Code is the stable value that a client switches on. The contract lists every code as an enum, so the text map of the
// web apps fails its type check when a code is new (H05, FU12).
type Code string

const (
	CodeBadRequest            Code = "bad_request"
	CodeConflict              Code = "conflict"
	CodeIdempotencyInProgress Code = "idempotency_in_progress"
	CodeIdempotencyKeyReused  Code = "idempotency_key_reused"
	CodeInternal              Code = "internal"
	CodeInvalidCredentials    Code = "invalid_credentials" //nolint:gosec // the name of an error, not a secret
	CodeInvalidState          Code = "invalid_state"
	CodeMethodNotAllowed      Code = "method_not_allowed"
	CodeNotFound              Code = "not_found"
	CodePayloadTooLarge       Code = "payload_too_large"
	CodePermissionDenied      Code = "permission_denied"
	CodeRateLimited           Code = "rate_limited"
	CodeStaleVersion          Code = "stale_version"
	CodeTimeout               Code = "timeout"
	CodeUnauthenticated       Code = "unauthenticated"
	CodeUnavailable           Code = "unavailable"
	CodeValidationFailed      Code = "validation_failed"
)

// codes is the enum of the contract. A code of a module belongs here too: a client knows no modules.
var codes = []any{
	CodeBadRequest,
	CodeConflict,
	CodeIdempotencyInProgress,
	CodeIdempotencyKeyReused,
	CodeInternal,
	CodeInvalidCredentials,
	CodeInvalidState,
	CodeMethodNotAllowed,
	CodeNotFound,
	CodePayloadTooLarge,
	CodePermissionDenied,
	CodeRateLimited,
	CodeStaleVersion,
	CodeTimeout,
	CodeUnauthenticated,
	CodeUnavailable,
	CodeValidationFailed,
}

// Schema documents the type as an enum.
func (Code) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: codes, Description: "Stable value for the client"}
}
