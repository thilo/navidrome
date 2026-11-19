# Hidden flag

Songs and albums carry a `hidden` flag. A song is hidden when its own flag or its album's flag is
set, so unhiding an album leaves individually hidden songs hidden.

Repositories exclude hidden rows only for client requests: the native, Subsonic and Jellyfin auth
groups mark the request context (`server.FilterHidden`). Contexts without the mark, such as the
scanner's admin context, see every row.

- Native API / UI: the filter `include_hidden=true` (the UI's Include Hidden filter, and the album
  page's song list) lifts the exclusion. Subsonic and Jellyfin have no opt-in.
- Subsonic `getAlbum` and `getSong` answer "not found" for hidden items. `Get` still resolves them,
  so cover art, streaming, download and scrobbling of already queued items keep working.
- `PUT /api/song/{id}/hidden` and `PUT /api/album/{id}/hidden` (admin only) take
  `{"hidden": true|false}`; unknown IDs return 404.

Not covered:
- Playlist track listings (non-smart) show hidden tracks.
- Artist album and song counters are computed by the scanner and include hidden items.
- Songs of a hidden album report `hidden: false`; only the album carries the flag.
- Insights and Prometheus counters are unaffected (their contexts are not marked).
- Only `en.json` has the new strings.

## New files (no rebase conflicts expected)

- `db/migrations/20260922230429_add_hidden_flag.sql`: versioned right after the base tag's latest
  migration; when rebasing onto a tag with newer migrations, rename it to sort after them.
- `model/hidden.go`: context mark and `HiddenSetter`
- `persistence/hidden.go`, `persistence/hidden_test.go`: predicate, filter, `SetHidden`
- `scanner/scanner_hidden_test.go`: scans with a hidden track
- `server/hidden.go`: `FilterHidden` middleware
- `server/nativeapi/hidden.go`, `server/nativeapi/hidden_test.go`: PUT routes
- `server/subsonic/hidden.go`: hidden checks for getAlbum and getSong
- `ui/src/common/HiddenOverlay.jsx`, `HideButton.jsx`, `HideButton.test.jsx`, `useToggleHidden.jsx`, `useToggleHidden.test.jsx`

## Edits to upstream files (rebase checklist)

- `model/album.go`, `model/mediafile.go`: add `Hidden` field with `structs:"-"` so scanner writes never touch the column.
- `persistence/album_repository.go`:
  - register `include_hidden` filter in `albumFilters`;
  - `selectAlbum`, `CountAll`, `getAllIDs`: wrap with `applyHidden`;
  - `Get`: add `includeHiddenMarker{}` to the id filter so a hidden item is still fetchable by id.
- `persistence/mediafile_repository.go`:
  - register `include_hidden` filter in `mediaFileFilter`;
  - `selectMediaFile`, `CountAll`, `GetRandom` (first pass): wrap with `applyHidden`;
  - `GetRandom` second pass and `Get`: pass `includeHiddenMarker{}`;
  - comment on `getAllIDs`.
- `persistence/smart_playlist_repository.go`: `applyHiddenFor("media_file", ...)` on the count and select queries.
- `server/nativeapi/native_api.go`: `api.addHiddenRoute(r)` and `r.Use(server.FilterHidden)`.
- `server/subsonic/api.go`, `server/jellyfin/api.go`: `r.Use(server.FilterHidden)` after authentication.
- `server/subsonic/browsing.go`: `GetAlbum` and `GetSong` call `isHiddenAlbum` / `isHiddenSong`.
- `ui/src/common/Artwork.jsx`: mount `HiddenOverlay` when `record.hidden`.
- `ui/src/album/AlbumGridView.jsx`, `ui/src/album/AlbumTableView.jsx`, `ui/src/common/SongDatagrid.jsx`: dim hidden items with the missing-item class.
- `ui/src/album/AlbumShow.jsx`: `filter={{ include_hidden: true }}` on the song list.
- `ui/src/common/index.js`: export `HideButton`.
- `ui/src/common/SongContextMenu.jsx`: import and call `useToggleHidden`, add `hide` menu option before `share`.
- `ui/src/common/ContextMenus.jsx`: mount `HideButton` for albums after `LoveButton`.
- `ui/src/album/AlbumDetails.jsx`: mount `HideButton` after `LoveButton`.
- `ui/src/album/AlbumList.jsx`, `ui/src/song/SongList.jsx`: add `include_hidden` filter input.
- `ui/src/i18n/en.json`: `includeHidden` field labels, `hide`/`unhide` actions for song and album.

## Build and test

```
go test -tags netgo,sqlite_fts5 ./persistence/... ./server/... ./model/... ./scanner/...
cd ui && npm run lint && npm test && npm run build
```
