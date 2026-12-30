package auth

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
)

// Register adds the operations of the module. The route group of each one checks the session and its audience.
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"auth"}

	// Public: the person has no session yet. The limits of BR18 stand against guessing.
	huma.Register(r.Public, huma.Operation{
		OperationID: "sign-in-employee", Method: http.MethodPost, Path: "/auth/employee/sign-in", Tags: tags,
		Summary:    "Sign in to the employee app with a password",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.signInEmployee)

	// Public: a person whose session is over must still get 204, so the token is read and not demanded. There is no
	// rate limit: a sign-out must work when Redis is down, a token of 256 random bits cannot be guessed, and a call
	// costs one indexed read and at most one write.
	huma.Register(r.Public, huma.Operation{
		OperationID: "sign-out", Method: http.MethodPost, Path: "/auth/sign-out", Tags: tags,
		Summary:    "End the session of the token. A token that opens nothing is fine",
		Extensions: map[string]any{"x-permission": "public"},
		Security:   []map[string][]string{{"bearer": {}}, {}},
		Errors:     []int{504},
	}, h.signOut)

	registerHRSignIn(r, h, tags)

	huma.Register(r.Account, huma.Operation{
		OperationID: "get-my-hr-session", Method: http.MethodGet, Path: "/session", Tags: tags,
		Summary: "Get the own session in the HR app",
		Errors:  []int{401, 404, 422, 504},
	}, h.hrSession)

	huma.Register(r.Me, huma.Operation{
		OperationID: "get-my-session", Method: http.MethodGet, Path: "/session", Tags: tags,
		Summary: "Get the own session in the employee app",
		Errors:  []int{401, 504},
	}, h.mySession)
}

// registerHRSignIn adds the sign-in to the HR app and the new recovery codes.
func registerHRSignIn(r actor.Routes, h *handlers, tags []string) {
	// Public: the person has no session before the second factor. The limits of BR18 stand against guessing.
	huma.Register(r.Public, huma.Operation{
		OperationID: "sign-in-hr", Method: http.MethodPost, Path: "/auth/hr/sign-in", Tags: tags,
		Summary:    "Prove the password for the HR app and start the second factor",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.signInHR)

	huma.Register(r.Public, huma.Operation{
		OperationID: "sign-in-hr-code", Method: http.MethodPost, Path: "/auth/hr/sign-in/code", Tags: tags,
		Summary:    "Finish the sign-in to the HR app with a code or a recovery code",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.finishWithCode)

	huma.Register(r.Public, huma.Operation{
		OperationID: "set-up-second-factor", Method: http.MethodPost, Path: "/auth/hr/sign-in/setup", Tags: tags,
		Summary:    "Get the secret of a new second factor",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.setUpFactor)

	huma.Register(r.Public, huma.Operation{
		OperationID: "confirm-second-factor", Method: http.MethodPost, Path: "/auth/hr/sign-in/setup/confirm", Tags: tags,
		Summary:    "Confirm the second factor with its first code and sign in",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.confirmFactor)

	huma.Register(r.Account, huma.Operation{
		OperationID: "replace-my-recovery-codes", Method: http.MethodPost, Path: "/account/recovery-codes", Tags: tags,
		Summary: "Replace the own recovery codes with a code of the authenticator",
		Errors:  []int{400, 401, 404, 422, 429, 503, 504},
	}, h.replaceRecoveryCodes)
}
