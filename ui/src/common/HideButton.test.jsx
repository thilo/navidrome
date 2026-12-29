import React from 'react'
import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { HideButton } from './HideButton'

const toggle = vi.fn()
vi.mock('./useToggleHidden', () => ({
  useToggleHidden: () => [toggle, false],
}))
vi.mock('react-admin', () => ({
  useTranslate: () => (key) => key,
}))

describe('<HideButton />', () => {
  it('offers to hide a visible album and toggles on click', () => {
    render(<HideButton resource="album" record={{ id: '1', hidden: false }} />)
    fireEvent.click(screen.getByLabelText('resources.album.actions.hide'))
    expect(toggle).toHaveBeenCalled()
  })

  it('offers to unhide a hidden album', () => {
    render(<HideButton resource="album" record={{ id: '1', hidden: true }} />)
    expect(screen.getByLabelText('resources.album.actions.unhide')).toBeTruthy()
  })

  it('does not tint the icon with the primary color', () => {
    render(
      <HideButton
        resource="album"
        record={{ id: '1', hidden: true }}
        color="primary"
      />,
    )
    expect(
      screen.getByLabelText('resources.album.actions.unhide').className,
    ).not.toContain('MuiIconButton-colorPrimary')
  })
})
