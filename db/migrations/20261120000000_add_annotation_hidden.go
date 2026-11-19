package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(Up20261120000000, Down20261120000000)
}

func hasColumn(ctx context.Context, tx *sql.Tx, table, column string) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info(?) WHERE name = ?", table, column).Scan(&n)
	return n > 0, err
}

// Up20261120000000 adds the per-user hidden flag to annotation and drops the global hidden columns
// that earlier builds of this fork created on album and media_file. It is idempotent because those
// builds used other migration versions, and databases may be in any of their states.
func Up20261120000000(ctx context.Context, tx *sql.Tx) error {
	if ok, err := hasColumn(ctx, tx, "annotation", "hidden"); err != nil {
		return err
	} else if !ok {
		if _, err := tx.ExecContext(ctx, "ALTER TABLE annotation ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE"); err != nil {
			return err
		}
	}
	for _, table := range []string{"album", "media_file"} {
		ok, err := hasColumn(ctx, tx, table, "hidden")
		if err != nil {
			return err
		}
		if ok {
			if _, err := tx.ExecContext(ctx, "ALTER TABLE "+table+" DROP COLUMN hidden"); err != nil {
				return err
			}
		}
	}
	return nil
}

func Down20261120000000(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "ALTER TABLE annotation DROP COLUMN hidden")
	return err
}
