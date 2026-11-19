import VisibilityOffIcon from '@material-ui/icons/VisibilityOff'
import { makeStyles } from '@material-ui/core/styles'

const useStyles = makeStyles({
  overlay: {
    position: 'absolute',
    inset: 0,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    pointerEvents: 'none',
    color: '#fff',
    opacity: 0.5,
    filter: 'drop-shadow(0 0 3px rgba(0, 0, 0, 0.9))',
  },
  icon: { width: '50%', height: '50%' },
})

// Half-transparent crossed-out eye drawn over the cover of a hidden item.
export const HiddenOverlay = () => {
  const classes = useStyles()
  return (
    <div className={classes.overlay}>
      <VisibilityOffIcon className={classes.icon} />
    </div>
  )
}
