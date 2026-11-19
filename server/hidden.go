package server

import (
	"net/http"

	"github.com/navidrome/navidrome/model"
)

// FilterHidden marks the request context so repositories exclude hidden albums and songs.
func FilterHidden(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(model.WithHideHidden(r.Context())))
	})
}
