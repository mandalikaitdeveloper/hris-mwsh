package organization

import (
	"context"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/ratelimit"
)

// S15: the calls of one options endpoint. The address has more places, because an office shares it.
const (
	optionsPerAccount = 120
	optionsPerAddress = 600
	optionsWindow     = time.Minute
)

// CompanyRoleOptions offers the Jabatan of the Company that the caller may give (BR9, BR18). The save checks the choice
// again. Errors: ErrCompanyNotFound, rate_limited, unavailable.
func (s *Service) CompanyRoleOptions(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, query OptionQuery, client netip.Addr,
) (RoleOptionList, error) {
	if err := s.countOptions(ctx, "company-role-options", caller, client); err != nil {
		return RoleOptionList{}, err
	}
	var out RoleOptionList
	err := db.ListRead(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		by, err := s.currentGiver(ctx, tx, caller, companyID)
		if err != nil {
			return err
		}
		out.Items, err = companyRoleOptions(ctx, tx, companyID, query, beyond(permission.Company, by.mayMoveCompanyKeys))
		return err
	}))
	return out, err
}

// GroupRoleOptions offers the Group roles that the caller may give (BR19), without the system role. Errors:
// rate_limited, unavailable.
func (s *Service) GroupRoleOptions(ctx context.Context, caller actor.Actor, query OptionQuery, client netip.Addr) (RoleOptionList, error) {
	if err := s.countOptions(ctx, "group-role-options", caller, client); err != nil {
		return RoleOptionList{}, err
	}
	var out RoleOptionList
	err := db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) error {
		by, err := s.currentGiver(ctx, tx, caller, uuid.Nil())
		if err != nil {
			return err
		}
		out.Items, err = groupRoleOptions(ctx, tx, query, beyond(permission.Group, by.mayMoveGroupKeys))
		return err
	})
	return out, err
}

func (s *Service) countOptions(ctx context.Context, operation string, caller actor.Actor, client netip.Addr) error {
	account := s.limiter.NewKey(operation+"-account", caller.AccountID.String())
	if err := s.limiter.Allow(ctx, account, optionsPerAccount, optionsWindow); err != nil {
		return err
	}
	address := s.limiter.NewKey(operation+"-address", ratelimit.ClientBucket(client))
	return s.limiter.Allow(ctx, address, optionsPerAddress, optionsWindow)
}
