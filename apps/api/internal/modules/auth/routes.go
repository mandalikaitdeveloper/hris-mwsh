package auth

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

// Register adds the operations of the module. The route group of each one checks the session and its audience.
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"auth"}
	registerRedeem(r, h, tags)
	registerCompanyAccess(r, h, tags)
	registerGroupAccess(r, h, tags)
	registerPeople(r, h, tags)
	registerGroupPeople(r, h, tags)
	registerPeopleReports(r, h, tags)

	// Setup reason: the start page shows what each Company still lacks (ADR 0008).
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-setup", Method: http.MethodGet, Path: "/setup", Tags: tags,
		Summary:    "Get the progress of the setup. It names Companies and no person",
		Extensions: map[string]any{"x-permission": permission.CompanySetupRead},
		Errors:     []int{401, 403, 504},
	}, h.getGroupSetup)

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
	registerHandoff(r, h, tags)
	registerDevices(r, h, tags)
	registerOwnAccount(r, h, tags)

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
	huma.Register(r.Group, huma.Operation{
		OperationID: "reset-second-factor", Method: http.MethodPost, Path: "/accounts/{id}/second-factor/reset", Tags: tags,
		Summary:       "Reset the second factor of an Account and end its sessions",
		Extensions:    map[string]any{"x-permission": permission.AccountSetupResetFactor},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 422, 504},
	}, h.resetSecondFactor)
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

// registerHandoff adds the change between the apps with a one-time key.
func registerHandoff(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Account, huma.Operation{
		OperationID: "make-hr-handoff-key", Method: http.MethodPost, Path: "/session/handoff", Tags: tags,
		Summary: "Make a one-time key that opens the employee app", DefaultStatus: http.StatusCreated,
		Errors: []int{401, 403, 404, 422, 504},
	}, h.makeHandoffKey)

	huma.Register(r.Me, huma.Operation{
		OperationID: "make-employee-handoff-key", Method: http.MethodPost, Path: "/session/handoff", Tags: tags,
		Summary: "Make a one-time key that opens the HR app", DefaultStatus: http.StatusCreated,
		Errors: []int{401, 403, 504},
	}, h.makeHandoffKey)

	// Public: the person has no session in this app yet. The key is 256 random bits, works once, and lives a minute.
	huma.Register(r.Public, huma.Operation{
		OperationID: "enter-employee-app", Method: http.MethodPost, Path: "/auth/employee/handoff", Tags: tags,
		Summary:    "Open the employee app with a key of the HR app",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.enterEmployeeApp)

	// Public: the same, and the answer is a started sign-in that still asks for a code or the password (BR24).
	huma.Register(r.Public, huma.Operation{
		OperationID: "enter-hr-app", Method: http.MethodPost, Path: "/auth/hr/handoff", Tags: tags,
		Summary:    "Start the sign-in to the HR app with a key of the employee app",
		Extensions: map[string]any{"x-permission": "public"},
		Errors:     []int{400, 401, 422, 429, 503, 504},
	}, h.enterHRApp)
}

// registerDevices adds the list and the removal of the own trusted devices.
func registerDevices(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Account, huma.Operation{
		OperationID: "list-my-trusted-devices", Method: http.MethodGet, Path: "/account/trusted-devices", Tags: tags,
		Summary: "List the own trusted devices",
		Errors:  []int{401, 404, 422, 504},
	}, h.trustedDevices)

	huma.Register(r.Account, huma.Operation{
		OperationID: "remove-my-trusted-device", Method: http.MethodDelete, Path: "/account/trusted-devices/{id}",
		Tags: tags, Summary: "Remove one own trusted device",
		Errors: []int{401, 404, 422, 504},
	}, h.removeTrustedDevice)
}

// registerOwnAccount adds the password change and the end of the other sessions, one operation per app.
func registerOwnAccount(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Account, huma.Operation{
		OperationID: "change-my-hr-password", Method: http.MethodPut, Path: "/account/password", Tags: tags,
		Summary: "Change the own password in the HR app", DefaultStatus: http.StatusNoContent,
		Errors: []int{400, 401, 404, 422, 429, 503, 504},
	}, h.changePassword)

	huma.Register(r.Me, huma.Operation{
		OperationID: "change-my-password", Method: http.MethodPut, Path: "/account/password", Tags: tags,
		Summary: "Change the own password in the employee app", DefaultStatus: http.StatusNoContent,
		Errors: []int{400, 401, 422, 429, 503, 504},
	}, h.changePassword)

	huma.Register(r.Account, huma.Operation{
		OperationID: "end-my-other-hr-sessions", Method: http.MethodPost, Path: "/account/sessions/end-others", Tags: tags,
		Summary: "End the other sessions of the own Account from the HR app", DefaultStatus: http.StatusNoContent,
		Errors: []int{401, 404, 422, 504},
	}, h.endOtherSessions)

	huma.Register(r.Me, huma.Operation{
		OperationID: "end-my-other-sessions", Method: http.MethodPost, Path: "/account/sessions/end-others", Tags: tags,
		Summary: "End the other sessions of the own Account from the employee app", DefaultStatus: http.StatusNoContent,
		Errors: []int{401, 504},
	}, h.endOtherSessions)
}

