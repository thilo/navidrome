package persistence

import (
	"fmt"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
)

func includeHiddenFilter(_ string, value any) Sqlizer {
	if fmt.Sprint(value) == "true" {
		return model.IncludeHiddenFilter{}
	}
	return nil
}

func hasIncludeHidden(f Sqlizer) bool {
	switch f := f.(type) {
	case model.IncludeHiddenFilter:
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

// applyHidden excludes the items hidden by the logged-in user from queries of the repository's
// own table.
func (r sqlRepository) applyHidden(sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	return r.applyHiddenFor(r.tableName, sq, options...)
}

// applyHiddenFor excludes from queries of table the rows the logged-in user has hidden, for client
// requests (contexts marked by model.WithHideHidden) without an include_hidden filter. Other
// contexts, such as the scanner's, see every row. A song is hidden by its own flag or its album's.
func (r sqlRepository) applyHiddenFor(table string, sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	userID := loggedUser(r.ctx).ID
	if !model.HideHidden(r.ctx) || userID == invalidUserId {
		return sq
	}
	if len(options) > 0 && hasIncludeHidden(options[0].Filters) {
		return sq
	}
	if table == "media_file" {
		return sq.Where(Expr("NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
			" AND ((ah.item_type = 'media_file' AND ah.item_id = media_file.id)"+
			" OR (ah.item_type = 'album' AND ah.item_id = media_file.album_id)))", userID))
	}
	return sq.Where(Expr("NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
		" AND ah.item_type = ? AND ah.item_id = "+table+".id)", userID, table))
}

// albumHiddenColumn tells whether the logged-in user has hidden the album of the song in mf.
func (r sqlRepository) albumHiddenColumn(sq SelectBuilder, mf string) SelectBuilder {
	userID := loggedUser(r.ctx).ID
	if userID == invalidUserId {
		return sq
	}
	return sq.Column(Expr("EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
		" AND ah.item_type = 'album' AND ah.item_id = "+mf+".album_id) AS album_hidden", userID))
}

// withAlbumHidden makes a song of a hidden album report hidden. AlbumHidden stays set, so a client
// can tell that the flag comes from the album and cannot be changed on the song.
func withAlbumHidden(mf *model.MediaFile) *model.MediaFile {
	mf.Hidden = mf.Hidden || mf.AlbumHidden
	return mf
}

// SetHidden stores the flag in the logged-in user's annotations.
func (r sqlRepository) SetHidden(hidden bool, ids ...string) error {
	return r.annUpsert(map[string]any{"hidden": hidden}, ids...)
}
