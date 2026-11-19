package persistence

import (
	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
)

// includeHiddenMarker is the filter result of include_hidden=true. It matches every row and is
// detected by applyHidden, which would otherwise exclude hidden rows.
type includeHiddenMarker struct{}

func (includeHiddenMarker) ToSql() (string, []any, error) { return "1=1", nil, nil }

func includeHiddenFilter(_ string, value any) Sqlizer {
	if v, ok := value.(string); ok && v == "true" {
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

// applyHidden excludes hidden rows from user-facing queries, unless the request opted in through
// the context (Subsonic includeHidden) or an include_hidden filter. Headless contexts (scanner)
// always see every row.
func (r sqlRepository) applyHidden(sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	if model.IncludeHidden(r.ctx) || loggedUser(r.ctx).ID == invalidUserId {
		return sq
	}
	if len(options) > 0 && hasIncludeHidden(options[0].Filters) {
		return sq
	}
	return sq.Where(Eq{r.tableName + ".hidden": false})
}

func (r *mediaFileRepository) SetHidden(hidden bool, ids ...string) error {
	_, err := r.executeSQL(Update(r.tableName).Set("hidden", hidden).Where(Eq{"id": ids}))
	return err
}

// SetHidden also applies the flag to the tracks of each album.
func (r *albumRepository) SetHidden(hidden bool, ids ...string) error {
	if _, err := r.executeSQL(Update(r.tableName).Set("hidden", hidden).Where(Eq{"id": ids})); err != nil {
		return err
	}
	_, err := r.executeSQL(Update("media_file").Set("hidden", hidden).Where(Eq{"album_id": ids}))
	return err
}
