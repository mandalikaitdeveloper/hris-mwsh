// Command bootstrap makes the first holder of the system role (BR29). A person who has the database login of the
// owner runs it once on the server: bootstrap -name "Full Name" [-email name@domain].
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/modules/auth"
	"hris/api/internal/modules/organization"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv("MIGRATE_DATABASE_URL"), os.Stdout); err != nil {
		log.Fatal(err) //nolint:gocritic // the process ends, so the deferred stop is not needed
	}
}

// run writes the username and the link token to out, and nothing secret anywhere else.
func run(ctx context.Context, args []string, url string, out io.Writer) error {
	flags := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	name := flags.String("name", "", "nama lengkap pemegang pertama (wajib)")
	email := flags.String("email", "", "alamat email (opsional)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	// Without quotes only the first word is the name, and the command cannot run a second time.
	if flags.NArg() > 0 {
		return errors.New("ada argumen berlebih; apit nama lengkap dengan tanda kutip")
	}
	if url == "" {
		return errors.New("MIGRATE_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return errors.New("MIGRATE_DATABASE_URL is not valid") // the cause can quote the password
	}
	defer pool.Close()
	holder, err := auth.New(auth.Deps{Organization: organization.New(organization.Deps{})}).GiveFirstSystemRole(ctx, pool, *name, *email)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Nama pengguna: %s\nToken tautan aktivasi: %s\nToken hanya tampil sekali dan berlaku 24 jam.\n",
		strings.ToUpper(holder.Username), holder.Token)
	return err
}
