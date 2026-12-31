package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

const (
	actionSystemRoleGiven = "auth.system_role_given"

	// The limits of the columns display_name and email.
	maxNameLength  = 200
	maxEmailLength = 254
)

// The command prints these to the person who runs it, so they are Indonesian.
var (
	errSystemRoleTaken = errors.New("peran Administrator Sistem sudah pernah dipegang; tidak ada yang diubah")
	errBadHolderName   = errors.New("nama wajib diisi, paling banyak 200 karakter")
	errBadHolderEmail  = errors.New("alamat email tidak valid")
)

// FirstHolder is what cmd/bootstrap prints once. The token is nowhere else.
type FirstHolder struct {
	Username string
	Token    string
}

// GiveFirstSystemRole makes the first holder of the system role: an Account without a password, the role, and an
// activation link, in one transaction (BR29). It works only while no Account ever held the role. No operation of
// the API calls it: owner is a pool of the role that owns the tables, which only a person on the server has.
// email may be empty.
func (s *Service) GiveFirstSystemRole(ctx context.Context, owner *pgxpool.Pool, name, email string) (FirstHolder, error) {
	name, address, err := holderInput(name, email)
	if err != nil {
		return FirstHolder{}, err
	}
	var holder FirstHolder
	err = db.InTx(ctx, owner, func(ctx context.Context, tx pgx.Tx) (err error) {
		holder, err = giveFirstSystemRole(ctx, tx, name, address)
		return err
	})
	if err != nil {
		return FirstHolder{}, err
	}
	return holder, nil
}

// HashSeedPassword gives cmd/seed the stored form of the password of its invented people, so they sign in as
// every other Account does. No operation of the API calls it. Errors: the context ended.
func (s *Service) HashSeedPassword(ctx context.Context, password string) (string, error) {
	return s.passwords.hash(ctx, password)
}

// holderInput returns the trimmed name and the email in small letters (BR3), or nil without one.
func holderInput(name, email string) (string, *string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return "", nil, errBadHolderName
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return name, nil, nil
	}
	// The parser also takes "Name <a@b>", so the address must be the whole text.
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || utf8.RuneCountInString(email) > maxEmailLength {
		return "", nil, errBadHolderEmail
	}
	return name, &email, nil
}

func giveFirstSystemRole(ctx context.Context, tx pgx.Tx, name string, email *string) (FirstHolder, error) {
	role, err := lockSystemRole(ctx, tx)
	if err != nil {
		return FirstHolder{}, err
	}
	if role.FirstHeldAt != nil {
		return FirstHolder{}, errSystemRoleTaken
	}
	if err := setSystemRoleFirstHeld(ctx, tx, role.ID); err != nil {
		return FirstHolder{}, err
	}
	taken, err := takenUsernames(ctx, tx)
	if err != nil {
		return FirstHolder{}, err
	}
	username, ok := newUsername(name, func(candidate string) bool { return taken[candidate] })
	if !ok {
		return FirstHolder{}, errors.New("every username is taken")
	}
	id := uuid.NewV7()
	err = insertAccount(ctx, tx, store.InsertAccountParams{ID: id, Username: username, Email: email, DisplayName: name})
	if err != nil {
		return FirstHolder{}, err
	}
	if err := insertGroupRole(ctx, tx, id, role.ID); err != nil {
		return FirstHolder{}, err
	}
	system := actor.System(uuid.Nil())
	err = audit.Record(ctx, tx, audit.Entry{
		Actor: system, Action: actionSystemRoleGiven, EntityID: id, Details: map[string]any{"role_id": role.ID},
	})
	if err != nil {
		return FirstHolder{}, err
	}
	link, err := newAccessLink(ctx, tx, system, id, signInAccount{ID: id, Active: true})
	if err != nil {
		return FirstHolder{}, err
	}
	return FirstHolder{Username: username, Token: link.Token}, nil
}
