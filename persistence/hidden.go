package persistence

import (
	"context"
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
func (r sqlRepository) applyHidden(ctx context.Context, sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	return r.applyHiddenFor(ctx, r.tableName, sq, options...)
}

// hiddenUser returns the ID of the user whose hidden items to exclude, and false when the query
// is not filtered: other contexts than client requests (model.WithHideHidden), such as the
// scanner's, and queries with an include_hidden filter.
func (r sqlRepository) hiddenUser(ctx context.Context, options []model.QueryOptions) (string, bool) {
	userID := loggedUser(ctx).ID
	if !model.HideHidden(ctx) || userID == invalidUserId {
		return "", false
	}
	if len(options) > 0 && hasIncludeHidden(options[0].Filters) {
		return "", false
	}
	return userID, true
}

// applyHiddenFor excludes from queries of table the rows the logged-in user has hidden. A song is
// hidden by its own flag or its album's.
func (r sqlRepository) applyHiddenFor(ctx context.Context, table string, sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	userID, ok := r.hiddenUser(ctx, options)
	if !ok {
		return sq
	}
	if table == "media_file" {
		return sq.Where(Expr("NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
			" AND ((ah.item_type = 'media_file' AND ah.item_id = media_file.id)"+
			" OR (ah.item_type = 'album' AND ah.item_id = media_file.album_id)))", userID))
	}
	if table == "artist" {
		return sq.Where(Expr("NOT "+artistAllAlbumsHiddenSQL, userID, userID))
	}
	// album: the only other table
	return sq.Where(Expr("NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden"+
		" AND ah.item_type = 'album' AND ah.item_id = album.id) AND NOT "+allSongsHiddenSQL, userID, userID))
}

// applyHiddenArtists is applyHidden for artist queries grouped by artist. The condition is in
// HAVING, so every library_artist row still feeds the stats of the artist, and the artist stays
// listed when any of its rows passes.
func (r sqlRepository) applyHiddenArtists(ctx context.Context, sq SelectBuilder, options ...model.QueryOptions) SelectBuilder {
	userID, ok := r.hiddenUser(ctx, options)
	if !ok {
		return sq
	}
	return sq.Having(Expr("max(NOT "+artistAllAlbumsHiddenSQL+") = 1", userID, userID))
}

// applyHiddenRowids applies the hidden rule to Phase 1 of a search, which picks the rowid page: a
// page picked before the rule would lose hidden rows afterwards and come back short. Artists are
// judged over the libraries the user can access, as the grouped artist query is.
func (r sqlRepository) applyHiddenRowids(ctx context.Context, sq SelectBuilder, options model.QueryOptions) SelectBuilder {
	if r.tableName != "artist" {
		return r.applyHiddenFor(ctx, r.tableName, sq, options)
	}
	userID, ok := r.hiddenUser(ctx, []model.QueryOptions{options})
	if !ok {
		return sq
	}
	var args []any
	libraries := ""
	if user := loggedUser(ctx); !user.IsAdmin {
		libraries = " AND library_artist.library_id IN (SELECT library_id FROM user_library WHERE user_id = ?)"
		args = append(args, user.ID)
	}
	args = append(args, userID, userID)
	// LIMIT 1 keeps SQLite from flattening the EXISTS into a fan-out join (see artistLibraryFilter).
	return sq.Where(Expr("EXISTS (SELECT 1 FROM library_artist WHERE library_artist.artist_id = artist.id"+
		libraries+" AND NOT "+artistAllAlbumsHiddenSQL+" LIMIT 1)", args...))
}

// allSongsHiddenSQL is true for an album that has songs, none of them visible to the user (one
// argument: the user ID). Such an album counts as hidden.
const allSongsHiddenSQL = "(EXISTS (SELECT 1 FROM media_file ms WHERE ms.album_id = album.id)" +
	" AND NOT EXISTS (SELECT 1 FROM media_file mv WHERE mv.album_id = album.id AND NOT EXISTS" +
	" (SELECT 1 FROM annotation ap WHERE ap.user_id = ? AND ap.hidden AND ap.item_type = 'media_file' AND ap.item_id = mv.id)))"

// artistAllAlbumsHiddenSQL is true for an artist that has albums, none of them visible to the user
// (two arguments: the user ID, twice). The albums are those getArtist lists: by album artist or
// artist role. The check runs once per library_artist row, so each library is judged by its own
// albums, and the library filters of the query decide which libraries count; the artist stays
// listed when any of those rows passes. Such an artist is left out of artist lists and searches.
const artistAllAlbumsHiddenSQL = "(EXISTS (SELECT 1 FROM album_artists aa JOIN album ON album.id = aa.album_id" +
	" WHERE aa.artist_id = artist.id AND aa.role IN ('albumartist', 'artist')" +
	" AND album.library_id = library_artist.library_id)" +
	" AND NOT EXISTS (SELECT 1 FROM album_artists aa JOIN album ON album.id = aa.album_id" +
	" WHERE aa.artist_id = artist.id AND aa.role IN ('albumartist', 'artist')" +
	" AND album.library_id = library_artist.library_id" +
	" AND NOT EXISTS (SELECT 1 FROM annotation ah WHERE ah.user_id = ? AND ah.hidden" +
	" AND ah.item_type = 'album' AND ah.item_id = album.id) AND NOT " + allSongsHiddenSQL + "))"

// hiddenColumn is the hidden field of a record: the user's own flag, and for an album also having
// all its songs hidden.
func (r sqlRepository) hiddenColumn(userID string) Sqlizer {
	if r.tableName == "album" {
		return Expr("(coalesce(annotation.hidden, 0) OR "+allSongsHiddenSQL+") AS hidden", userID)
	}
	return Expr("coalesce(annotation.hidden, 0) AS hidden")
}

// albumHiddenColumn tells whether the logged-in user has hidden the album of the song in mf.
func (r sqlRepository) albumHiddenColumn(ctx context.Context, sq SelectBuilder, mf string) SelectBuilder {
	userID := loggedUser(ctx).ID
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
func (r sqlRepository) SetHidden(ctx context.Context, hidden bool, ids ...string) error {
	return r.annUpsert(ctx, map[string]any{"hidden": hidden}, ids...)
}

// SetHidden stores the flag. Unhiding an album whose songs are all hidden also unhides the songs,
// otherwise the album would stay hidden.
func (r *albumRepository) SetHidden(ctx context.Context, hidden bool, ids ...string) error {
	if !hidden {
		userID := loggedUser(ctx).ID
		songs, args, err := Select("mf.id").From("media_file mf").Join("album ON album.id = mf.album_id").
			Where(Eq{"album.id": ids}).Where(Expr(allSongsHiddenSQL, userID)).ToSql()
		if err != nil {
			return err
		}
		upd := Update("annotation").Set("hidden", false).Where(Eq{"user_id": userID, "item_type": "media_file"}).
			Where(Expr("item_id IN ("+songs+")", args...))
		if _, err := r.executeSQL(ctx, upd); err != nil {
			return err
		}
	}
	return r.sqlRepository.SetHidden(ctx, hidden, ids...)
}
