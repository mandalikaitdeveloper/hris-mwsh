package organization

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// PreviewCopy says what a copy adds and skips now. It writes nothing. Errors: ErrCompanyNotFound, permission_denied for
// an actor of a Company, and validation_failed for one Company as source and target.
func (s *Service) PreviewCopy(ctx context.Context, caller actor.Actor, pair CopyCompanies) (CopyPreviewDTO, error) {
	var out CopyPreviewDTO
	err := s.inSourceAndTarget(ctx, caller, pair, noLock, func(_ context.Context, _ pgx.Tx, source, target structure) error {
		fingerprint, err := source.fingerprint()
		out = planCopy(source, target).preview(fingerprint)
		return err
	})
	return out, err
}

// CopyStructure adds the missing Divisions and Jabatan of the source to the target, all or nothing. An existing one
// keeps its name and its rights (BR14). Without a missing row it writes nothing. Errors: those of PreviewCopy,
// ErrStaleVersion for a source that changed since the preview, ErrTooManyDivisions, ErrTooManyRoles, ErrReasonRequired,
// and permission_denied for include_keys without the right to give Company rights.
func (s *Service) CopyStructure(ctx context.Context, caller actor.Actor, in CopyInput) (CopyResultDTO, error) {
	if in.IncludeKeys && !in.Reason.Known() {
		return CopyResultDTO{}, ErrReasonRequired
	}
	var out CopyResultDTO
	err := s.inSourceAndTarget(ctx, caller, in.CopyCompanies, lockStructure,
		func(ctx context.Context, tx pgx.Tx, source, target structure) error {
			if in.IncludeKeys {
				by, err := s.currentGiver(ctx, tx, caller, target.companyID)
				if err != nil {
					return err
				}
				// Only a new Jabatan gets a right, and nobody holds a new one, so no own Jabatan can gain here (AB3).
				if !by.mayMoveCompanyKeys(permission.All(permission.Company)) {
					return apierror.PermissionDenied()
				}
			}
			fingerprint, err := source.fingerprint()
			if err != nil {
				return err
			}
			if fingerprint != in.Fingerprint {
				return ErrStaleVersion
			}
			plan := planCopy(source, target)
			if err := plan.checkLimits(target); err != nil {
				return err
			}
			out = CopyResultDTO{
				DivisionsAdded: len(plan.newDivisions), RolesAdded: len(plan.newRoles),
				DivisionsSkipped: len(plan.oldDivisions), RolesSkipped: len(plan.oldRoles),
			}
			return saveCopy(ctx, tx, at(caller, target.companyID), source.companyID, plan, in)
		})
	return out, err
}

func saveCopy(ctx context.Context, tx pgx.Tx, caller actor.Actor, sourceID uuid.UUID, plan copyPlan, in CopyInput) error {
	if plan.nothing() {
		return nil
	}
	targetID := caller.CompanyID
	if err := insertDivisions(ctx, tx, targetID, plan.newDivisions); err != nil {
		return err
	}
	if err := insertCompanyRoles(ctx, tx, targetID, plan.newRoles); err != nil {
		return err
	}
	details := map[string]any{
		"source_company_id": sourceID, "divisions": len(plan.newDivisions), "roles": len(plan.newRoles), "roles_with_keys": 0,
	}
	if in.IncludeKeys {
		withKeys, err := insertCopiedKeys(ctx, tx, targetID, plan.newRoles)
		if err != nil {
			return err
		}
		details["roles_with_keys"], details["reason"] = withKeys, in.Reason
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: "organization.structure_copied", EntityID: targetID, Details: details,
	})
}

type copyStep func(ctx context.Context, tx pgx.Tx, source, target structure) error

// inSourceAndTarget is the one transaction of a preview and of a copy. ADR 0025 allows this function to work in two
// Companies, one after the other. It locks the target first, reads the source and then the target, and runs the step in
// the target.
func (s *Service) inSourceAndTarget(
	ctx context.Context, caller actor.Actor, pair CopyCompanies,
	lock func(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error, step copyStep,
) error {
	if caller.CompanyID != uuid.Nil() {
		return apierror.PermissionDenied()
	}
	if pair.SourceCompanyID == pair.TargetCompanyID {
		return apierror.ValidationFailed(apierror.Detail{
			Path: "target_company_id", Code: "invalid", Message: "Pilih Perusahaan tujuan yang berbeda.",
		})
	}
	return db.InCompanies(ctx, s.pool, func(ctx context.Context, tx pgx.Tx, companies *db.Companies) error {
		for _, id := range []uuid.UUID{pair.SourceCompanyID, pair.TargetCompanyID} {
			if err := s.requireActive(ctx, tx, id); err != nil {
				return err
			}
		}
		if err := lock(ctx, tx, pair.TargetCompanyID); err != nil {
			return err
		}
		var source structure
		err := companies.In(ctx, pair.SourceCompanyID, func(ctx context.Context, tx pgx.Tx) (err error) {
			source, err = readStructure(ctx, tx, pair.SourceCompanyID)
			return err
		})
		if err != nil {
			return err
		}
		return companies.In(ctx, pair.TargetCompanyID, func(ctx context.Context, tx pgx.Tx) error {
			target, err := readStructure(ctx, tx, pair.TargetCompanyID)
			if err != nil {
				return err
			}
			return step(ctx, tx, source, target)
		})
	})
}

// noLock is for the preview: it writes nothing, and the copy reads everything again under the lock.
func noLock(context.Context, pgx.Tx, uuid.UUID) error { return nil }

func readStructure(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (structure, error) {
	divisions, err := listDivisions(ctx, tx, companyID)
	if err != nil {
		return structure{}, err
	}
	roles, err := listCopiedRoles(ctx, tx, companyID)
	return structure{companyID: companyID, divisions: divisions, roles: roles}, err
}
