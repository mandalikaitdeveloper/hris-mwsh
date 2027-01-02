package company

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

// Register adds the operations. Each one declares its access; the route group and the handler check it (S01, H08).
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"company"}
	registerGroupProfile(r, h, tags)
	registerCompanies(r, h, tags)
	registerReports(r, h, tags)
	registerStatus(r, h, tags)
	registerOwnProfile(r, h, tags)
	registerLogo(r, h, tags)
	registerOwnLogo(r, h, tags)
}

func registerGroupProfile(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-profile", Method: http.MethodGet, Path: "/profile", Tags: tags,
		Summary:    "Get the name of the Group",
		Extensions: map[string]any{"x-permission": permission.CompanySetupRead},
		Errors:     []int{401, 403, 504},
	}, h.groupProfile)
	huma.Register(r.Group, huma.Operation{
		OperationID: "rename-group", Method: http.MethodPut, Path: "/profile", Tags: tags,
		Summary:    "Change the name of the Group",
		Extensions: map[string]any{"x-permission": permission.CompanySetupWrite},
		Errors:     []int{400, 401, 403, 409, 422, 504},
	}, h.renameGroup)
}

func registerCompanies(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-companies", Method: http.MethodGet, Path: "/companies", Tags: tags,
		Summary:    "List the Companies of the Group, also the inactive ones",
		Extensions: map[string]any{"x-permission": permission.CompanySetupRead},
		Errors:     []int{401, 403, 422, 504},
	}, h.list)
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-company-options", Method: http.MethodGet, Path: "/companies/options", Tags: tags,
		Summary:    "List active Companies as choices for a form, at most 20",
		Extensions: map[string]any{"x-reference": permission.RefCompany},
		Errors:     []int{401, 403, 422, 429, 503, 504},
	}, h.options)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-company", Method: http.MethodPost, Path: "/companies", Tags: tags,
		Summary:       "Add a Company",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupWrite},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{400, 401, 403, 409, 422, 504},
	}, h.add)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-company", Method: http.MethodGet, Path: "/companies/{company_id}", Tags: tags,
		Summary:    "Get one Company, also an inactive one",
		Extensions: map[string]any{"x-permission": permission.CompanySetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.get)
	huma.Register(r.Group, huma.Operation{
		OperationID: "change-company", Method: http.MethodPatch, Path: "/companies/{company_id}", Tags: tags,
		Summary:    "Change the sent fields of an active Company",
		Extensions: map[string]any{"x-permission": permission.CompanySetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.change)
}

// registerReports adds the CSV file and the print data of the Companies (ADR 0028).
func registerReports(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "export-companies", Method: http.MethodPost, Path: "/companies/export", Tags: tags,
		Summary:    "Download the Companies as CSV",
		Extensions: map[string]any{"x-permission": permission.CompanySetupExport}, Responses: report.FileResponses(),
		Errors: []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.export)
	huma.Register(r.Group, huma.Operation{
		OperationID: "print-companies", Method: http.MethodPost, Path: "/companies/print", Tags: tags,
		Summary: "Get the Companies for a print", DefaultStatus: http.StatusOK,
		Extensions: map[string]any{"x-permission": permission.CompanySetupExport},
		Errors:     []int{400, 401, 403, 404, 409, 422, 429, 503, 504},
	}, h.print)
}

func registerStatus(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "deactivate-company", Method: http.MethodPost, Path: "/companies/{company_id}/deactivate", Tags: tags,
		Summary:       "Close a Company to everybody in both apps",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupChangeStatus},
		DefaultStatus: http.StatusOK,
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.deactivate)
	huma.Register(r.Group, huma.Operation{
		OperationID: "activate-company", Method: http.MethodPost, Path: "/companies/{company_id}/activate", Tags: tags,
		Summary:       "Open an inactive Company again",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupChangeStatus},
		DefaultStatus: http.StatusOK,
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.activate)
}

func registerOwnProfile(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-own-company", Method: http.MethodGet, Path: "/company", Tags: tags,
		Summary:    "Get the profile of the active Company",
		Extensions: map[string]any{"x-permission": permission.CompanyRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.ownProfile)
	huma.Register(r.HR, huma.Operation{
		OperationID: "change-own-company", Method: http.MethodPatch, Path: "/company", Tags: tags,
		Summary:    "Change the sent fields of the active Company. The code belongs to the Group mode",
		Extensions: map[string]any{"x-permission": permission.CompanyWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.changeOwnProfile)
}

func registerLogo(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "start-company-logo-upload", Method: http.MethodPost, Path: "/companies/{company_id}/logo/uploads", Tags: tags,
		Summary:       "Sign the transfer of a logo from the browser to the storage",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupWrite},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{400, 401, 403, 404, 409, 413, 422, 429, 503, 504},
	}, h.startLogo)
	huma.Register(r.Group, huma.Operation{
		OperationID: "complete-company-logo-upload", Method: http.MethodPost, Path: "/companies/{company_id}/logo/uploads/{upload_id}/complete", Tags: tags,
		Summary:       "Check the sent logo, rewrite it, and show it",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupWrite},
		DefaultStatus: http.StatusOK,
		Errors:        []int{401, 403, 404, 409, 413, 422, 429, 503, 504},
	}, h.completeLogo)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-company-logo", Method: http.MethodDelete, Path: "/companies/{company_id}/logo", Tags: tags,
		Summary:       "Remove the logo of a Company",
		Extensions:    map[string]any{"x-permission": permission.CompanySetupWrite},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeLogo)
}

func registerOwnLogo(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "start-own-company-logo-upload", Method: http.MethodPost, Path: "/company/logo/uploads", Tags: tags,
		Summary:       "Sign the transfer of a logo of the active Company to the storage",
		Extensions:    map[string]any{"x-permission": permission.CompanyWrite},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{400, 401, 403, 404, 409, 413, 422, 429, 503, 504},
	}, h.startOwnLogo)
	huma.Register(r.HR, huma.Operation{
		OperationID: "complete-own-company-logo-upload", Method: http.MethodPost, Path: "/company/logo/uploads/{upload_id}/complete", Tags: tags,
		Summary:       "Check the sent logo of the active Company, rewrite it, and show it",
		Extensions:    map[string]any{"x-permission": permission.CompanyWrite},
		DefaultStatus: http.StatusOK,
		Errors:        []int{401, 403, 404, 409, 413, 422, 429, 503, 504},
	}, h.completeOwnLogo)
	huma.Register(r.HR, huma.Operation{
		OperationID: "remove-own-company-logo", Method: http.MethodDelete, Path: "/company/logo", Tags: tags,
		Summary:       "Remove the logo of the active Company",
		Extensions:    map[string]any{"x-permission": permission.CompanyWrite},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeOwnLogo)
}
