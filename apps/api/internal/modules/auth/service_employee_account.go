package auth

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
)

// The methods of this file serve the module employee (A02, ADR 0031). Each one works in the transaction of that module,
// which shows its Company, and writes its own audit entry for that Company. They check no right: the operation of the
// caller does. Before the first of them, the caller holds the lock of the system role (organization.LockSystemRole), then
// the row of the Account (LockEmployeeAccount) when it exists (docs/modules/employee/flow.md → Locks).

const (
	actionClosePlanned    = "auth.account_close_planned"
	actionCloseCancelled  = "auth.account_close_cancelled"
	actionAccountReopened = "auth.account_reopened"

	notClosedText     = "Akun ini tidak ditutup."
	closedAlreadyText = "Akun ini sudah ditutup."
)

// EmployeeFacts is what this module may know about the Employee of an Account.
type EmployeeFacts struct {
	Name string
	// Phone holds the digits for wa.me, or nil. It is personal data: only the answer of an access link shows it.
	Phone *string
	// WorksNow is false before the first day, after the last one, and between two periods.
	WorksNow bool
}

// EmployeeFactsOf reads an Employee in a transaction of its Company. Employees belong to the module employee, which
// imports this one, so internal/app passes the function (A06).
type EmployeeFactsOf func(ctx context.Context, tx pgx.Tx, companyID, employeeID uuid.UUID) (EmployeeFacts, error)

// EmployeeBinding says which Account belongs to which Employee.
type EmployeeBinding struct {
	AccountID, CompanyID, EmployeeID uuid.UUID
}

// EmployeeAccount is the Account of an Employee for the page of that Employee.
type EmployeeAccount struct {
	ID          uuid.UUID
	Username    string
	AccessState string // as in AccessStateDTO
}

// OpenEmployeeAccount makes an Account without a password for a new Employee of the Company (BR22 of employee). It makes no
// access link: HR sends one later. Errors: errNoUsername.
func (s *Service) OpenEmployeeAccount(ctx context.Context, tx pgx.Tx, caller actor.Actor, companyID uuid.UUID, name string) (uuid.UUID, error) {
	id := uuid.NewV7()
	if err := createAccount(ctx, tx, id, newPerson{name: name}); err != nil {
		return uuid.Nil(), err
	}
	caller.CompanyID = companyID // a Group admin has none, and the entry belongs to the Company of the transaction
	return id, audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionAccountAdded, EntityID: id})
}

// BindEmployee gives the Account to the Employee. The entry of the caller about the Employee is the audit of both. Errors:
// ErrAccountBound, ErrEmployeeBound, and ErrAccessRoleHeld while the Account still holds a Jabatan for access in the
// Company: it ends first (ADR 0031).
func (s *Service) BindEmployee(ctx context.Context, tx pgx.Tx, in EmployeeBinding) error {
	// Without a binding, each Jabatan of the Account in this Company is one for access.
	held, err := s.rights.CompanyRolesOf(ctx, tx, in.CompanyID, []uuid.UUID{in.AccountID})
	if err != nil {
		return err
	}
	if err := insertBinding(ctx, tx, in); err != nil {
		return err
	}
	if len(held) > 0 { // after the insert, so an Account of another Employee gets its own error
		return ErrAccessRoleHeld
	}
	return nil
}

// LockEmployeeAccount locks the Account of the Employee until the end of the transaction. The second result is false for an
// Employee without one, for example after a move to another Company.
func (s *Service) LockEmployeeAccount(ctx context.Context, tx pgx.Tx, companyID, employeeID uuid.UUID) (uuid.UUID, bool, error) {
	id, found, err := findAccountOfEmployee(ctx, tx, companyID, employeeID)
	if err != nil || !found {
		return uuid.Nil(), false, err
	}
	if _, err := lockAccount(ctx, tx, id); err != nil {
		return uuid.Nil(), false, err
	}
	// A move can have taken the Account away while this call waited (L001).
	again, found, err := findAccountOfEmployee(ctx, tx, companyID, employeeID)
	if err != nil || !found || again != id {
		return uuid.Nil(), false, err
	}
	return id, true, nil
}

// EmployeeAccounts returns the Account of each Employee. An Employee without one is missing in the answer.
func (s *Service) EmployeeAccounts(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, employeeIDs []uuid.UUID,
) (map[uuid.UUID]EmployeeAccount, error) {
	return accountsOfEmployees(ctx, tx, companyID, employeeIDs)
}

// RenameEmployeeAccount stores the new name of the Employee with the Account (organization/data.md). The same name writes
// nothing. The caller works in the Company mode. Errors: not_found.
func (s *Service) RenameEmployeeAccount(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID, name string) error {
	changed, err := renameAccount(ctx, tx, accountID, name)
	if err != nil || !changed {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionAccountChanged, EntityID: accountID, Changed: []string{"name"}})
}

// PlanAccountClose ends every session of the Account at the instant, and refuses each new one from then on (BR23 of
// employee). The job calls CloseAccount later. An end that holds at once calls CloseAccount instead. Errors: not_found, and
// invalid_state for a closed Account and for the last holder of the system role who stays (BR28).
func (s *Service) PlanAccountClose(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID, at time.Time) error {
	account, err := s.lockForClose(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if account.Closed {
		return apierror.InvalidState(closedAlreadyText)
	}
	if err := s.requireAnotherHolder(ctx, tx, accountID); err != nil {
		return err
	}
	if err := setAccountClosesAt(ctx, tx, accountID, &at); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: actionClosePlanned, EntityID: accountID, Details: map[string]any{"closes_at": at.UTC()},
	})
}

// CancelAccountClose takes a planned close back. Without one it writes nothing. Errors: not_found, and invalid_state after
// the instant: then only ReopenAccount opens the Account.
func (s *Service) CancelAccountClose(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID) error {
	account, err := s.lockForClose(ctx, tx, accountID)
	switch {
	case err != nil:
		return err
	case !account.Active:
		return apierror.InvalidState(closedAlreadyText)
	case !account.Closing:
		return nil
	}
	if err := setAccountClosesAt(ctx, tx, accountID, nil); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionCloseCancelled, EntityID: accountID})
}

// ReopenAccount opens the Account of a person who comes back, without a password: HR sends a new link. It ends everything
// that the old employment left, also when the job did not close the Account yet. The second factor stays, so a link in
// wrong hands does not open the HR app. Errors: not_found, and invalid_state for an open Account.
func (s *Service) ReopenAccount(ctx context.Context, tx pgx.Tx, caller actor.Actor, accountID uuid.UUID) error {
	account, err := s.lockForClose(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if account.Active {
		return apierror.InvalidState(notClosedText)
	}
	counts, err := endAccess(ctx, tx, caller, accountID)
	if err != nil {
		return err
	}
	if counts["links"], err = voidOpenLinks(ctx, tx, accountID); err != nil {
		return err
	}
	if err := setAccountReopened(ctx, tx, accountID); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionAccountReopened, EntityID: accountID, Details: counts})
}
