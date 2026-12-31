package auth

import (
	"context"
	"log/slog"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/ratelimit"
)

const (
	actionLinkIssued    = "auth.link_issued"
	actionLinkVoided    = "auth.link_voided"
	actionLinkRedeemed  = "auth.link_redeemed"
	actionSessionsEnded = "auth.sessions_ended"

	purposeActivate = "activate"
	purposeReset    = "reset"

	stateNoPassword = "no_password"
	stateActive     = "active"
	stateClosed     = "closed"
)

// AccessState describes the access of another Account. It never holds a link (BR15). It changes nothing, so it
// asks only that the target belongs to the Company of the caller. Errors: errAccountNotFound.
func (s *Service) AccessState(ctx context.Context, caller actor.Actor, targetID uuid.UUID) (AccessStateDTO, error) {
	var result AccessStateDTO
	err := s.onTarget(ctx, caller, targetID, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		result = AccessStateDTO{State: accountState(target.account)}
		link, err := findOpenLink(ctx, tx, targetID)
		if err != nil || link == nil {
			return err
		}
		result.LinkPurpose, result.LinkExpiresAt = &link.Purpose, &link.ExpiresAt
		return nil
	})
	if err != nil {
		return AccessStateDTO{}, err
	}
	return result, nil
}

func accountState(account signInAccount) string {
	status := stateClosed
	if account.Active {
		status = accountActive
	}
	return stateOf(status, account.Hash != "")
}

// stateOf is the state for a read that leaves the hash in the database.
func stateOf(status string, hasPassword bool) string {
	switch {
	case status != accountActive:
		return stateClosed
	case !hasPassword:
		return stateNoPassword
	default:
		return stateActive
	}
}

// IssueAccessLink voids each open link and makes a new one (BR13). The token is in this answer only. In the Group mode a
// person with a right in some Company needs a second right of the caller (mayOpen). Errors: errAccountNotFound,
// errAccountClosed, and permission_denied.
func (s *Service) IssueAccessLink(ctx context.Context, caller actor.Actor, targetID uuid.UUID) (AccessLinkDTO, error) {
	var result AccessLinkDTO
	var bound *store.GetBoundEmployeeRow
	plan := targetPlan{caller: caller, accountID: targetID, shown: caller.CompanyID, opensAccount: true}
	err := s.changePlanned(ctx, plan, func(ctx context.Context, tx pgx.Tx, target accessTarget) (err error) {
		bound = target.employee
		result, err = newAccessLink(ctx, tx, caller, targetID, target.account)
		return err
	})
	if err != nil {
		return AccessLinkDTO{}, err
	}
	if bound != nil {
		result.Phone = s.phoneForLink(ctx, targetID, *bound)
	}
	return result, nil
}

// phoneForLink reads the phone after the commit, in the Company of the Employee: the Group has no Company in the
// transaction of the link. The answer is the only place of the token, so a failure does not fail it (C07). It gives
// no phone and a log line, and HR sends the link another way.
func (s *Service) phoneForLink(ctx context.Context, targetID uuid.UUID, bound store.GetBoundEmployeeRow) *string {
	var phone *string
	err := db.InCompany(ctx, s.pool, bound.CompanyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		phone, err = s.employees.Phone(ctx, tx, bound.CompanyID, bound.EmployeeID)
		return err
	})
	if err != nil {
		slog.ErrorContext(ctx, "phone of the access link not read",
			"request_id", apierror.RequestID(ctx), "account_id", targetID.String(), "error", err)
		return nil
	}
	return phone
}

