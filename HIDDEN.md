# Hidden flag

Songs and albums carry a `hidden` flag. Hidden items are excluded from album and song queries
(lists, search, random, similar, Subsonic) unless the request opts in. Hiding an album writes the
flag to its tracks too; unhiding clears it. A track added to a hidden album by a later scan is
visible until the album is hidden again. Queries without a logged-in user (scanner) see everything.

Opt-in: native API filter `include_hidden=true` (the UI's Include Hidden filter). Subsonic has no
opt-in, so hidden items never appear there.

Set the flag: `PUT /api/song/{id}/hidden` or `PUT /api/album/{id}/hidden` with `{"hidden": true}`.

Not covered: playlist track listings and artist counters do not filter hidden items.

## New files (no rebase conflicts expected)

- `db/migrations/20261119000000_add_hidden_flag.sql`
- `model/hidden.go`: `HiddenSetter`
- `persistence/hidden.go`, `persistence/hidden_test.go`: predicate, filter, `SetHidden`
- `server/nativeapi/hidden.go`: PUT routes
- `ui/src/common/HiddenOverlay.jsx`, `ui/src/common/HideButton.jsx`, `ui/src/common/HideButton.test.jsx`, `ui/src/common/useToggleHidden.jsx`

## Edits to upstream files (rebase checklist)

- `model/album.go`, `model/mediafile.go`: add `Hidden` field with `structs:"-"` so scanner writes never touch the column.
- `persistence/album_repository.go`:
  - register `include_hidden` filter in `albumFilters`;
  - `selectAlbum`, `CountAll`, `getAllIDs`: wrap with `applyHidden`;
  - `Get`: add `includeHiddenMarker{}` to the id filter so a hidden item is still fetchable by id.
- `persistence/mediafile_repository.go`:
  - register `include_hidden` filter in `mediaFileFilter`;
  - `selectMediaFile`, `CountAll`, `GetRandom` (first pass): wrap with `applyHidden`;
  - `Get`: same marker as above.
- `server/nativeapi/native_api.go`: `api.addHiddenRoute(r)`.
- `ui/src/common/Artwork.jsx`: mount `HiddenOverlay` when `record.hidden`.
- `ui/src/album/AlbumGridView.jsx`, `ui/src/album/AlbumTableView.jsx`, `ui/src/common/SongDatagrid.jsx`: dim hidden items with the missing-item class.
- `ui/src/common/index.js`: export `HideButton`.
- `ui/src/common/SongContextMenu.jsx`: import and call `useToggleHidden`, add `hide` menu option before `share`.
- `ui/src/common/ContextMenus.jsx`: mount `HideButton` for albums after `LoveButton`.
- `ui/src/album/AlbumDetails.jsx`: mount `HideButton` after `LoveButton`.
- `ui/src/album/AlbumList.jsx`, `ui/src/song/SongList.jsx`: add `include_hidden` filter input.
- `ui/src/i18n/en.json`: `includeHidden` field labels, `hide`/`unhide` actions for song and album.

## Build and test

```
go test -tags netgo,sqlite_fts5 ./persistence/... ./server/... ./model/...
cd ui && npm run lint && npm test && npm run build
```
