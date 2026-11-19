package subsonic

import (
	"net/http"

	"github.com/navidrome/navidrome/model"
)

// includeHiddenParam lets a client opt in to hidden albums and songs with includeHidden=true.
func includeHiddenParam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("includeHidden") == "true" {
			r = r.WithContext(model.WithIncludeHidden(r.Context()))
		}
		next.ServeHTTP(w, r)
	})
}
