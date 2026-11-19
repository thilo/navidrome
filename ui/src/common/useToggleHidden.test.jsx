import { renderHook, act } from '@testing-library/react-hooks'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useToggleHidden } from './useToggleHidden'
import httpClient from '../dataProvider/httpClient'

const refresh = vi.fn()
const notify = vi.fn()
vi.mock('react-admin', () => ({
  useRefresh: () => refresh,
  useNotify: () => notify,
}))
vi.mock('../dataProvider/httpClient', () => ({ default: vi.fn() }))

describe('useToggleHidden', () => {
  beforeEach(() => vi.clearAllMocks())

  it('puts the inverted flag and refreshes', async () => {
    httpClient.mockResolvedValue({})
    const { result } = renderHook(() =>
      useToggleHidden('album', { id: 'a1', hidden: false }),
    )
    await act(async () => {
      await result.current[0]()
    })
    expect(httpClient).toHaveBeenCalledWith(
      expect.stringContaining('/album/a1/hidden'),
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ hidden: true }),
      }),
    )
    expect(refresh).toHaveBeenCalled()
  })

  it('uses the media file id of playlist tracks and notifies on error', async () => {
    httpClient.mockRejectedValue(new Error('x'))
    const { result } = renderHook(() =>
      useToggleHidden('song', { id: '3', mediaFileId: 'm9', hidden: true }),
    )
    await act(async () => {
      await result.current[0]()
    })
    expect(httpClient).toHaveBeenCalledWith(
      expect.stringContaining('/song/m9/hidden'),
      expect.objectContaining({ body: JSON.stringify({ hidden: false }) }),
    )
    expect(notify).toHaveBeenCalled()
    expect(refresh).not.toHaveBeenCalled()
  })
})
