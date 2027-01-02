package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/pressly/goose/v3"
)

// A Go migration, because sqlc and the rule scan read each SQL file, and the rows are too many for them. It has the
// version between the tables of the regions and their search indexes.
const regionsVersion = 20270101010001

// The rows of one INSERT.
const regionsBatch = 10_000

// Each statement takes the codes, names, and postal codes of one level. The code of a parent is the start of the code.
// A LEFT JOIN keeps a row without a parent, so the foreign key refuses it.
const (
	insertRegencies = `INSERT INTO regencies (code, province_code, name)
		SELECT u.code, left(u.code, 2), u.name
		FROM unnest($1::text[], $2::text[], $3::text[]) AS u (code, name, postal_code)`
	insertDistricts = `INSERT INTO districts (code, regency_code, name, search)
		SELECT u.code, left(u.code, 5), u.name, to_tsvector('simple', concat_ws(' ', u.name, r.name, p.name))
		FROM unnest($1::text[], $2::text[], $3::text[]) AS u (code, name, postal_code)
		LEFT JOIN regencies r ON r.code = left(u.code, 5)
		LEFT JOIN provinces p ON p.code = r.province_code`
	insertVillages = `INSERT INTO villages (code, district_code, name, postal_code, search)
		SELECT u.code, left(u.code, 8), u.name, u.postal_code,
			to_tsvector('simple', concat_ws(' ', u.name, d.name, r.name, p.name, u.postal_code))
		FROM unnest($1::text[], $2::text[], $3::text[]) AS u (code, name, postal_code)
		LEFT JOIN districts d ON d.code = left(u.code, 8)
		LEFT JOIN regencies r ON r.code = d.regency_code
		LEFT JOIN provinces p ON p.code = r.province_code`
)

// regionLevel holds the rows of one level as the arrays of its statement.
type regionLevel struct{ codes, names, postalCodes []string }

func regionsMigration() *goose.Migration {
	return goose.NewGoMigration(regionsVersion,
		&goose.GoFunc{RunTx: loadRegions},
		&goose.GoFunc{RunTx: deleteRegions})
}

// readRegions splits regions.tsv (code, name, postal code) by level. The length of a code gives its level.
func readRegions() (regencies, districts, villages regionLevel, err error) {
	content, err := Files.ReadFile("regions.tsv")
	if err != nil {
		return regencies, districts, villages, err
	}
	for line := range strings.Lines(string(content)) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(fields) != 3 {
			return regencies, districts, villages, fmt.Errorf("regions.tsv: not three fields: %q", line)
		}
		var level *regionLevel
		switch len(fields[0]) {
		case len("11.01"):
			level = &regencies
		case len("11.01.01"):
			level = &districts
		case len("11.01.01.2001"):
			level = &villages
		default:
			return regencies, districts, villages, fmt.Errorf("regions.tsv: code of no level: %q", fields[0])
		}
		level.codes = append(level.codes, fields[0])
		level.names = append(level.names, fields[1])
		level.postalCodes = append(level.postalCodes, fields[2])
	}
	return regencies, districts, villages, nil
}

func loadRegions(ctx context.Context, tx *sql.Tx) error {
	regencies, districts, villages, err := readRegions()
	if err != nil {
		return err
	}
	// Parents first.
	for _, step := range []struct {
		statement string
		level     regionLevel
	}{{insertRegencies, regencies}, {insertDistricts, districts}, {insertVillages, villages}} {
		if err := insertRegions(ctx, tx, step.statement, step.level); err != nil {
			return err
		}
	}
	return nil
}

func insertRegions(ctx context.Context, tx *sql.Tx, statement string, level regionLevel) error {
	start := 0
	for codes := range slices.Chunk(level.codes, regionsBatch) {
		end := start + len(codes)
		if _, err := tx.ExecContext(ctx, statement, codes, level.names[start:end], level.postalCodes[start:end]); err != nil {
			return fmt.Errorf("load regions from %s: %w", codes[0], err)
		}
		start = end
	}
	return nil
}

// Only a migration changes the regions, so the tables hold exactly the rows of the load.
func deleteRegions(ctx context.Context, tx *sql.Tx) error {
	for _, statement := range []string{`DELETE FROM villages`, `DELETE FROM districts`, `DELETE FROM regencies`} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
