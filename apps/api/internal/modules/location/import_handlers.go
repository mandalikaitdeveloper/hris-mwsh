package location

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/report"
)

// The operations of the CSV import, in /hr/locations/imports and /hr/group/locations/imports. The contract is locked
// before the code (docs/plans/2027-01-02-location-import.md, N11).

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
	return templateFile(companyImport)
}

func (h *handlers) importColumns(ctx context.Context, _ *struct{}) (*importColumnsOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return &importColumnsOutput{Body: LocationImportColumnList{Items: importColumns(companyImport)}}, nil
}

func (h *handlers) uploadImport(ctx context.Context, in *uploadImportInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return upload(ctx, caller, in, h.svc.UploadImport)
}

func (h *handlers) getImport(ctx context.Context, in *importIDInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return answerImport(h.svc.Import(ctx, caller, in.ID))
}

func (h *handlers) startImport(ctx context.Context, in *startImportInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationImport); err != nil {
		return nil, err
	}
	return answerImport(h.svc.StartImport(ctx, caller, in.ID, imports.Existing(in.Body.Existing)))
}

func (h *handlers) importRows(ctx context.Context, in *importIDInput) (*report.File, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationImport); err != nil {
		return nil, err
	}
	found, err := h.svc.ImportRows(ctx, caller, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return found, nil
}

func (h *handlers) importTemplateGroup(ctx context.Context, _ *struct{}) (*report.File, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return templateFile(groupImport)
}

func (h *handlers) importColumnsGroup(ctx context.Context, _ *struct{}) (*importColumnsOutput, error) {
	if err := actor.From(ctx).Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return &importColumnsOutput{Body: LocationImportColumnList{Items: importColumns(groupImport)}}, nil
}

func (h *handlers) uploadImportGroup(ctx context.Context, in *uploadImportInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return upload(ctx, caller, in, h.svc.UploadGroupImport)
}

func (h *handlers) getImportGroup(ctx context.Context, in *importIDInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return answerImport(h.svc.GroupImport(ctx, caller, in.ID))
}

func (h *handlers) startImportGroup(ctx context.Context, in *startImportInput) (*importOutput, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	return answerImport(h.svc.StartGroupImport(ctx, caller, in.ID, imports.Existing(in.Body.Existing)))
}

func (h *handlers) importRowsGroup(ctx context.Context, in *importIDInput) (*report.File, error) {
	caller := actor.From(ctx)
	if err := caller.Require(permission.LocationSetupImport); err != nil {
		return nil, err
	}
	found, err := h.svc.GroupImportRows(ctx, caller, in.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	return found, nil
}

// upload reads the file of the form and gives it to the service of the mode. A file above 1 MB is refused before it is
// read, also when the frame of the form is small enough.
func upload(
	ctx context.Context, caller actor.Actor, in *uploadImportInput,
	check func(context.Context, actor.Actor, []byte) (LocationImportDTO, error),
) (*importOutput, error) {
	file := in.RawBody.Data().File
	defer func() {
		if err := file.Close(); err != nil {
			slog.WarnContext(ctx, "close import file", "request_id", apierror.RequestID(ctx), "error", err)
		}
	}()
	if file.Size > maxFileBytes {
		return nil, toAPIError(ErrFileTooLarge)
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return nil, toAPIError(fmt.Errorf("read upload: %w", err))
	}
	return answerImport(check(ctx, caller, raw))
}

func answerImport(found LocationImportDTO, err error) (*importOutput, error) {
	if err != nil {
		return nil, toAPIError(err)
	}
	return &importOutput{Body: found}, nil
}
