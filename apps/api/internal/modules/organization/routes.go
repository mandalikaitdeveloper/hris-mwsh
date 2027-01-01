package organization

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// Register adds the operations of the module. The route group and the handler check the key of each one (S01, H08).
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"organization"}
	registerStructure(r, h, tags)
	registerGroupStructure(r, h, tags)
	registerPositions(r, h, tags)
	registerCompanyRights(r, h, tags)
	registerGroupRoles(r, h, tags)
	registerCopy(r, h, tags)
}

func registerStructure(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-organization", Method: http.MethodGet, Path: "/organization", Tags: tags,
		Summary:    "Get the Divisions, the Jabatan, and the Positions of a Company",
		Extensions: map[string]any{"x-permission": permission.OrganizationRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getOrganization)
	huma.Register(r.HR, huma.Operation{
		OperationID: "add-division", Method: http.MethodPost, Path: "/organization/divisions", Tags: tags,
		Summary:       "Add a Division",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.OrganizationWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.addDivision)
	huma.Register(r.HR, huma.Operation{
		OperationID: "change-division", Method: http.MethodPatch, Path: "/organization/divisions/{id}", Tags: tags,
		Summary:    "Rename or move a Division",
		Extensions: map[string]any{"x-permission": permission.OrganizationWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.changeDivision)
	huma.Register(r.HR, huma.Operation{
		OperationID: "remove-division", Method: http.MethodDelete, Path: "/organization/divisions/{id}", Tags: tags,
		Summary:       "Delete an empty Division",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.OrganizationDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeDivision)
	huma.Register(r.HR, huma.Operation{
		OperationID: "add-company-role", Method: http.MethodPost, Path: "/organization/roles", Tags: tags,
		Summary:       "Add a Jabatan without rights",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.OrganizationWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.addCompanyRole)
	huma.Register(r.HR, huma.Operation{
		OperationID: "remove-company-role", Method: http.MethodDelete, Path: "/organization/roles/{id}", Tags: tags,
		Summary:       "Delete a Jabatan that nobody holds",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.OrganizationDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeCompanyRole)
}

// registerGroupStructure adds the same operations for the Group. Setup reason: one place prepares the structure of each
// Company (ADR 0008).
func registerGroupStructure(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-organization", Method: http.MethodGet, Path: "/companies/{company_id}/organization", Tags: tags,
		Summary:    "Get the Divisions, the Jabatan, and the Positions of a Company for the Group",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getGroupOrganization)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-group-division", Method: http.MethodPost, Path: "/companies/{company_id}/organization/divisions", Tags: tags,
		Summary:       "Add a Division for the Group",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.addGroupDivision)
	huma.Register(r.Group, huma.Operation{
		OperationID: "change-group-division", Method: http.MethodPatch, Path: "/companies/{company_id}/organization/divisions/{id}", Tags: tags,
		Summary:    "Rename or move a Division for the Group",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.changeGroupDivision)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-group-division", Method: http.MethodDelete, Path: "/companies/{company_id}/organization/divisions/{id}", Tags: tags,
		Summary:       "Delete an empty Division for the Group",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeGroupDivision)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-group-company-role", Method: http.MethodPost, Path: "/companies/{company_id}/organization/roles", Tags: tags,
		Summary:       "Add a Jabatan without rights for the Group",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.addGroupCompanyRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-group-company-role", Method: http.MethodDelete, Path: "/companies/{company_id}/organization/roles/{id}", Tags: tags,
		Summary:       "Delete a Jabatan that nobody holds for the Group",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeGroupCompanyRole)
}

func registerPositions(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-positions", Method: http.MethodGet, Path: "/positions", Tags: tags,
		Summary:    "List the Positions by rank",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupRead},
		Errors:     []int{401, 403, 504},
	}, h.listPositions)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-position", Method: http.MethodPost, Path: "/positions", Tags: tags,
		Summary:       "Add a Position at the end of the list",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:        []int{400, 401, 403, 409, 422, 504},
	}, h.addPosition)
	huma.Register(r.Group, huma.Operation{
		OperationID: "rename-position", Method: http.MethodPatch, Path: "/positions/{id}", Tags: tags,
		Summary:    "Rename a Position",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.renamePosition)
	huma.Register(r.Group, huma.Operation{
		OperationID: "order-positions", Method: http.MethodPut, Path: "/positions/order", Tags: tags,
		Summary:    "Give the whole list of Positions a new order",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:     []int{400, 401, 403, 409, 422, 504},
	}, h.orderPositions)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-position", Method: http.MethodDelete, Path: "/positions/{id}", Tags: tags,
		Summary:       "Delete a Position that no Jabatan uses",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.OrganizationSetupDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removePosition)
}

