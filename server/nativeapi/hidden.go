package nativeapi

import (
	"encoding/json"
	"errors"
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
		repo := api.ds.MediaFile(r.Context())
		setHidden(w, r, repo, repo.Exists)
	})
	r.Put("/album/{id}/hidden", func(w http.ResponseWriter, r *http.Request) {
		repo := api.ds.Album(r.Context())
		setHidden(w, r, repo, repo.Exists)
	})
}

func setHidden(w http.ResponseWriter, r *http.Request, repo any, exists func(string) (bool, error)) {
	var body struct {
		Hidden *bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Hidden == nil {
		err = errors.Join(err, errors.New("hidden is required"))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	setter, ok := repo.(model.HiddenSetter)
	if !ok {
		http.Error(w, "hidden flag not supported", http.StatusNotImplemented)
		return
	}
	id := chi.URLParam(r, "id")
	if found, err := exists(id); err != nil || !found {
		if err != nil {
			log.Error(r.Context(), "Error checking item", "id", id, err)
		}
		http.NotFound(w, r)
		return
	}
	if err := setter.SetHidden(*body.Hidden, id); err != nil {
		log.Error(r.Context(), "Error setting hidden flag", "id", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
