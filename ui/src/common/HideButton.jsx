import React from 'react'
import PropTypes from 'prop-types'
import IconButton from '@material-ui/core/IconButton'
import { makeStyles } from '@material-ui/core/styles'
import VisibilityIcon from '@material-ui/icons/Visibility'
import VisibilityOffIcon from '@material-ui/icons/VisibilityOff'
import { useTranslate } from 'react-admin'
import { useToggleHidden } from './useToggleHidden'

// Set as CSS, like LoveButton: IconButton's own color prop would tint "primary".
const useStyles = makeStyles(
  { hide: { color: (props) => props.color } },
  { name: 'NDHideButton' },
)

export const HideButton = ({ resource, record, size, color, ...rest }) => {
  const classes = useStyles({ color })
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
      className={classes.hide}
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
  color: PropTypes.string,
}

HideButton.defaultProps = {
  size: 'small',
  color: 'inherit',
}
