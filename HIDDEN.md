# Hidden flag

Songs and albums carry a `hidden` flag. Hidden items are excluded from album and song queries
(lists, search, random, similar, Subsonic) unless the request opts in. Hiding an album writes the
flag to its tracks too; unhiding clears it. A track added to a hidden album by a later scan is
visible until the album is hidden again. Queries without a logged-in user (scanner) see everything.

Opt-in:
- Native API / UI: filter `include_hidden=true`.
- Subsonic: `includeHidden=true` query parameter.

Set the flag: `PUT /api/song/{id}/hidden` or `PUT /api/album/{id}/hidden` with `{"hidden": true}`.

Not covered: playlist track listings and artist counters do not filter hidden items.

## New files (no rebase conflicts expected)

- `db/migrations/20261119000000_add_hidden_flag.sql`
- `model/hidden.go`: context opt-in and `HiddenSetter`
- `persistence/hidden.go`, `persistence/hidden_test.go`: predicate, filter, `SetHidden`
- `server/nativeapi/hidden.go`: PUT routes
- `server/subsonic/hidden.go`: `includeHidden` middleware
- `ui/src/common/HideButton.jsx`, `ui/src/common/HideButton.test.jsx`, `ui/src/common/useToggleHidden.jsx`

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
- `server/subsonic/api.go`: `r.Use(includeHiddenParam)` after `authenticate`.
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