func newAccessLink(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, targetID uuid.UUID, account signInAccount,
) (AccessLinkDTO, error) {
	if !account.Active {
		return AccessLinkDTO{}, errAccountClosed
	}
	if _, err := voidOpenLinks(ctx, tx, targetID); err != nil {
		return AccessLinkDTO{}, err
	}
	purpose, lifetime := purposeReset, resetLinkLife
	if account.Hash == "" {
		purpose, lifetime = purposeActivate, activationLinkLife
	}
	token, hash := newToken()
	id := uuid.NewV7()
	expiresAt, err := insertAccessLink(ctx, tx, store.InsertAccessLinkParams{
		ID: id, AccountID: targetID, TokenHash: hash, Purpose: purpose, LifetimeMinutes: int32(lifetime / time.Minute),
	})
	if err != nil {
		return AccessLinkDTO{}, err
	}
	err = audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: actionLinkIssued, EntityID: id,
		Details: map[string]any{"account_id": targetID, "purpose": purpose},
	})
	return AccessLinkDTO{Token: token, Purpose: purpose, ExpiresAt: expiresAt}, err
}

// VoidAccessLink ends the link that still works. Errors: errAccountNotFound, errNoOpenLink, and
// permission_denied.
func (s *Service) VoidAccessLink(ctx context.Context, caller actor.Actor, targetID uuid.UUID) error {
	return s.changeTarget(ctx, caller, targetID, func(ctx context.Context, tx pgx.Tx, _ accessTarget) error {
		id, err := voidLiveLink(ctx, tx, targetID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: actionLinkVoided, EntityID: id, Details: map[string]any{"account_id": targetID},
		})
	})
}

// EndAccountSessions ends every session of both apps and removes the trusted devices. An Account without them is
// no error. Errors: errAccountNotFound and permission_denied.
func (s *Service) EndAccountSessions(ctx context.Context, caller actor.Actor, targetID uuid.UUID) error {
	return s.changeTarget(ctx, caller, targetID, func(ctx context.Context, tx pgx.Tx, _ accessTarget) error {
		counts, err := endAccess(ctx, tx, caller, targetID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: actionSessionsEnded, EntityID: targetID, Details: counts,
		})
	})
}

// RedeemAccessLink sets the password with a link and signs nobody in (BR14). client is the address of the person.
// Errors: errLinkDead, a passwordError, and rate_limited or unavailable of the limit (S15).
func (s *Service) RedeemAccessLink(ctx context.Context, in RedeemLinkInput, client netip.Addr) error {
	key := s.limiter.NewKey("redeem-link", ratelimit.ClientBucket(client))
	if err := s.limiter.Allow(ctx, key, redeemAttempts, redeemWindow); err != nil {
		return err
	}
	tokenHash, password := hashToken(string(in.Token)), string(in.Password)
	var link redeemable
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		link, err = findRedeemableLink(ctx, tx, tokenHash)
		return err
	})
	if err != nil {
		return err
	}
	names, err := s.passwordNames(ctx, link.AccountID)
	if err != nil {
		return err
	}
	if err := newPasswordError(password, link.Factors, names); err != nil {
		return err
	}
	// Before the transaction: a hash takes long, and the lock of the Account row would wait for it.
	passwordHash, err := s.passwords.hash(ctx, password)
	if err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		// The factor may have changed since the first check; the names are the ones of that check.
		check := func(has factors) error { return newPasswordError(password, has, names) }
		return usePasswordLink(ctx, tx, link.AccountID, tokenHash, check, passwordHash)
	})
}

// usePasswordLink reads the link again under the lock of the Account: another redeem, a void, a close, or a change
// of the second factor that ran first is seen here (D14).
func usePasswordLink(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, tokenHash []byte, check func(factors) error, passwordHash string) error {
	if _, err := lockAccount(ctx, tx, accountID); err != nil {
		return err
	}
	link, err := findRedeemableLink(ctx, tx, tokenHash)
	if err != nil {
		return err
	}
	if err := check(link.Factors); err != nil {
		return err
	}
	if err := useAccessLink(ctx, tx, link.ID); err != nil {
		return err
	}
	if err := setPasswordHash(ctx, tx, accountID, passwordHash); err != nil {
		return err
	}
	person := actor.Actor{AccountID: accountID}
	counts, err := endAccess(ctx, tx, person, accountID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: person, Action: actionLinkRedeemed, EntityID: link.ID, Details: counts,
	})
}
