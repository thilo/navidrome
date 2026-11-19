package model

import "context"

type includeHiddenKey struct{}

// WithIncludeHidden marks ctx so that repositories do not exclude hidden albums and songs.
func WithIncludeHidden(ctx context.Context) context.Context {
	return context.WithValue(ctx, includeHiddenKey{}, true)
}

// IncludeHidden reports whether ctx was marked with WithIncludeHidden.
func IncludeHidden(ctx context.Context) bool {
	v, _ := ctx.Value(includeHiddenKey{}).(bool)
	return v
}

// HiddenSetter is implemented by the album and media file repositories. Hiding an album also
// hides its tracks, and unhiding restores them.
type HiddenSetter interface {
	SetHidden(hidden bool, ids ...string) error
}
