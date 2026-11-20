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
	sq = sq.Where(Expr("NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
		" AND ah.item_type = ? AND ah.item_id = "+table+".id)", userID, table))
	if table == "album" {
		sq = sq.Where(Expr("NOT "+allSongsHiddenSQL, userID))
	}
	return sq
}

// allSongsHiddenSQL is true for an album that has songs, none of them visible to the user (one
// argument: the user ID). Such an album counts as hidden.
const allSongsHiddenSQL = "(EXISTS (SELECT 1 FROM media_file ms WHERE ms.album_id = album.id)" +
	" AND NOT EXISTS (SELECT 1 FROM media_file mv WHERE mv.album_id = album.id AND NOT EXISTS" +
	" (SELECT 1 FROM annotation ap WHERE ap.user_id = ? AND ap.hidden AND ap.item_type = 'media_file' AND ap.item_id = mv.id)))"

// hiddenColumn is the hidden field of a record: the user's own flag, and for an album also having
// all its songs hidden.
func (r sqlRepository) hiddenColumn(userID string) Sqlizer {
	if r.tableName == "album" {
		return Expr("(coalesce(annotation.hidden, 0) OR "+allSongsHiddenSQL+") AS hidden", userID)
	}
	return Expr("coalesce(annotation.hidden, 0) AS hidden")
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

// SetHidden stores the flag. Unhiding an album whose songs are all hidden also unhides the songs,
// otherwise the album would stay hidden.
func (r *albumRepository) SetHidden(hidden bool, ids ...string) error {
	if !hidden {
		userID := loggedUser(r.ctx).ID
		for _, id := range ids {
			var res struct{ N int }
			sq := Select("count(*) AS n").From("album").Where(Eq{"album.id": id}).Where(Expr(allSongsHiddenSQL, userID))
			if err := r.queryOne(sq, &res); err != nil {
				return err
			}
			if res.N == 0 {
				continue
			}
			upd := Update("annotation").Set("hidden", false).Where(Eq{"user_id": userID, "item_type": "media_file"}).
				Where(Expr("item_id IN (SELECT id FROM media_file WHERE album_id = ?)", id))
			if _, err := r.executeSQL(upd); err != nil {
				return err
			}
		}
	}
	return r.sqlRepository.SetHidden(hidden, ids...)
}
