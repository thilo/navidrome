import React from 'react'
import PropTypes from 'prop-types'
import IconButton from '@material-ui/core/IconButton'
import VisibilityIcon from '@material-ui/icons/Visibility'
import VisibilityOffIcon from '@material-ui/icons/VisibilityOff'
import { useTranslate } from 'react-admin'
import { useToggleHidden } from './useToggleHidden'

export const HideButton = ({ resource, record, size, ...rest }) => {
  const translate = useTranslate()
  const [toggleHidden, loading] = useToggleHidden(resource, record)
  if (!record?.id || record.missing) {
    return null
  }
  const label = translate(
    `resources.${resource}.actions.${record.hidden ? 'unhide' : 'hide'}`,
  )
  return (
    <IconButton
      size={'small'}
      title={label}
      aria-label={label}
      disabled={loading}
      onClick={(e) => {
        e.preventDefault()
        e.stopPropagation()
        toggleHidden()
      }}
      {...rest}
    >
      {record.hidden ? (
        <VisibilityIcon fontSize={size} />
      ) : (
        <VisibilityOffIcon fontSize={size} />
      )}
    </IconButton>
  )
}

HideButton.propTypes = {
  resource: PropTypes.string.isRequired,
  record: PropTypes.object,
  size: PropTypes.string,
}

HideButton.defaultProps = {
  size: 'small',
}
