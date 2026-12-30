package auth

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// Register adds the operations of the module. The route group of each one checks the session and its audience.
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"auth"}
	registerRedeem(r, h, tags)
	registerCompanyAccess(r, h, tags)
	registerGroupAccess(r, h, tags)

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

func registerRedeem(r actor.Routes, h *handlers, tags []string) {
	// Public: the person has no session, only the link. The limit per client address stands against guessing.
	huma.Register(r.Public, huma.Operation{
		OperationID: "redeem-access-link", Method: http.MethodPost, Path: "/auth/links/redeem", Tags: tags,
		Summary:       "Set a password with an access link",
		Extensions:    map[string]any{"x-permission": "public"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{400, 404, 422, 429, 503, 504},
	}, h.redeemAccessLink)
}

func registerCompanyAccess(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-account-access", Method: http.MethodGet, Path: "/accounts/{id}/access", Tags: tags,
		Summary:       "Get the access state of an Account",
		Extensions:    map[string]any{"x-permission": permission.AccountAccess},
		DefaultStatus: http.StatusOK,
		Errors:        []int{401, 403, 404, 422, 504},
	}, h.getAccountAccess)
	huma.Register(r.HR, huma.Operation{
		OperationID: "issue-access-link", Method: http.MethodPost, Path: "/accounts/{id}/access-link", Tags: tags,
		Summary:       "Issue an access link. The token is in this answer only",
		Extensions:    map[string]any{"x-permission": permission.AccountAccess},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.issueAccountLink)
	huma.Register(r.HR, huma.Operation{
		OperationID: "void-access-link", Method: http.MethodPost, Path: "/accounts/{id}/access-link/void", Tags: tags,
		Summary:       "End the open access link",
		Extensions:    map[string]any{"x-permission": permission.AccountAccess},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.voidAccountLink)
	huma.Register(r.HR, huma.Operation{
		OperationID: "end-account-sessions", Method: http.MethodPost, Path: "/accounts/{id}/sessions/end", Tags: tags,
		Summary:       "End every session of a person",
		Extensions:    map[string]any{"x-permission": permission.AccountAccess},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 422, 504},
	}, h.endSessionsOfAccount)
}

func registerGroupAccess(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-account-access", Method: http.MethodGet, Path: "/accounts/{id}/access", Tags: tags,
		Summary:       "Get the access state of an Account for the Group",
		Extensions:    map[string]any{"x-permission": permission.AccountSetupAccess},
		DefaultStatus: http.StatusOK,
		Errors:        []int{401, 403, 404, 422, 504},
	}, h.getGroupAccountAccess)
	huma.Register(r.Group, huma.Operation{
		OperationID: "issue-group-access-link", Method: http.MethodPost, Path: "/accounts/{id}/access-link", Tags: tags,
		Summary:       "Issue an access link. The token is in this answer only for the Group",
		Extensions:    map[string]any{"x-permission": permission.AccountSetupAccess},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.issueGroupAccountLink)
	huma.Register(r.Group, huma.Operation{
		OperationID: "void-group-access-link", Method: http.MethodPost, Path: "/accounts/{id}/access-link/void", Tags: tags,
		Summary:       "End the open access link for the Group",
		Extensions:    map[string]any{"x-permission": permission.AccountSetupAccess},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.voidGroupAccountLink)
	huma.Register(r.Group, huma.Operation{
		OperationID: "end-group-account-sessions", Method: http.MethodPost, Path: "/accounts/{id}/sessions/end", Tags: tags,
		Summary:       "End every session of a person for the Group",
		Extensions:    map[string]any{"x-permission": permission.AccountSetupAccess},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 422, 504},
	}, h.endSessionsOfGroupAccount)
}
