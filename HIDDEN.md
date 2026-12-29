# Hidden flag

Users hide albums and songs for themselves. The flag is the `hidden` column of the user's
`annotation` row (like starred and rating), so one user's choice never affects another. A song
counts as hidden when its own flag or its album's flag is set; its `hidden` field reports that,
and `albumHidden` tells that the album is the reason. An album whose songs are all hidden counts as
hidden too. Unhiding an album leaves songs hidden on their own hidden, except when all its songs are
hidden: then they are unhidden with it.

Repositories exclude the requesting user's hidden items only for client requests: the native,
Subsonic and Jellyfin auth groups mark the request context (`server.FilterHidden`). Contexts
without the mark, such as the scanner's admin context, see every row.

- Native API / UI: the filter `include_hidden=true` lifts the exclusion (Include Hidden filter,
  album page song list, the song query of a hidden album's play button, missing files page).
  Subsonic and Jellyfin have no opt-in.
- Subsonic `getAlbum` and `getSong` answer "not found" for hidden items, `getPlaylist` omits hidden
  songs (its counts still include them) and `updatePlaylist` maps `songIndexToRemove` through
  the same filter. `Get` still resolves hidden items, so cover art, streaming, download and scrobbling by ID
  keep working.
- `PUT /api/song/{id}/hidden` and `PUT /api/album/{id}/hidden` take `{"hidden": true|false}` and
  write the caller's own flag; unknown IDs return 404.
- Artist lists and searches (getArtists, getIndexes, search3, native `/api/artist`) leave out an artist
  that has albums (album artist or artist role) when none is visible to the user in the libraries
  listed (the user's libraries, narrowed by a library filter); each library is judged by its own
  albums, so an artist with a visible album in another listed library stays, and its counters still
  cover every listed library. An artist without
  albums in a library stays, `include_hidden` lifts the rule, and `Get` by ID still resolves it.
- Playing: album and playlist play, shuffle, play next and queue skip hidden songs
  (`ui/src/common/skipHidden.js`). A clicked hidden song, and the songs of a hidden album, still
  play. Playlist track listings show hidden songs dimmed.

- Saved play queues and bookmarks keep hidden songs, so a directly played hidden song survives a reload.

Not covered:
- Smart playlists store their tracks when refreshed, with the hidden set of the user who triggered
  the refresh; changes show after the next refresh. Subsonic `getPlaylists` counts include hidden songs.
- Artist album and song counters are computed by the scanner and include hidden items, so a
  partly hidden artist still reports them.
- API v1 (`DevAPIv1`, off by default) does not filter hidden items: its routes do not mark the context,
  and its criteria queries (`GetAllByCriteria`, `CountByCriteria`, groups, stats) have no hidden predicate.
- Insights and Prometheus counters are unaffected (their contexts are not marked).
- Only `en.json` has the new strings.

## New files (no rebase conflicts expected)

- `db/migrations/20261120000000_add_annotation_hidden.go`: adds `annotation.hidden` and drops the
  `hidden` columns earlier builds created on `album` and `media_file`; idempotent, tested for each
  earlier state in `db/hidden_migration_test.go`. Never reuse or change a version a database may have run.
- `model/hidden.go`: context mark, `IncludeHiddenFilter`, `HiddenSetter`
- `persistence/hidden.go`, `persistence/hidden_test.go`: predicate, filter, `SetHidden`
- `scanner/scanner_hidden_test.go`: scans with a hidden track
- `server/hidden.go`: `FilterHidden` middleware
- `server/nativeapi/hidden.go`, `server/nativeapi/hidden_test.go`: PUT routes
- `server/subsonic/hidden.go`, `server/subsonic/hidden_test.go`: hidden checks for getAlbum and getSong, index mapping for updatePlaylist
- `ui/src/common/HiddenOverlay.jsx`, `HideButton.jsx`, `HideButton.test.jsx`, `skipHidden.js`,
  `skipHidden.test.js`, `useToggleHidden.jsx`, `useToggleHidden.test.jsx`

## Edits to upstream files (rebase checklist)

- `model/annotation.go`: `Hidden` field (`db:",readonly"`, so it is not an annotation join column).
- `model/mediafile.go`: computed `AlbumHidden` field (`db:",readonly"`).
- `persistence/sql_annotations.go`: `withAnnotation` selects the hidden field (`withHiddenColumn`).
- `persistence/artist_repository.go`:
  - register `include_hidden` in the artist filters (`newArtistRepository`);
  - `selectArtist`, `getAllIDs`: wrap with `applyHiddenArtists` (a HAVING, so the stats of every library
    still add up); `CountAll`: `applyHidden`;
  - `Get`: pass `model.IncludeHiddenFilter{}`.
- `persistence/album_repository.go`:
  - register `include_hidden` filter in `albumRestFilters`;
  - `selectAlbum`, `CountAll`, `getAllIDs`: wrap with `applyHidden`;
  - `Get`: add `model.IncludeHiddenFilter{}` to the id filter so a hidden item is still fetchable by id.
- `persistence/mediafile_repository.go`:
  - register `include_hidden` filter in `mediaFileRestFilters`;
  - `withMediaFileColumns`: `albumHiddenColumn`;
  - `selectMediaFile`, `CountAll`, `getAllIDs`, `GetRandom` (first pass): `applyHidden`;
  - `GetRandom` second pass and `Get`: pass `model.IncludeHiddenFilter{}`;
  - `dbMediaFile.PostScan`: a song of a hidden album reports hidden (playlist tracks scan through it too).
- `persistence/artwork_hydration.go`: `cursorByIDs` fetches its chunks with `model.IncludeHiddenFilter{}`, as
  the id pre-pass has already applied the hidden rule.
- `persistence/playlist_repository.go`: `tracksQuery` selects `hidden` and `album_hidden`.
- `persistence/playqueue_repository.go`: `loadTracks` adds `model.IncludeHiddenFilter{}`.
- `persistence/sql_search.go`: `executeTwoPhase` calls `applyHiddenRowids` in Phase 1, so a page of
  search results is filled after hidden rows are skipped (the like and MBID strategies are single
  phase and already filtered).
- `persistence/smart_playlist_repository.go`: `applyHiddenFor("media_file", ...)` on the count and select queries.
- `db/db.go`: `goose.WithAllowMissing()` on `UpContext`, so upstream migrations dated before the
  fork's still run on databases that ran it (upstream migrations do not touch `annotation.hidden`).
- `server/nativeapi/native_api.go`: `api.addHiddenRoute(r)` and `r.Use(server.FilterHidden)`.
- `server/nativeapi/missing.go`: the missing files listing sets `include_hidden`.
- `core/maintenance.go`: `getAffectedAlbumIDs` adds `model.IncludeHiddenFilter{}`.
- `server/subsonic/api.go`, `server/jellyfin/api.go`: `r.Use(server.FilterHidden)` after authentication.
- `server/subsonic/browsing.go`: `GetAlbum` and `GetSong` call `isHiddenAlbum` / `isHiddenSong`.
- `server/subsonic/playlists.go`: `getPlaylist` drops hidden songs; `UpdatePlaylist` maps removal indexes.
- `ui/src/common/Artwork.jsx`: mount `HiddenOverlay` when `record.hidden`.
- `ui/src/album/AlbumGridView.jsx`, `ui/src/album/AlbumTableView.jsx`, `ui/src/common/SongDatagrid.jsx`: dim hidden items with the missing-item class.
- `ui/src/common/SongDatagrid.jsx`, `ui/src/album/AlbumSongs.jsx`, `ui/src/album/AlbumActions.jsx`, `ui/src/playlist/PlaylistSongs.jsx`, `ui/src/playlist/PlaylistActions.jsx`: skip hidden songs when playing a collection.
- `ui/src/common/PlayButton.jsx`, `ui/src/common/ContextMenus.jsx`: song query of a hidden album sets `include_hidden`; `ContextMenus.jsx` also mounts `HideButton` for albums after `LoveButton`.
- `ui/src/album/AlbumShow.jsx`: `filter={{ include_hidden: true }}` on the song list.
- `ui/src/common/index.js`: export `HideButton`.
- `ui/src/dataProvider/wrapperDataProvider.js`: `setHidden`, which `useToggleHidden` calls.
- `ui/src/common/SongContextMenu.jsx`: import and call `useToggleHidden`, add `hide` menu option before `share` (disabled for songs of a hidden album).
- `ui/src/album/AlbumDetails.jsx`: mount `HideButton` after `LoveButton`.
- `ui/src/album/AlbumList.jsx`, `ui/src/song/SongList.jsx`: add `include_hidden` filter input.
- `ui/src/i18n/en.json`: `includeHidden` field labels, `hide`/`unhide` actions for song and album.

## Build and test

```
go test -tags netgo,sqlite_fts5 ./persistence/... ./server/... ./model/... ./scanner/... ./core/... ./db/...
cd ui && npm run lint && npm test && npm run build
```

## Merging a newer upstream

- Run the migration test (`db/hidden_migration_test.go`) and check that the edits listed above still
  apply.
