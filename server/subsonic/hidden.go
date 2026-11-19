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
	n, err := ds.Album(ctx).CountAll(model.QueryOptions{Filters: squirrel.Eq{"album.id": id}})
	return err == nil && n == 0
}

func isHiddenSong(ctx context.Context, ds model.DataStore, id string) bool {
	n, err := ds.MediaFile(ctx).CountAll(model.QueryOptions{Filters: squirrel.Eq{"media_file.id": id}})
	return err == nil && n == 0
}
