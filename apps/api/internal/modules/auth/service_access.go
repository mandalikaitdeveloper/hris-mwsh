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
		// A link whose person gained a right opens nothing. A read changes nothing, so its void waits for the redeem.
		if err != nil || link == nil || target.held.exceeds(link.Rights) {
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
		result, err = newAccessLink(ctx, tx, caller, target.account, target.held)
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

// newAccessLink stores the present rights of the person with the link. The caller holds the lock of the Account or has
// just made it.
func newAccessLink(
	ctx context.Context, tx pgx.Tx, caller actor.Actor, account signInAccount, held linkRights,
) (AccessLinkDTO, error) {
	if !account.Active {
		return AccessLinkDTO{}, errAccountClosed
	}
	if _, err := voidOpenLinks(ctx, tx, account.ID); err != nil {
		return AccessLinkDTO{}, err
	}
	purpose, lifetime := purposeReset, resetLinkLife
	if account.Hash == "" {
		purpose, lifetime = purposeActivate, activationLinkLife
	}
	token, hash := newToken()
	id := uuid.NewV7()
	expiresAt, err := insertAccessLink(ctx, tx, store.InsertAccessLinkParams{
		ID: id, AccountID: account.ID, TokenHash: hash, Purpose: purpose, LifetimeMinutes: int32(lifetime / time.Minute),
	}, held)
	if err != nil {
		return AccessLinkDTO{}, err
	}
	err = audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: actionLinkIssued, EntityID: id,
		Details: map[string]any{"account_id": account.ID, "purpose": purpose},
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
	link, outgrown, err := s.readLink(ctx, tokenHash)
	if err != nil {
		return err
	}
	if outgrown {
		// Before the check of the password, whose answer is only for the holder of a live link.
		return s.onLockedLink(ctx, link.AccountID, tokenHash, func(context.Context, pgx.Tx, redeemable) error { return errLinkDead })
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
	return s.onLockedLink(ctx, link.AccountID, tokenHash, func(ctx context.Context, tx pgx.Tx, link redeemable) error {
		// The factor may have changed since the first check; the names are the ones of that check.
		if err := newPasswordError(password, link.Factors, names); err != nil {
			return err
		}
		return usePasswordLink(ctx, tx, link, passwordHash)
	})
}

// readLink finds a link that still works, without a lock. outgrown is true when its person gained a right since the
// issue. Errors: errLinkDead.
func (s *Service) readLink(ctx context.Context, tokenHash []byte) (link redeemable, outgrown bool, err error) {
	err = db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		link, err = findRedeemableLink(ctx, tx, tokenHash)
		return err
	})
	if err != nil {
		return redeemable{}, false, err
	}
	err = db.InAccount(ctx, s.pool, link.AccountID, func(ctx context.Context, tx pgx.Tx) error {
		held, err := s.linkRightsOf(ctx, tx, link.AccountID)
		outgrown = held.exceeds(link.Rights)
		return err
	})
	return link, outgrown, err
}

// onLockedLink locks the Account, reads the link and the rights of the person again, and runs use: another redeem, a
// void, a close, a gained right, or a change of the second factor that ran first is seen here (D14, L001). A link whose
// person gained a right is voided instead. Errors: errLinkDead, and the errors of use.
func (s *Service) onLockedLink(
	ctx context.Context, accountID uuid.UUID, tokenHash []byte, use func(ctx context.Context, tx pgx.Tx, link redeemable) error,
) error {
	var link redeemable
	var outgrown bool
	err := db.InAccountThenCompany(ctx, s.pool, db.Target{AccountID: accountID},
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := lockAccount(ctx, tx, accountID); err != nil {
				return err
			}
			var err error
			if link, err = findRedeemableLink(ctx, tx, tokenHash); err != nil {
				return err
			}
			held, err := s.linkRightsOf(ctx, tx, accountID)
			outgrown = held.exceeds(link.Rights)
			return err
		},
		func(ctx context.Context, tx pgx.Tx) error {
			if outgrown {
				return voidOutgrownLink(ctx, tx, link)
			}
			return use(ctx, tx, link)
		})
	if err == nil && outgrown {
		return errLinkDead // after the commit: an error inside would take the void back
	}
	return err
}

// voidOutgrownLink is a change of the system: the one who opened the link proved nothing.
func voidOutgrownLink(ctx context.Context, tx pgx.Tx, link redeemable) error {
	voided, err := voidLink(ctx, tx, link.ID)
	if err != nil || !voided {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: actor.System(uuid.Nil()), Action: actionLinkVoided, EntityID: link.ID,
		Details: map[string]any{"account_id": link.AccountID, "reason": "right_gained"},
	})
}

// usePasswordLink sets the password. The caller holds the lock of the Account and has just read the link.
func usePasswordLink(ctx context.Context, tx pgx.Tx, link redeemable, passwordHash string) error {
	if err := useAccessLink(ctx, tx, link.ID); err != nil {
		return err
	}
	if err := setPasswordHash(ctx, tx, link.AccountID, passwordHash); err != nil {
		return err
	}
	person := actor.Actor{AccountID: link.AccountID}
	counts, err := endAccess(ctx, tx, person, link.AccountID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: person, Action: actionLinkRedeemed, EntityID: link.ID, Details: counts,
	})
}
