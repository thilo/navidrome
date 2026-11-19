// Playing a collection skips the songs the user hid. A direct play (the clicked song, or the
// songs of an album that is itself hidden) still plays them.

// ids without the hidden songs, except those in keep.
export const playableIds = (data, ids, keep = []) =>
  ids.filter((id) => keep.includes(id) || !data[id]?.hidden)

// Song query filter that makes the server return the songs of a hidden album.
export const hiddenAlbumFilter = (album) =>
  album?.hidden ? { include_hidden: true } : {}
