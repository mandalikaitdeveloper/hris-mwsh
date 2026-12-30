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
