package persistence

import (
	"fmt"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
)

// includeHiddenMarker is the filter result of include_hidden=true. It matches every row and is
// detected by applyHidden, which would otherwise exclude hidden rows.
type includeHiddenMarker struct{}

func (includeHiddenMarker) ToSql() (string, []any, error) { return "1=1", nil, nil }

func includeHiddenFilter(_ string, value any) Sqlizer {
	if fmt.Sprint(value) == "true" {
		return includeHiddenMarker{}
	}
	return nil
}

func hasIncludeHidden(f Sqlizer) bool {
	switch f := f.(type) {
	case includeHiddenMarker:
		return true
	case And:
		for _, s := range f {
			if hasIncludeHidden(s) {
				return true
			}
		}
	}
	return false
}

// applyHidden excludes hidden rows from queries of the repository's own table.
func (r sqlRepository) applyHidden(sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	return r.applyHiddenFor(r.tableName, sq, options...)
}

// applyHiddenFor excludes hidden rows of table from queries of client requests (contexts marked by
// model.WithHideHidden), unless the query carries an include_hidden filter. Other contexts, such
// as the scanner's, see every row. A song is hidden by its own flag or by its album's.
func (r sqlRepository) applyHiddenFor(table string, sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	if !model.HideHidden(r.ctx) {
		return sq
	}
	if len(options) > 0 && hasIncludeHidden(options[0].Filters) {
		return sq
	}
	sq = sq.Where(Eq{table + ".hidden": false})
	if table == "media_file" {
		sq = sq.Where(Expr("media_file.album_id NOT IN (SELECT id FROM album WHERE hidden = true)"))
	}
	return sq
}

func (r *mediaFileRepository) SetHidden(hidden bool, ids ...string) error {
	_, err := r.executeSQL(Update(r.tableName).Set("hidden", hidden).Where(Eq{"id": ids}))
	return err
}

func (r *albumRepository) SetHidden(hidden bool, ids ...string) error {
	_, err := r.executeSQL(Update(r.tableName).Set("hidden", hidden).Where(Eq{"id": ids}))
	return err
}
