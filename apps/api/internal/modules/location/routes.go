package location

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/permission"
)

// Register adds the operations of the module. The route group and the handler check the key of each one (S01, H08).
func Register(r actor.Routes, svc *Service) {
	h := &handlers{svc: svc}
	tags := []string{"location"}
	registerCompany(r, h, tags)
	registerGroup(r, h, tags)
	registerHelpers(r, h, tags)
}

// registerHelpers adds the search of an address and of a region, and the address of a point, in both modes. The Group ones have the
// setup reason of registerGroup.
func registerHelpers(r actor.Routes, h *handlers, tags []string) {
	const base = "/companies/{company_id}/locations"
	errs := []int{401, 403, 404, 422, 429, 503, 504}
	huma.Register(r.HR, huma.Operation{
		OperationID: "search-location-places", Method: http.MethodGet, Path: "/locations/places", Tags: tags,
		Summary:    "Search an address, at most 5 results",
		Extensions: map[string]any{"x-permission": permission.LocationWrite},
		Errors:     errs,
	}, h.places)
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-location-place-at", Method: http.MethodGet, Path: "/locations/places/at", Tags: tags,
		Summary:    "Get the address and the region of a point",
		Extensions: map[string]any{"x-permission": permission.LocationWrite},
		Errors:     errs,
	}, h.placeAt)
	huma.Register(r.HR, huma.Operation{
		OperationID: "search-location-regions", Method: http.MethodGet, Path: "/locations/regions", Tags: tags,
		Summary:    "Search a district or a village, at most 20 results",
		Extensions: map[string]any{"x-permission": permission.LocationWrite},
		Errors:     errs,
	}, h.regions)
	huma.Register(r.Group, huma.Operation{
		OperationID: "search-group-location-places", Method: http.MethodGet, Path: base + "/places", Tags: tags,
		Summary:    "Search an address for the Group, at most 5 results",
		Extensions: map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:     errs,
	}, h.placesGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-location-place-at", Method: http.MethodGet, Path: base + "/places/at", Tags: tags,
		Summary:    "Get the address and the region of a point for the Group",
		Extensions: map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:     errs,
	}, h.placeAtGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "search-group-location-regions", Method: http.MethodGet, Path: base + "/regions", Tags: tags,
		Summary:    "Search a district or a village for the Group, at most 20 results",
		Extensions: map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:     errs,
	}, h.regionsGroup)
}

func registerCompany(r actor.Routes, h *handlers, tags []string) {
	huma.Register(r.HR, huma.Operation{
		OperationID: "list-locations", Method: http.MethodGet, Path: "/locations", Tags: tags,
		Summary:    "List the Locations of the Company, also the inactive ones",
		Extensions: map[string]any{"x-permission": permission.LocationRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.list)
	huma.Register(r.HR, huma.Operation{
		OperationID: "add-location", Method: http.MethodPost, Path: "/locations", Tags: tags,
		Summary:       "Add a Location",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.LocationWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.add)
	huma.Register(r.HR, huma.Operation{
		OperationID: "get-location", Method: http.MethodGet, Path: "/locations/{location_id}", Tags: tags,
		Summary:    "Get one Location, also an inactive one",
		Extensions: map[string]any{"x-permission": permission.LocationRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.get)
	huma.Register(r.HR, huma.Operation{
		OperationID: "replace-location", Method: http.MethodPut, Path: "/locations/{location_id}", Tags: tags,
		Summary:    "Replace the fields of an active Location",
		Extensions: map[string]any{"x-permission": permission.LocationWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.change)
	huma.Register(r.HR, huma.Operation{
		OperationID: "deactivate-location", Method: http.MethodPost, Path: "/locations/{location_id}/deactivate", Tags: tags,
		Summary:       "Deactivate a Location",
		DefaultStatus: http.StatusOK,
		Extensions:    map[string]any{"x-permission": permission.LocationWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.deactivate)
	huma.Register(r.HR, huma.Operation{
		OperationID: "activate-location", Method: http.MethodPost, Path: "/locations/{location_id}/activate", Tags: tags,
		Summary:       "Activate an inactive Location",
		DefaultStatus: http.StatusOK,
		Extensions:    map[string]any{"x-permission": permission.LocationWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.activate)
	huma.Register(r.HR, huma.Operation{
		OperationID: "remove-location", Method: http.MethodDelete, Path: "/locations/{location_id}", Tags: tags,
		Summary:       "Delete an unused Location",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.LocationDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.remove)
}

// registerGroup adds the same operations for the Group. Setup reason: one place prepares the Locations of every Company
// (ADR 0008).
func registerGroup(r actor.Routes, h *handlers, tags []string) {
	const base = "/companies/{company_id}/locations"
	huma.Register(r.Group, huma.Operation{
		OperationID: "list-group-locations", Method: http.MethodGet, Path: base, Tags: tags,
		Summary:    "List the Locations of a Company for the Group",
		Extensions: map[string]any{"x-permission": permission.LocationSetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.listGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "add-group-location", Method: http.MethodPost, Path: base, Tags: tags,
		Summary:       "Add a Location for the Group",
		DefaultStatus: http.StatusCreated,
		Extensions:    map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.addGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "get-group-location", Method: http.MethodGet, Path: base + "/{location_id}", Tags: tags,
		Summary:    "Get one Location of a Company for the Group",
		Extensions: map[string]any{"x-permission": permission.LocationSetupRead},
		Errors:     []int{401, 403, 404, 422, 504},
	}, h.getGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "replace-group-location", Method: http.MethodPut, Path: base + "/{location_id}", Tags: tags,
		Summary:    "Replace the fields of an active Location for the Group",
		Extensions: map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:     []int{400, 401, 403, 404, 409, 422, 504},
	}, h.changeGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "deactivate-group-location", Method: http.MethodPost, Path: base + "/{location_id}/deactivate", Tags: tags,
		Summary:       "Deactivate a Location for the Group",
		DefaultStatus: http.StatusOK,
		Extensions:    map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.deactivateGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "activate-group-location", Method: http.MethodPost, Path: base + "/{location_id}/activate", Tags: tags,
		Summary:       "Activate an inactive Location for the Group",
		DefaultStatus: http.StatusOK,
		Extensions:    map[string]any{"x-permission": permission.LocationSetupWrite},
		Errors:        []int{400, 401, 403, 404, 409, 422, 504},
	}, h.activateGroup)
	huma.Register(r.Group, huma.Operation{
		OperationID: "remove-group-location", Method: http.MethodDelete, Path: base + "/{location_id}", Tags: tags,
		Summary:       "Delete an unused Location for the Group",
		DefaultStatus: http.StatusNoContent,
		Extensions:    map[string]any{"x-permission": permission.LocationSetupDelete},
		Errors:        []int{401, 403, 404, 409, 422, 504},
	}, h.removeGroup)
}
