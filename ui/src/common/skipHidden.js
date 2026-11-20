// Playing a collection skips the songs the user hid. A direct play (the clicked song, or the
// songs of an album that is itself hidden) still plays them.

// ids without the hidden songs, except those in keep.
export const playableIds = (data, ids, keep = []) =>
  ids.filter((id) => keep.includes(id) || !data[id]?.hidden)

// Ids to play out of playIds, songs of the album whose songs are albumIds. A hidden album (flagged
// itself, or with every song hidden) plays them all; any other album skips the hidden songs, except
// those in keep.
export const albumPlayIds = (data, albumIds, playIds, keep = []) => {
  const albumHidden =
    albumIds.length > 0 && albumIds.every((id) => data[id]?.hidden)
  return playableIds(data, playIds, albumHidden ? playIds : keep)
}

// Song query filter that makes the server return the songs of a hidden album.
export const hiddenAlbumFilter = (album) =>
  album?.hidden ? { include_hidden: true } : {}
