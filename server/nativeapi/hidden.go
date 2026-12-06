package nativeapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/server"
)

// addHiddenRoute registers PUT /song/{id}/hidden and PUT /album/{id}/hidden, taking {"hidden": bool}.
// The flag belongs to the logged-in user.
func (api *Router) addHiddenRoute(r chi.Router) {
	r = r.With(server.URLParamsMiddleware)
	r.Put("/song/{id}/hidden", func(w http.ResponseWriter, r *http.Request) {
		setHidden(w, r, api.ds.MediaFile().(hiddenRepo))
	})
	r.Put("/album/{id}/hidden", func(w http.ResponseWriter, r *http.Request) {
		setHidden(w, r, api.ds.Album().(hiddenRepo))
	})
}

// hiddenRepo is what the album and media file repositories of the persistence package implement.
type hiddenRepo interface {
	model.HiddenSetter
	Exists(ctx context.Context, id string) (bool, error)
}

func setHidden(w http.ResponseWriter, r *http.Request, repo hiddenRepo) {
	var body struct {
		Hidden *bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Hidden == nil {
		http.Error(w, "hidden is required", http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "id")
	if found, err := repo.Exists(r.Context(), id); err != nil || !found {
		if err != nil {
			log.Error(r.Context(), "Error checking item", "id", id, err)
		}
		http.NotFound(w, r)
		return
	}
	if err := repo.SetHidden(r.Context(), *body.Hidden, id); err != nil {
		log.Error(r.Context(), "Error setting hidden flag", "id", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
