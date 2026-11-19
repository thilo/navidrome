package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(Up20260922230430, Down20260922230430)
}

func hasColumn(ctx context.Context, tx *sql.Tx, table, column string) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info(?) WHERE name = ?", table, column).Scan(&n)
	return n > 0, err
}

// Up20260922230430 adds the per-user hidden flag to annotation and drops the global hidden columns
// that an earlier build of this fork created on album and media_file.
func Up20260922230430(ctx context.Context, tx *sql.Tx) error {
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

func Down20260922230430(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "ALTER TABLE annotation DROP COLUMN hidden")
	return err
}
