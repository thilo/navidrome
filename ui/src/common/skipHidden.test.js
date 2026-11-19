import { describe, it, expect } from 'vitest'
import { playableIds, hiddenAlbumFilter } from './skipHidden'

describe('skipHidden', () => {
  const data = { a: { hidden: false }, b: { hidden: true }, c: {} }

  it('skips hidden songs', () => {
    expect(playableIds(data, ['a', 'b', 'c'])).toEqual(['a', 'c'])
  })

  it('keeps a directly played hidden song', () => {
    expect(playableIds(data, ['a', 'b', 'c'], ['b'])).toEqual(['a', 'b', 'c'])
  })

  it('asks for hidden songs only for a hidden album', () => {
    expect(hiddenAlbumFilter({ hidden: true })).toEqual({
      include_hidden: true,
    })
    expect(hiddenAlbumFilter({ hidden: false })).toEqual({})
    expect(hiddenAlbumFilter(undefined)).toEqual({})
  })
})
