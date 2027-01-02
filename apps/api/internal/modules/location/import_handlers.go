package location

import (
	"context"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

// The operations of the CSV import, in /hr/locations/imports and /hr/group/locations/imports. The contract is locked
// before the code (docs/plans/2027-01-02-location-import.md, N11): each handler checks its key, then answers 503.

type uploadImportInput struct {
	RawBody huma.MultipartFormFiles[locationImportForm]
}

type importIDInput struct {
	ID uuid.UUID `path:"import_id"`
}

type startImportInput struct {
	ID   uuid.UUID `path:"import_id"`
	Body LocationImportStartInput
}

type importColumnsOutput struct {
	Body LocationImportColumnList
}

type importOutput struct {
	Body LocationImportDTO
}

func (h *handlers) importTemplate(ctx context.Context, _ *struct{}) (*report.File, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return templateFile(false)
}

func (h *handlers) importColumns(ctx context.Context, _ *struct{}) (*importColumnsOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return &importColumnsOutput{Body: LocationImportColumnList{Items: importColumns(false)}}, nil
}

func (h *handlers) uploadImport(ctx context.Context, _ *uploadImportInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) getImport(ctx context.Context, _ *importIDInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) startImport(ctx context.Context, _ *startImportInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) importRows(ctx context.Context, _ *importIDInput) (*report.File, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) importTemplateGroup(ctx context.Context, _ *struct{}) (*report.File, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return templateFile(true)
}

func (h *handlers) importColumnsGroup(ctx context.Context, _ *struct{}) (*importColumnsOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return &importColumnsOutput{Body: LocationImportColumnList{Items: importColumns(true)}}, nil
}

func (h *handlers) uploadImportGroup(ctx context.Context, _ *uploadImportInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) getImportGroup(ctx context.Context, _ *importIDInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) startImportGroup(ctx context.Context, _ *startImportInput) (*importOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}

func (h *handlers) importRowsGroup(ctx context.Context, _ *importIDInput) (*report.File, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return nil, apierror.Overloaded()
}
