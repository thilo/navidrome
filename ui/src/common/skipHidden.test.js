import { describe, it, expect } from 'vitest'
import { playableIds, hiddenAlbumFilter, discPlayIds } from './skipHidden'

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

  describe('discPlayIds', () => {
    it('plays the disc of an album whose songs are all hidden', () => {
      const d = { a: { hidden: true }, b: { hidden: true } }
      expect(discPlayIds(d, ['a', 'b'], ['a'])).toEqual(['a'])
    })

    it('skips hidden songs on the disc of a visible album', () => {
      const d = { a: { hidden: true }, b: {}, c: {} }
      expect(discPlayIds(d, ['a', 'b', 'c'], ['a', 'b'])).toEqual(['b'])
    })

    it('returns nothing for empty input', () => {
      expect(discPlayIds({}, [], [])).toEqual([])
    })
  })
})
