package model

// HiddenSetter is implemented by the album and media file repositories. Hiding an album also
// hides its tracks, and unhiding restores them.
type HiddenSetter interface {
	SetHidden(hidden bool, ids ...string) error
}
