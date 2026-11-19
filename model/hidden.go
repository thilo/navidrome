package model

import "context"

type hideHiddenKey struct{}

// WithHideHidden marks ctx as a client request (native or Subsonic API), for which repositories
// exclude hidden albums and songs. Contexts without the mark, such as the scanner's, see every row.
func WithHideHidden(ctx context.Context) context.Context {
	return context.WithValue(ctx, hideHiddenKey{}, true)
}

// HideHidden reports whether ctx was marked with WithHideHidden.
func HideHidden(ctx context.Context) bool {
	v, _ := ctx.Value(hideHiddenKey{}).(bool)
	return v
}

// HiddenSetter is implemented by the album and media file repositories. A song is hidden when its
// own flag or its album's flag is set, so unhiding an album leaves individually hidden songs hidden.
type HiddenSetter interface {
	SetHidden(hidden bool, ids ...string) error
}
