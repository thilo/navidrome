package subsonic

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
)

// Get returns hidden items so that artwork and streams of already queued items keep working.
// Endpoints that describe an item (getAlbum, getSong) use these checks to treat hidden ones as
// not found.

func isHiddenAlbum(ctx context.Context, ds model.DataStore, id string) bool {
	n, err := ds.Album().CountAll(ctx, model.QueryOptions{Filters: squirrel.Eq{"album.id": id}})
	return err == nil && n == 0
}

func isHiddenSong(ctx context.Context, ds model.DataStore, id string) bool {
	n, err := ds.MediaFile().CountAll(ctx, model.QueryOptions{Filters: squirrel.Eq{"media_file.id": id}})
	return err == nil && n == 0
}

// visibleIndexesToFull maps indexes into the playlist as getPlaylist returns it, without the
// hidden songs, to indexes into the full track list.
func visibleIndexesToFull(mfs model.MediaFiles, indexes []int) []int {
	var full []int
	for i, mf := range mfs {
		if !mf.Hidden {
			full = append(full, i)
		}
	}
	res := make([]int, 0, len(indexes))
	for _, idx := range indexes {
		if idx >= 0 && idx < len(full) {
			res = append(res, full[idx])
		}
	}
	return res
}
