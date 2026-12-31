// Command seed fills a local database with invented people, to try the screens and for the UAT. It runs with the
// owner role, as cmd/bootstrap does: seed [-reset-access]. A second run changes nothing. -reset-access gives the
// seed people the first password again and removes what they set up to sign in.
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
	"text/tabwriter"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Only the databases of this product start with it. The machine holds others that belong to other work.
const databasePrefix = "hris_core_"

// The command prints these to the person who runs it, so they are Indonesian.
var (
	errNotLocal       = errors.New("database bukan di komputer ini; seed hanya untuk database lokal")
	errNotOurDatabase = errors.New("nama database harus diawali " + databasePrefix + "; tidak ada yang diubah")
	errForeignData    = errors.New("database berisi Account, Employee, atau Company yang bukan buatan seed; tidak ada yang diubah")
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv("MIGRATE_DATABASE_URL"), os.Stdout); err != nil {
		log.Fatal(err) //nolint:gocritic // the process ends, so the deferred stop is not needed
	}
}

func run(ctx context.Context, args []string, url string, out io.Writer) error {
	flags := flag.NewFlagSet("seed", flag.ContinueOnError)
	resetAccess := flags.Bool("reset-access", false,
		"kembalikan kata sandi awal orang seed dan hapus faktor kedua, perangkat, tautan, dan sesinya")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New("ada argumen berlebih")
	}
	if url == "" {
		return errors.New("MIGRATE_DATABASE_URL is not set")
	}
	config, err := localConfig(url)
	if err != nil {
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("open pool: %w", err)
	}
	defer pool.Close()
	if err := seed(ctx, pool, *resetAccess); err != nil {
		return err
	}
	return printPeople(out)
}

// localConfig refuses every database but one of ours on this computer, before a connection opens. It reads the
// parsed config, so a host parameter, a fallback host, and PGHOST are all checked.
func localConfig(url string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("MIGRATE_DATABASE_URL is not valid") // the cause can quote the password
	}
	hosts := []string{config.ConnConfig.Host}
	for _, fallback := range config.ConnConfig.Fallbacks {
		hosts = append(hosts, fallback.Host)
	}
	for _, host := range hosts {
		// A path is the folder of a unix socket.
		if host != "localhost" && host != "127.0.0.1" && host != "::1" && !strings.HasPrefix(host, "/") {
			return nil, errNotLocal
		}
	}
	if !strings.HasPrefix(config.ConnConfig.Database, databasePrefix) {
		return nil, errNotOurDatabase
	}
	return config, nil
}

// printPeople shows how to sign in. The password is no secret: the database is local and the people are invented.
func printPeople(out io.Writer) error {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	// A tabwriter keeps the text until Flush, which returns the error of a write.
	_, _ = fmt.Fprintln(table, "Nama pengguna\tNama\tPeran\tPerusahaan\tKaryawan\tAkun")
	for _, person := range seedPeople {
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\n",
			strings.ToUpper(person.username()), person.name, person.roleName(), person.roleCompanies(), person.employeeCompany(), person.stateName())
	}
	_, _ = fmt.Fprintf(table, "\nKata sandi awal setiap orang yang memilikinya: %s\n", firstPassword)
	return table.Flush()
}
