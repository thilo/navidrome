import { describe, it, expect } from 'vitest'
import { playableIds, hiddenAlbumFilter, albumPlayIds } from './skipHidden'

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

  describe('albumPlayIds', () => {
    it('plays the disc of an album whose songs are all hidden', () => {
      const d = { a: { hidden: true }, b: { hidden: true } }
      expect(albumPlayIds(d, ['a', 'b'], ['a'])).toEqual(['a'])
    })

    it('plays a hidden album from its song list, even a clicked visible one', () => {
      const d = { a: { hidden: true }, b: { hidden: true } }
      expect(albumPlayIds(d, ['a', 'b'], ['a', 'b'], ['a'])).toEqual(['a', 'b'])
    })

    it('keeps the clicked hidden song on a visible album', () => {
      const d = { a: { hidden: true }, b: {} }
      expect(albumPlayIds(d, ['a', 'b'], ['a', 'b'], ['a'])).toEqual(['a', 'b'])
    })

    it('skips hidden songs on the disc of a visible album', () => {
      const d = { a: { hidden: true }, b: {}, c: {} }
      expect(albumPlayIds(d, ['a', 'b', 'c'], ['a', 'b'])).toEqual(['b'])
    })

    it('returns nothing for empty input', () => {
      expect(albumPlayIds({}, [], [])).toEqual([])
    })
  })
})
