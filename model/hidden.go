package model

import (
	"context"

	"github.com/navidrome/navidrome/db/sqlb"
)

type hideHiddenKey struct{}

// WithHideHidden marks ctx as a client request (native, Subsonic or Jellyfin API), for which
// repositories exclude the albums and songs the logged-in user has hidden. Contexts without the
// mark, such as the scanner's, see every row.
func WithHideHidden(ctx context.Context) context.Context {
	return context.WithValue(ctx, hideHiddenKey{}, true)
}

// HideHidden reports whether ctx was marked with WithHideHidden.
func HideHidden(ctx context.Context) bool {
	v, _ := ctx.Value(hideHiddenKey{}).(bool)
	return v
}

// IncludeHiddenFilter is a query filter that matches every row and lifts the exclusion of hidden
// items from the query.
type IncludeHiddenFilter struct{}

func (IncludeHiddenFilter) ToSQL() (sqlb.SQL, []any, error) { return "1=1", nil, nil }

// HiddenSetter is implemented by the album and media file repositories. The flag is stored per
// user, in the annotations of the logged-in user.
type HiddenSetter interface {
	SetHidden(ctx context.Context, hidden bool, ids ...string) error
}