// registerCompanyRights adds the rights of a Jabatan and its options endpoint, for both modes.
func registerCompanyRights(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-company-role", Method: http.MethodGet, Path: "/organization/roles/{id}", Tags: tags,
		Summary:    "Get the rights and the first holders of a Jabatan",
		Extensions: map[string]any{"x-permission": permission.OrganizationRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getCompanyRole)
	huma.Register(r.HR, huma.Operation{
		OperationID: "replace-company-role-keys", Method: http.MethodPut, Path: "/organization/roles/{id}/keys", Tags: tags,
		Summary:    "Replace the rights of a Jabatan",
		Extensions: map[string]any{"x-permission": permission.OrganizationGrant},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.replaceCompanyRoleKeys)
	huma.Register(r.HR, huma.Operation{
		OperationID: "list-company-role-options", Method: http.MethodGet, Path: "/organization/roles/options", Tags: tags,
		Summary:    "List the Jabatan that the caller may give",
		Extensions: map[string]any{"x-reference": permission.RefCompanyRole},
		Errors:     []int{401, 403, 404, 422, 429, 503, 504},
	}, h.listCompanyRoleOptions)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-company-role", Method: http.MethodGet, Path: "/companies/{company_id}/organization/roles/{id}", Tags: tags,
		Summary:    "Get the rights and the first holders of a Jabatan for the Group",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getGroupCompanyRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "replace-group-company-role-keys", Method: http.MethodPut, Path: "/companies/{company_id}/organization/roles/{id}/keys", Tags: tags,
		Summary:    "Replace the rights of a Jabatan for the Group",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupGrant},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.replaceGroupCompanyRoleKeys)
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-group-company-role-options", Method: http.MethodGet, Path: "/companies/{company_id}/organization/roles/options", Tags: tags,
		Summary:    "List the Jabatan that the caller may give for the Group",
		Extensions: map[string]any{"x-reference": permission.RefCompanyRole},
		Errors:     []int{401, 403, 404, 422, 429, 503, 504},
	}, h.listGroupCompanyRoleOptions)
}

func registerGroupRoles(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-group-roles", Method: http.MethodGet, Path: "/roles", Tags: tags,
		Summary:    "List the Group roles",
		Extensions: map[string]any{"x-permission": permission.GroupRoleRead},
		Errors:     []int{401, 403, 504},
	}, h.listGroupRoles)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-group-role", Method: http.MethodPost, Path: "/roles", Tags: tags,
		Summary:       "Add a Group role without rights",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.GroupRoleWrite},
		Errors:        []int{400, 401, 403, 409, 422, 504},
	}, h.addGroupRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-role", Method: http.MethodGet, Path: "/roles/{id}", Tags: tags,
		Summary:    "Get the rights and the first holders of a Group role",
		Extensions: map[string]any{"x-permission": permission.GroupRoleRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getGroupRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "rename-group-role", Method: http.MethodPatch, Path: "/roles/{id}", Tags: tags,
		Summary:    "Rename a Group role",
		Extensions: map[string]any{"x-permission": permission.GroupRoleWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.renameGroupRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "replace-group-role-keys", Method: http.MethodPut, Path: "/roles/{id}/keys", Tags: tags,
		Summary:    "Replace the rights of a Group role",
		Extensions: map[string]any{"x-permission": permission.GroupRoleGrant},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.replaceGroupRoleKeys)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-group-role", Method: http.MethodDelete, Path: "/roles/{id}", Tags: tags,
		Summary:       "Delete a Group role that nobody holds",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.GroupRoleDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeGroupRole)
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-group-role-options", Method: http.MethodGet, Path: "/roles/options", Tags: tags,
		Summary:    "List the Group roles that the caller may give",
		Extensions: map[string]any{"x-reference": permission.RefGroupRole},
		Errors:     []int{401, 403, 422, 429, 503, 504},
	}, h.listGroupRoleOptions)
}

// registerCopy adds the copy of one structure. Setup reason: it prepares a Company from another one (ADR 0008).
func registerCopy(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.Group, huma.Operation{
		OperationID: "preview-organization-copy", Method: http.MethodPost, Path: "/organization/copy/preview", Tags: tags,
		Summary:    "Show what a copy of a structure adds and skips",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:     []int{400, 401, 403, 404, 422, 504},
	}, h.previewCopy)
	huma.Register(r.Group, huma.Operation{
		OperationID: "copy-organization", Method: http.MethodPost, Path: "/organization/copy", Tags: tags,
		Summary:    "Copy the Divisions and the Jabatan of a Company to another one",
		Extensions: map[string]any{"x-permission": permission.OrganizationSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.copyStructure)
}
