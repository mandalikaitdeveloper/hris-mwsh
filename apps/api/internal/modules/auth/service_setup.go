package auth

import (
	"context"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/platform/db"
)

// SetupSummary reads each active Company in turn, at most 100, with a fixed number of statements per Company (ADR 0025).
func (s *Service) SetupSummary(ctx context.Context) (GroupSetupDTO, error) {
	var out GroupSetupDTO
	err := db.InCompanies(ctx, s.pool, func(ctx context.Context, tx pgx.Tx, companies *db.Companies) (err error) {
		out = GroupSetupDTO{WithoutStructure: []SetupCompanyDTO{}, WithoutPeople: []SetupCompanyDTO{}, WithoutLocations: []SetupCompanyDTO{}} // it can run again
		if out.GroupName, err = s.companies.GroupName(ctx, tx); err != nil {
			return err
		}
		active, err := s.companies.ListActive(ctx, tx)
		if err != nil {
			return err
		}
		out.ActiveCompanies = len(active)
		for _, one := range active {
			err := companies.In(ctx, one.ID, func(ctx context.Context, tx pgx.Tx) error { return s.addLacks(ctx, tx, one, &out) })
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return GroupSetupDTO{}, err
	}
	return out, nil
}

// addLacks writes down what the Company lacks. A closed Account opens nothing, so it is no person here.
func (s *Service) addLacks(ctx context.Context, tx pgx.Tx, one company.Company, out *GroupSetupDTO) error {
	state, err := s.rights.SetupState(ctx, tx, one.ID)
	if err != nil {
		return err
	}
	people, err := countActive(ctx, tx, state.AccountsWithRight)
	if err != nil {
		return err
	}
	named := SetupCompanyDTO{ID: one.ID, Name: one.Name}
	if !state.HasRole {
		out.WithoutStructure = append(out.WithoutStructure, named)
	}
	if people == 0 {
		out.WithoutPeople = append(out.WithoutPeople, named)
	}
	locations, err := s.locations.CountActive(ctx, tx, one.ID)
	if err != nil {
		return err
	}
	if locations == 0 {
		out.WithoutLocations = append(out.WithoutLocations, named)
	}
	return nil
}
