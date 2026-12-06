import { renderHook, act } from '@testing-library/react-hooks'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useToggleHidden } from './useToggleHidden'

const refresh = vi.fn()
const notify = vi.fn()
vi.mock('react-admin', () => ({
  useRefresh: () => refresh,
  useNotify: () => notify,
}))
const setHidden = vi.fn()
vi.mock('../dataProvider', () => ({
  useDirectDataProvider: () => ({ setHidden }),
}))

describe('useToggleHidden', () => {
  beforeEach(() => vi.clearAllMocks())

  it('puts the inverted flag and refreshes', async () => {
    setHidden.mockResolvedValue({})
    const { result } = renderHook(() =>
      useToggleHidden('album', { id: 'a1', hidden: false }),
    )
    await act(async () => {
      await result.current[0]()
    })
    expect(setHidden).toHaveBeenCalledWith('album', 'a1', true)
    expect(refresh).toHaveBeenCalled()
  })

  it('uses the media file id of playlist tracks and notifies on error', async () => {
    setHidden.mockRejectedValue(new Error('x'))
    const { result } = renderHook(() =>
      useToggleHidden('song', { id: '3', mediaFileId: 'm9', hidden: true }),
    )
    await act(async () => {
      await result.current[0]()
    })
    expect(setHidden).toHaveBeenCalledWith('song', 'm9', false)
    expect(notify).toHaveBeenCalled()
    expect(refresh).not.toHaveBeenCalled()
  })
})