// registerPeople adds the people of the own Company.
func registerPeople(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "search-accounts", Method: http.MethodPost, Path: "/accounts/search", Tags: tags,
		Summary:    "Search the people with a Jabatan in the Company. A POST, because the text holds names",
		Extensions: map[string]any{"x-permission": permission.AccountRead},
		Errors:     []int{400, 401, 403, 404, 422, 504},
	}, h.searchAccounts)
	huma.Register(r.HR, huma.Operation{
		OperationID: "add-account", Method: http.MethodPost, Path: "/accounts", Tags: tags,
		Summary:       "Add a person with a Jabatan. The token of the access link is in this answer only",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.AccountWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.addAccount)
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-account", Method: http.MethodGet, Path: "/accounts/{id}", Tags: tags,
		Summary:    "Get one person of the Company",
		Extensions: map[string]any{"x-permission": permission.AccountRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getAccount)
	huma.Register(r.HR, huma.Operation{
		OperationID: "change-account", Method: http.MethodPatch, Path: "/accounts/{id}", Tags: tags,
		Summary:    "Change the name and the email of a person",
		Extensions: map[string]any{"x-permission": permission.AccountWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.changeAccount)
	huma.Register(r.HR, huma.Operation{
		OperationID: "give-account-role", Method: http.MethodPut, Path: "/accounts/{id}/role", Tags: tags,
		Summary:    "Give or replace the Jabatan of a person",
		Extensions: map[string]any{"x-permission": permission.AccountWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.giveAccountRole)
	huma.Register(r.HR, huma.Operation{
		OperationID: "take-account-role", Method: http.MethodDelete, Path: "/accounts/{id}/role", Tags: tags,
		Summary:       "Take the Jabatan of a person",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.AccountWrite},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.takeAccountRole)
}

// registerGroupPeople adds the people of every Company. Setup reason: a person gets access in several Companies at once
// (ADR 0008).
func registerGroupPeople(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "search-group-accounts", Method: http.MethodPost, Path: "/accounts/search", Tags: tags,
		Summary:    "Search the people of every Company. A POST, because the text holds names",
		Extensions: map[string]any{"x-permission": permission.AccountSetupRead},
		Errors:     []int{400, 401, 403, 404, 422, 504},
	}, h.searchGroupAccounts)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-group-account", Method: http.MethodPost, Path: "/accounts", Tags: tags,
		Summary:       "Add a person with roles in several Companies. The token of the access link is in this answer only",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.addGroupAccount)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-account", Method: http.MethodGet, Path: "/accounts/{id}", Tags: tags,
		Summary:    "Get one person with each role",
		Extensions: map[string]any{"x-permission": permission.AccountSetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getGroupAccount)
	huma.Register(r.Group, huma.Operation{
		OperationID: "change-group-account", Method: http.MethodPatch, Path: "/accounts/{id}", Tags: tags,
		Summary:    "Change the name and the email of a person for the Group",
		Extensions: map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.changeGroupAccount)
	huma.Register(r.Group, huma.Operation{
		OperationID: "give-group-account-role", Method: http.MethodPut, Path: "/accounts/{id}/companies/{company_id}/role", Tags: tags,
		Summary:    "Give or replace the Jabatan of a person in one Company",
		Extensions: map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.giveGroupAccountRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "take-group-account-role", Method: http.MethodDelete, Path: "/accounts/{id}/companies/{company_id}/role", Tags: tags,
		Summary:       "Take the Jabatan of a person in one Company",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.takeGroupAccountRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "give-account-group-role", Method: http.MethodPut, Path: "/accounts/{id}/group-role", Tags: tags,
		Summary:    "Give or replace the Group role of a person",
		Extensions: map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.giveAccountGroupRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "take-account-group-role", Method: http.MethodDelete, Path: "/accounts/{id}/group-role", Tags: tags,
		Summary:       "Take the Group role of a person",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.AccountSetupWrite},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.takeAccountGroupRole)
}

// registerPeopleReports adds the CSV file and the print data of the people, in both modes (ADR 0028). Setup reason of the
// Group: a check of the access in every Company.
func registerPeopleReports(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "export-accounts", Method: http.MethodPost, Path: "/accounts/export", Tags: tags,
		Summary:    "Download the people of the Company as CSV",
		Extensions: map[string]any{"x-permission": permission.AccountExport}, Responses: report.FileResponses(),
		Errors: []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.exportAccounts)
	huma.Register(r.HR, huma.Operation{
		OperationID: "print-accounts", Method: http.MethodPost, Path: "/accounts/print", Tags: tags,
		Summary: "Get the people of the Company for a print", DefaultStatus: http.StatusOK,
		Extensions: map[string]any{"x-permission": permission.AccountExport},
		Errors:     []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.printAccounts)
	huma.Register(r.Group, huma.Operation{
		OperationID: "export-group-accounts", Method: http.MethodPost, Path: "/accounts/export", Tags: tags,
		Summary:    "Download the people of every Company as CSV (ADR 0028)",
		Extensions: map[string]any{"x-permission": permission.AccountSetupExport}, Responses: report.FileResponses(),
		Errors: []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.exportGroupAccounts)
	huma.Register(r.Group, huma.Operation{
		OperationID: "print-group-accounts", Method: http.MethodPost, Path: "/accounts/print", Tags: tags,
		Summary: "Get the people of every Company for a print (ADR 0028)", DefaultStatus: http.StatusOK,
		Extensions: map[string]any{"x-permission": permission.AccountSetupExport},
		Errors:     []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.printGroupAccounts)
}
