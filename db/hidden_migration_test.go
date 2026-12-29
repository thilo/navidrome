package db_test

import (
	"database/sql"
	"strconv"

	"github.com/pressly/goose/v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Earlier builds of the hidden-flag fork used other migration versions; every one of their
// databases must migrate to the current schema.
var _ = Describe("hidden flag migration", func() {
	const lastUpstream = 20260922230428
	hasCol := func(d *sql.DB, table string) bool {
		var n int
		Expect(d.QueryRowContext(GinkgoT().Context(), "SELECT count(*) FROM pragma_table_info(?) WHERE name = 'hidden'", table).Scan(&n)).To(Succeed())
		return n > 0
	}
	exec := func(d *sql.DB, stmts ...string) {
		for _, s := range stmts {
			_, err := d.ExecContext(GinkgoT().Context(), s)
			Expect(err).ToNot(HaveOccurred(), s)
		}
	}
	globalColumns := []string{
		"ALTER TABLE album ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE",
		"ALTER TABLE media_file ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE",
	}
	record := func(version int64) string {
		return "INSERT INTO goose_db_version (version_id, is_applied) VALUES (" + strconv.FormatInt(version, 10) + ", 1)"
	}

	DescribeTable("migrates",
		func(setup func(d *sql.DB)) {
			ctx := GinkgoT().Context()
			d := newDB(ctx, lastUpstream)
			setup(d)
			Expect(goose.UpContext(ctx, d, "migrations", goose.WithAllowMissing())).To(Succeed())
			Expect(hasCol(d, "annotation")).To(BeTrue())
			Expect(hasCol(d, "album")).To(BeFalse())
			Expect(hasCol(d, "media_file")).To(BeFalse())
		},
		Entry("a database without any hidden flag", func(d *sql.DB) {}),
		Entry("a database from the first build (global columns, version 20261119000000)", func(d *sql.DB) {
			exec(d, append(globalColumns, record(20261119000000))...)
		}),
		Entry("a database from the second build (global columns, version 20260922230429)", func(d *sql.DB) {
			exec(d, append(globalColumns, record(20260922230429))...)
		}),
		Entry("a database from the third build (annotation column, version 20260922230429)", func(d *sql.DB) {
			exec(d, "ALTER TABLE annotation ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE", record(20260922230429))
		}),
	)

	It("keeps the hidden flags when newer upstream migrations run", func() {
		ctx := GinkgoT().Context()
		d := newDB(ctx, 20261120000000)
		exec(d, "PRAGMA foreign_keys = OFF",
			"INSERT INTO annotation (user_id, item_id, item_type, hidden) VALUES ('u', 'a', 'album', TRUE)")
		Expect(goose.UpContext(ctx, d, "migrations", goose.WithAllowMissing())).To(Succeed())
		var hidden bool
		Expect(d.QueryRowContext(GinkgoT().Context(), "SELECT hidden FROM annotation WHERE item_id = 'a'").Scan(&hidden)).To(Succeed())
		Expect(hidden).To(BeTrue())
	})
})
